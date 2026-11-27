package world

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/flate"
	"context"
	"encoding/binary"
	"io"
	"maps"
	"os"
	"slices"

	"celler"
	"neomega-converter-core/internal/fileview"
	"neomega-converter-core/structure/internal/stream"
	nbt "neomega-nbt/presets/v1"
)

// 结构先按 128×128 的水平片区把游程落盘；写出时一个片区最多展开成 64 根区块柱。
const (
	bucketShift = 7
	Width       = 1 << bucketShift
	// 片区记录每 64 KiB 落一块，解压时按同一粒度准备缓冲。
	bucketChunk = 64 * 1024
	// 起点坐标、游程长度和调色板索引各占 4 字节。
	recordSize = 12
	// 所有片区累计的追加缓冲上限，超过就整体压缩落盘。
	bufferBudget = 8 * 1024 * 1024
)

type bucketPos struct{ x, z int32 }

// Axis 是单条游程的水平方向。一个结构的扫描顺序固定，所有游程共用该方向。
type Axis int

const (
	AlongX Axis = iota
	AlongZ
)

// Tile 保存方块实体的绝对位置和原始字段。
type Tile struct {
	Pos celler.BlockPos
	NBT nbt.Compound
}

// extent 是片区记录压缩后的位置与长度，raw 是解压后的大小。
type extent struct {
	offset int64
	size   int
	raw    int
}

// Bucket 是一个水平片区：追加中的记录缓冲、已经落盘的分段、方块实体和实体。
type Bucket struct {
	pos      bucketPos
	buffer   []byte
	extents  []extent
	Tiles    []Tile
	Entities []nbt.Compound
}

// Store 把源文件的扫描顺序转成小片区顺序。
// 游程只拆到 128×128 的水平片区边界；累计缓冲写满后压缩落盘。
// 写出任务各自展开一个片区，生成最多 64 根区块柱，不保留整张图的方块数组。
type Store struct {
	ctx     context.Context
	axis    Axis
	file    *os.File
	reader  *fileview.View
	buckets map[bucketPos]*Bucket

	bufferBytes int
	writer      *bufio.Writer
	offset      int64
	compressed  bytes.Buffer
	compressor  *flate.Writer
}

// New 建立按水平方向记录游程的临时文件。调用方写完后用 Process 逐片回读。
func New(ctx context.Context, dir string, axis Axis) (*Store, error) {
	file, err := os.CreateTemp(dir, "columns-*")
	if err != nil {
		return nil, err
	}
	s := &Store{
		ctx:     ctx,
		axis:    axis,
		file:    file,
		buckets: map[bucketPos]*Bucket{},
	}
	s.writer = bufio.NewWriterSize(file, 1024*1024)
	// BestSpeed 是合法级别，flate 不会在这里返回错误。
	s.compressor, _ = flate.NewWriter(&s.compressed, flate.BestSpeed)
	return s, nil
}

// at 取一个片区，没有就建一个空的。
func (s *Store) at(pos bucketPos) *Bucket {
	b := s.buckets[pos]
	if b == nil {
		b = &Bucket{pos: pos}
		s.buckets[pos] = b
	}
	return b
}

// Append 写入一段连续的相同索引，在片区边界拆开。
func (s *Store) Append(x, y, z, length int32, state uint32) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	for length > 0 {
		// 一段游程不跨片区边界，逐段写进各自片区的记录缓冲。
		along := x
		if s.axis == AlongZ {
			along = z
		}
		n := min(length, Width-(along&(Width-1)))
		b := s.at(bucketPos{x >> bucketShift, z >> bucketShift})
		// 片区内 X/Z 各占 7 bit，世界 y 减主世界底部后存入剩余位，容纳扩展世界高度。
		start := uint32(x&(Width-1)) | uint32(z&(Width-1))<<bucketShift | uint32(y-MinY)<<(2*bucketShift)
		oldCapacity := cap(b.buffer)
		b.buffer = binary.LittleEndian.AppendUint32(b.buffer, start)
		b.buffer = binary.LittleEndian.AppendUint32(b.buffer, uint32(n))
		b.buffer = binary.LittleEndian.AppendUint32(b.buffer, state)
		s.bufferBytes += cap(b.buffer) - oldCapacity
		if len(b.buffer) >= bucketChunk-recordSize {
			if err := s.flush(b); err != nil {
				return err
			}
		}
		if s.bufferBytes >= bufferBudget {
			for _, pending := range s.buckets {
				if err := s.flush(pending); err != nil {
					return err
				}
			}
		}
		if s.axis == AlongZ {
			z += n
		} else {
			x += n
		}
		length -= n
	}
	return nil
}

