package template

import (
	"encoding/binary"
	"fmt"
	"io"

	"neomega-converter-core/structure/internal/stream"
	rawnbt "neomega-nbt"
	goencode "neomega-nbt/encoder-go-object"
)

// placementStream 把结构模板的 blocks 列表按固定记录写进临时文件。
// 一条记录 16 字节：三个 int32 坐标加一个 int32 调色板下标；带 NBT 的方块实体另留在内存里。
type placementStream struct {
	dir     string
	temp    *stream.Records
	current templateBlock
	tiles   []templateBlock
	count   int
}

// GetReceiver 接管 blocks 列表，每项交给库填入普通方块结构体。
func (p *placementStream) GetReceiver(t rawnbt.HighLevelValueType) (goencode.ValueReceiver, error) {
	if !t.IsList() {
		return goencode.ValueReceiver{}, fmt.Errorf("nbt: blocks: expected list, got %s", t)
	}
	return goencode.ValueReceiver{ListConstructor: p}, nil
}
func (p *placementStream) HasFlag(rawnbt.Flag) bool { return false }

// GetReusableElementPointer 为整份列表开一个临时文件，返回复用的当前条目指针。
func (p *placementStream) GetReusableElementPointer(_ rawnbt.HighLevelValueType, length int, _ bool) (any, error) {
	temp, err := stream.NewRecords(p.dir, "placements-*")
	if err != nil {
		return nil, err
	}
	p.temp, p.count = temp, length
	return &p.current, nil
}

// commit 写出当前条目；带 NBT 的条目同时记进 tiles，其余立刻丢弃。
func (p *placementStream) commit() error {
	var raw [16]byte
	for axis, pos := range p.current.Pos {
		binary.LittleEndian.PutUint32(raw[axis*4:], uint32(pos))
	}
	binary.LittleEndian.PutUint32(raw[12:], uint32(p.current.State))
	if _, err := p.temp.Writer.Write(raw[:]); err != nil {
		return err
	}
	if p.current.NBT != nil {
		p.tiles = append(p.tiles, p.current)
	}
	p.current = templateBlock{}
	return nil
}

func (p *placementStream) OnNextElement() error { return p.commit() }
func (p *placementStream) OnListFinish() error {
	if err := p.commit(); err != nil {
		return err
	}
	return p.temp.Finish()
}

func (p *placementStream) NonTypedEmptyList() error {
	if _, err := p.GetReusableElementPointer(rawnbt.ComplexCompound, 0, false); err != nil {
		return err
	}
	return p.temp.Finish()
}
func (p *placementStream) TypedEmptyList(t rawnbt.HighLevelValueType) error {
	return p.NonTypedEmptyList()
}

// Close 释放没有正常收尾的临时文件；列表缺失时 p.temp 为空。
func (p *placementStream) Close() error {
	if p.temp == nil {
		return nil
	}
	return p.temp.Close()
}

// Open 读出刚写完的放置记录。
func (p *placementStream) Open() (*stream.RecordReader, error) {
	// 文件里没有 blocks 列表时 temp 为空；报错而不是读出零条放置。
	if p.temp == nil {
		return nil, fmt.Errorf("nbt: missing blocks array")
	}
	return p.temp.Reader()
}

// nextPlacement 读出一条记录，坐标范围由调用方按模板尺寸检查。
func nextPlacement(r io.Reader) ([3]int32, uint32, error) {
	var raw [16]byte
	if _, err := io.ReadFull(r, raw[:]); err != nil {
		return [3]int32{}, 0, err
	}
	pos := [3]int32{}
	for axis := range 3 {
		pos[axis] = int32(binary.LittleEndian.Uint32(raw[axis*4:]))
	}
	return pos, binary.LittleEndian.Uint32(raw[12:]), nil
}
