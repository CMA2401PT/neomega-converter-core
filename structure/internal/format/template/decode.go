package template

import (
	"fmt"

	"neomega-converter-core/structure/internal/format/javafields"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world/java"
	nbt "neomega-nbt/presets/v1"
)

// templateFile 是原版结构模板（.nbt）的根标签。
type templateFile struct {
	Size     [3]int32                    `nbt:"size"`
	Palette  []javafields.PaletteEntry   `nbt:"palette"`
	Palettes [][]javafields.PaletteEntry `nbt:"palettes"`
	Blocks   *placementStream            `nbt:"blocks"`
	Entities []templateEntity            `nbt:"entities"`
}

// Decode 按模板的 pos/state 放置方块，并把附带的 nbt 放在同一世界坐标。
func Decode(src stream.Source, dst *java.Builder) error {
	h := &templateFile{Blocks: &placementStream{dir: src.TempDir}}
	defer h.Blocks.Close()
	if err := src.Decode(stream.Bind(h), nbt.EncodingBigEndian); err != nil {
		return err
	}
	for _, size := range h.Size {
		if size <= 0 {
			return fmt.Errorf("nbt: invalid size")
		}
	}
	// 多调色板模板（palettes）按第一个调色板写出。
	if len(h.Palette) == 0 && len(h.Palettes) > 0 {
		h.Palette = h.Palettes[0]
	}
	states, err := javafields.Palette(h.Palette)
	if err != nil {
		return err
	}
	dst.AddPalette(states...)
	offset, err := dst.Fit([3]int32{}, h.Size)
	if err != nil {
		return err
	}
	minimum := [3]int32{0, offset, 0}
	area := dst.Region(minimum, h.Size, false)
	placements, err := h.Blocks.Open()
	if err != nil {
		return err
	}
	defer placements.Close()
	for index := 0; index < h.Blocks.count; index++ {
		pos, state, err := nextPlacement(placements)
		if err != nil {
			return err
		}
		for axis := range 3 {
			if pos[axis] < 0 || pos[axis] >= h.Size[axis] {
				return fmt.Errorf("nbt: block %d outside size", index)
			}
		}
		if err = area.Place(pos, state); err != nil {
			return err
		}
	}
	for _, tile := range h.Blocks.tiles {
		id := stream.ID(tile.NBT)
		if id == "" {
			return fmt.Errorf("nbt: block entity missing id")
		}
		dst.PlaceBlockEntity(tile.Pos, minimum, id, tile.NBT)
	}
	for _, entity := range h.Entities {
		dst.PlaceEntity(entity.NBT, entity.Pos, minimum, "")
	}

	return nil
}

// templateBlock 只暂存一次方块放置；方块实体 NBT 独立于方块数组保留。
type templateBlock struct {
	State int32        `nbt:"state"`
	Pos   [3]int32     `nbt:"pos"`
	NBT   nbt.Compound `nbt:"nbt"`
}

// templateEntity 使用外层 pos 放置实体，并保留 nbt 中的原始字段。
type templateEntity struct {
	Pos [3]float64   `nbt:"pos"`
	NBT nbt.Compound `nbt:"nbt"`
}
