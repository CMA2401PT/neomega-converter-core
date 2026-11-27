package schematic

import (
	"fmt"

	"neomega-blocks/blockconv"
	"neomega-converter-core/structure/internal/format/javafields"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world/java"
	nbt "neomega-nbt/presets/v1"
)

// schematicFile 是 Alpha schematic 的根标签。Blocks、Data、AddBlocks 是三个并行的方块数组。
type schematicFile struct {
	Width        uint16
	Height       uint16
	Length       uint16
	Materials    string
	Blocks       *stream.Numbers
	Data         *stream.Numbers
	AddBlocks    *stream.Numbers
	TileEntities []nbt.Compound
	Entities     []nbt.Compound
}

// Decode 把旧数字 ID 的 schematic 写成 Java 存档。
// Blocks 给低 8 位 ID，AddBlocks 每方块补 4 位高位，Data 给 meta；
// 三个数组各自成游程，合并时每次只推进最短的那一段。
func Decode(src stream.Source, dst *java.Builder, table blockconv.SchematicJava) error {
	h := &schematicFile{
		Blocks:    &stream.Numbers{Dir: src.TempDir},
		Data:      &stream.Numbers{Dir: src.TempDir},
		AddBlocks: &stream.Numbers{Dir: src.TempDir},
	}
	defer h.Blocks.Close()
	defer h.Data.Close()
	defer h.AddBlocks.Close()
	if err := src.Decode(stream.Bind(h), nbt.EncodingBigEndian); err != nil {
		return err
	}
	size := [3]int32{int32(h.Width), int32(h.Height), int32(h.Length)}
	volume := int64(size[0]) * int64(size[1]) * int64(size[2])
	if volume == 0 || h.Blocks.Count != volume || h.Data.Count != volume {
		return fmt.Errorf("schematic: invalid size or Blocks/Data length")
	}
	if h.Materials != "" && h.Materials != "Alpha" {
		return fmt.Errorf("schematic: unsupported Materials %q", h.Materials)
	}
	offset, err := dst.Fit([3]int32{}, size)
	if err != nil {
		return err
	}
	minimum := [3]int32{0, offset, 0}
	area := dst.Region(minimum, size, false)
	ids, err := h.Blocks.Open()
	if err != nil {
		return err
	}
	defer ids.Close()
	meta, err := h.Data.Open()
	if err != nil {
		return err
	}
	defer meta.Close()
	var high *stream.Runs
	if h.AddBlocks.Present() {
		if h.AddBlocks.Count != (volume+1)/2 {
			return fmt.Errorf("schematic: AddBlocks length")
		}
		if high, err = h.AddBlocks.Open(); err != nil {
			return err
		}
		defer high.Close()
	}
	// id<<4|meta 只对应有限几种方块，先查映射，避免同一个状态重复进调色板。
	mapping := make(map[uint16]uint32)
	var highByte uint64
	for index := uint64(0); index < uint64(volume); {
		if ids.Remaining == 0 {
			if err = ids.Next(); err != nil {
				return err
			}
		}
		if meta.Remaining == 0 {
			if err = meta.Next(); err != nil {
				return err
			}
		}
		n := min(ids.Remaining, meta.Remaining)
		id := uint16(ids.Value)
		if high != nil {
			// AddBlocks 一个字节放两个方块的高 4 位：偶数格在低半字节，奇数格在高半字节。
			n = 1
			if index%2 == 0 {
				if highByte, err = high.One(); err != nil {
					return err
				}
			}
			id |= uint16(highByte>>(4*(index%2))&15) << 8
		}
		metaValue := uint8(meta.Value & 15)
		key := id<<4 | uint16(metaValue)
		paletteIndex, found := mapping[key]
		if !found {
			block, ok := table.SchematicToJava(id, uint16(metaValue))
			if !ok {
				return fmt.Errorf("schematic: unknown block %d:%d", id, metaValue)
			}
			paletteIndex = dst.AddPalette(block)
			mapping[key] = paletteIndex
		}
		if err = area.PlaceRun(index, n, paletteIndex); err != nil {
			return err
		}
		ids.Remaining -= n
		meta.Remaining -= n
		index += n
	}
	for _, tile := range h.TileEntities {
		pos, ok := javafields.TilePosition(tile)
		id := stream.ID(tile)
		if !ok || id == "" {
			return fmt.Errorf("schematic: invalid tile entity")
		}
		dst.PlaceBlockEntity(pos, minimum, id, javafields.TilePayload(tile))
	}
	javafields.PlaceRelativeEntities(dst, h.Entities, minimum)
	return nil
}