// flush 压缩一个片区的追加缓冲，记下分段位置后清空缓冲。
func (s *Store) flush(b *Bucket) error {
	if b.buffer == nil {
		return nil
	}
	s.compressed.Reset()
	s.compressor.Reset(&s.compressed)
	if _, err := s.compressor.Write(b.buffer); err != nil {
		return err
	}
	if err := s.compressor.Close(); err != nil {
		return err
	}
	data := s.compressed.Bytes()
	if _, err := s.writer.Write(data); err != nil {
		return err
	}
	b.extents = append(b.extents, extent{s.offset, len(data), len(b.buffer)})
	s.offset += int64(len(data))
	s.bufferBytes -= cap(b.buffer)
	b.buffer = nil
	return nil
}

// AddTile 把方块实体挂到它所属的片区，写出时再按区块归类。
func (s *Store) AddTile(tile Tile) {
	b := s.at(bucketPos{tile.Pos.X >> bucketShift, tile.Pos.Z >> bucketShift})
	b.Tiles = append(b.Tiles, tile)
}

// AddEntity 把实体挂到它所在水平位置的片区，写出时再按区块归类。
func (s *Store) AddEntity(entity nbt.Compound) {
	pos, ok := stream.Float3(entity["Pos"])
	if !ok {
		return
	}
	b := s.at(bucketPos{FloorCell(pos[0], Width), FloorCell(pos[2], Width)})
	b.Entities = append(b.Entities, entity)
}

// seal 结束暂存：刷出剩余游程，把记录文件映射成只读视图供 ReadRuns 读取。
// 调度器先预留写出空间，再把剩余预算交给只读映射。
func (s *Store) seal(mappingBytes int64) (*fileview.View, error) {
	for _, b := range s.buckets {
		if err := s.flush(b); err != nil {
			return nil, err
		}
	}
	if err := s.writer.Flush(); err != nil {
		return nil, err
	}
	view, err := fileview.Open(s.file, mappingBytes)
	if err != nil {
		return nil, err
	}
	s.reader = view
	return view, nil
}

// Close 关闭暂存文件，转换入口统一删除工作目录。
func (s *Store) Close() error {
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

// ReadRuns 依次解压一个片区的记录，Java 与 Bedrock 共用空间重排结果。
func (s *Store) ReadRuns(ctx context.Context, b *Bucket, visit func(x, y, z, length int32, state uint32) error) error {
	// 只有实体的片区没有需要解压的方块记录。
	if len(b.extents) == 0 {
		return nil
	}
	raw := make([]byte, bucketChunk)
	var compressed []byte
	if s.reader.MappedBytes == 0 {
		compressed = make([]byte, 2*bucketChunk)
	}
	reader := flate.NewReader(bytes.NewReader(nil))
	defer reader.Close()
	for _, part := range b.extents {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := s.reader.ReadRange(part.offset, part.size, compressed)
		if err != nil {
			return err
		}
		if err := reader.(flate.Resetter).Reset(bytes.NewReader(data), nil); err != nil {
			return err
		}
		if _, err = io.ReadFull(reader, raw[:part.raw]); err != nil {
			return err
		}
		for data := raw[:part.raw]; len(data) > 0; data = data[recordSize:] {
			start := binary.LittleEndian.Uint32(data)
			length := binary.LittleEndian.Uint32(data[4:])
			state := binary.LittleEndian.Uint32(data[8:])
			x := b.pos.x*Width + int32(start&(Width-1))
			y := int32(start>>(2*bucketShift)) + MinY
			z := b.pos.z*Width + int32(start>>bucketShift&(Width-1))
			if err := visit(x, y, z, int32(length), state); err != nil {
				return err
			}
		}
	}
	return nil
}

// ClearTiles 让后一个投影区域的方块覆盖时同时移除旧区域的方块实体。
func (s *Store) ClearTiles(minimum, size [3]int32) {
	for _, b := range s.buckets {
		kept := b.Tiles[:0]
		for _, tile := range b.Tiles {
			p := tile.Pos
			inside := p.X >= minimum[0] && p.X < minimum[0]+size[0] &&
				p.Y >= minimum[1] && p.Y < minimum[1]+size[1] &&
				p.Z >= minimum[2] && p.Z < minimum[2]+size[2]
			if inside {
				continue
			}
			kept = append(kept, tile)
		}
		clear(b.Tiles[len(kept):])
		b.Tiles = kept
	}
}

// Ordered 返回按 Z、X 排列的片区，保证串行和并行转换的交付顺序一致。
func (s *Store) Ordered() []*Bucket {
	buckets := slices.Collect(maps.Values(s.buckets))
	slices.SortFunc(buckets, func(a, b *Bucket) int {
		if z := cmp.Compare(a.pos.z, b.pos.z); z != 0 {
			return z
		}
		return cmp.Compare(a.pos.x, b.pos.x)
	})
	return buckets
}
