package mcstructure

import (
	"fmt"
	"maps"

	"celler"
	"celler/bedrock"
	"neomega-blocks/ir"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world"
	bedrockworld "neomega-converter-core/structure/internal/world/bedrock"
	nbt "neomega-nbt/presets/v1"
)

// Convert 保留基岩双层状态和条目版本，直接写基岩存档，不经过 Java 映射。
func Convert(src stream.Source, dest world.Destination, table *biomes.Table) error {
	h := &nativeStructure{}
	h.Structure.Indices = &layerStreams{dir: src.TempDir}
	defer h.Structure.Indices.Close()
	root := stream.Bind(h)
	root["structure"] = stream.Bind(&h.Structure)
	if err := src.Decode(root, nbt.EncodingLittleEndian); err != nil {
		return err
	}
	if h.Format != 1 {
		return fmt.Errorf("mcstructure: unsupported format_version %d", h.Format)
	}
	for _, n := range h.Size {
		if n <= 0 {
			return fmt.Errorf("mcstructure: invalid size")
		}
	}
	if h.Size[1] > 384 {
		return fmt.Errorf("mcstructure: height %d exceeds Bedrock overworld height 384", h.Size[1])
	}
	offset, err := world.HeightOffset(h.Origin[1], h.Origin[1]+h.Size[1])
	if err != nil {
		return err
	}
	h.Origin[1] += offset
	sink, err := world.New(src.Context, src.TempDir, world.AlongZ)
	if err != nil {
		return err
	}
	defer sink.Close()
	blocks, err := palette(h.Structure.Palette.Default.Blocks)
	if err != nil {
		return err
	}
	if err := h.placeLayers(sink, blocks); err != nil {
		return err
	}
	if err := h.placeEntities(sink); err != nil {
		return err
	}
	maximum := [3]int32{h.Origin[0] + h.Size[0], h.Origin[1] + h.Size[1], h.Origin[2] + h.Size[2]}
	return bedrockworld.Write(src.Context, dest, table, sink, blocks, world.SpawnPoint(h.Origin, maximum))
}

// palette 保留基岩方块状态及各条目的版本。
func palette(entries []bedrockPaletteEntry) ([]bedrock.Block, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("mcstructure: empty palette")
	}
	// 状态按条目版本写回；两层方块共用同一份调色板。
	blocks := make([]bedrock.Block, len(entries))
	for i, entry := range entries {
		state, err := ir.NewIRBlockFromGo(entry.Name, entry.States)
		if err != nil {
			return nil, err
		}
		blocks[i] = bedrock.Block{State: state.Tidy(), Version: entry.Version}
	}
	return blocks, nil
}

// placeLayers 将每层相同的方块沿 Z 轴连续写入片区，第二层编号紧跟第一层。
func (h *nativeStructure) placeLayers(sink *world.Store, blocks []bedrock.Block) error {
	volume := int64(h.Size[0]) * int64(h.Size[1]) * int64(h.Size[2])

	if len(h.Structure.Indices.layers) == 0 || len(h.Structure.Indices.layers) > 2 {
		return fmt.Errorf("mcstructure: invalid layer count")
	}
	for layer, indices := range h.Structure.Indices.layers {
		if indices.Count != volume {
			return fmt.Errorf("mcstructure: layer length %d, expected %d", indices.Count, volume)
		}
		index := uint64(0)
		err := indices.EachRun(func(value, count uint64) error {
			start := index
			index += count
			id := int64(value)
			if id == -1 {
				return nil // 这一层的这一格没有方块
			}
			if id < 0 || id >= int64(len(blocks)) {
				return fmt.Errorf("mcstructure: palette index %d", id)
			}
			if world.IsAir(blocks[id].State) {
				return nil
			}
			// 第二层索引整体偏移一份调色板长度，写出时据此还原层号。
			state := uint32(id) + uint32(layer*len(blocks))
			for count > 0 {
				pos := h.position(start)
				n := min(count, uint64(h.Size[2])-start%uint64(h.Size[2]))
				if err := sink.Append(pos.X, pos.Y, pos.Z, int32(n), state); err != nil {
					return err
				}
				start += n
				count -= n
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// position 根据 Z、Y、X 从快到慢的排列恢复绝对坐标。
func (h *nativeStructure) position(index uint64) celler.BlockPos {
	row := index / uint64(h.Size[2])
	return celler.BlockPos{
		X: h.Origin[0] + int32(row/uint64(h.Size[1])),
		Y: h.Origin[1] + int32(row%uint64(h.Size[1])),
		Z: h.Origin[2] + int32(index%uint64(h.Size[2])),
	}
}

// placeEntities 按线性下标放置方块实体，按原点平移普通实体的浮点坐标。
func (h *nativeStructure) placeEntities(sink *world.Store) error {
	volume := int64(h.Size[0]) * int64(h.Size[1]) * int64(h.Size[2])
	for key, data := range h.Structure.Palette.Default.Positions {
		if data.Entity == nil {
			continue
		}
		var index int64
		if _, err := fmt.Sscan(key, &index); err != nil || index < 0 || index >= volume {
			return fmt.Errorf("mcstructure: invalid block position %q", key)
		}
		pos := h.position(uint64(index))
		value := maps.Clone(data.Entity)
		value["x"], value["y"], value["z"] = pos.X, pos.Y, pos.Z
		sink.AddTile(world.Tile{Pos: pos, NBT: value})
	}
	for _, raw := range h.Structure.Entities {
		pos, ok := stream.Float3(raw["Pos"])
		if !ok {
			return fmt.Errorf("mcstructure: entity missing Pos")
		}
		value := maps.Clone(raw)
		value["Pos"] = []float32{float32(pos[0]) + float32(h.Origin[0]), float32(pos[1]) + float32(h.Origin[1]), float32(pos[2]) + float32(h.Origin[2])}
		sink.AddEntity(value)
	}
	return nil
}
