package schem

import (
	"fmt"
	"maps"
	"reflect"

	"neomega-converter-core/structure/internal/format/javafields"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world/java"
	rawnbt "neomega-nbt"
	goencode "neomega-nbt/encoder-go-object"
	nbt "neomega-nbt/presets/v1"
)

// blockFields 是 Sponge v3 的 Blocks 子标签：调色板、方块数组和方块实体。
type blockFields struct {
	Palette       map[string]int32
	Data          *stream.Numbers
	BlockEntities []nbt.Compound
}

// schematicFile 同时接收 Sponge v1/v2（字段在根上）和 v3（字段在 Schematic 下）两种布局。
type schematicFile struct {
	Version       int32
	DataVersion   int32
	Width         uint16
	Height        uint16
	Length        uint16
	Palette       map[string]int32
	BlockData     *stream.Numbers
	BlockEntities []nbt.Compound
	TileEntities  []nbt.Compound
	Entities      []nbt.Compound
	Blocks        blockFields
}

// spongeSection 把不同版本中同名的字段写到同一个目标。普通字段由 NBT 库按结构体标签查找。
type spongeSection struct {
	goencode.CompoundConstructor
	sections map[string]spongeSection
}

func (s spongeSection) GetReceiver(tag rawnbt.HighLevelValueType) (goencode.ValueReceiver, error) {
	if !tag.IsCompound() {
		return goencode.ValueReceiver{}, fmt.Errorf("schem: expected compound, got %s", tag)
	}
	return goencode.ValueReceiver{CompoundConstructor: s}, nil
}

// 根与 Schematic 可能各自提供一部分字段，进入包装层时要保留已经读到的值。
func (s spongeSection) OnResetCompound() error { return nil }

func (s spongeSection) GetTagPointer(key string, tag rawnbt.HighLevelValueType) (any, error) {
	if section, ok := s.sections[key]; ok {
		return section, nil
	}
	return s.CompoundConstructor.GetTagPointer(key, tag)
}

// Decode 把 Sponge 的调色板和方块游程放进 Java 世界。v1/v2 把 BlockData 放在根上，v3 把它放进 Schematic，
// 根上的 Blocks 只在 v3 存在，所以两种布局共用同一个接收器。
func Decode(src stream.Source, dst *java.Builder) error {
	h := &schematicFile{BlockData: &stream.Numbers{Dir: src.TempDir, Varints: true}}
	h.Blocks.Data = &stream.Numbers{Dir: src.TempDir, Varints: true}
	defer h.BlockData.Close()
	defer h.Blocks.Data.Close()
	opt := goencode.EncodeOption{TagName: "nbt"}
	blocks := spongeSection{CompoundConstructor: goencode.NewPtrStructCompoundConstructor(reflect.ValueOf(&h.Blocks).Elem(), opt)}
	body := spongeSection{
		CompoundConstructor: goencode.NewPtrStructCompoundConstructor(reflect.ValueOf(h).Elem(), opt),
		sections:            map[string]spongeSection{"Blocks": blocks},
	}
	root := spongeSection{CompoundConstructor: body.CompoundConstructor, sections: map[string]spongeSection{"Schematic": body, "Blocks": blocks}}
	if err := src.Decode(root, nbt.EncodingBigEndian); err != nil {
		return err
	}
	if h.Version < 1 || h.Version > 3 {
		return fmt.Errorf("schem: unsupported version %d", h.Version)
	}
	size := [3]int32{int32(h.Width), int32(h.Height), int32(h.Length)}
	offset, err := dst.Fit([3]int32{}, size)
	if err != nil {
		return err
	}
	minimum := [3]int32{0, offset, 0}
	area := dst.Region(minimum, size, false)
	palette, data, tiles := h.Palette, h.BlockData, h.BlockEntities
	switch h.Version {
	case 1:
		// v1 的方块实体叫 TileEntities，从 v2 起才叫 BlockEntities。
		tiles = h.TileEntities
	case 3:
		palette, data, tiles = h.Blocks.Palette, h.Blocks.Data, h.Blocks.BlockEntities
	}
	states, err := parseSchemPalette(palette)
	if err != nil {
		return err
	}
	dst.AddPalette(states...)
	volume := int64(size[0]) * int64(size[1]) * int64(size[2])
	if volume == 0 || data.Count != volume {
		return fmt.Errorf("schem: block count %d, expected %d", data.Count, volume)
	}
	index := uint64(0)
	if err = data.EachRun(func(value, count uint64) error {
		err := area.PlaceRun(index, count, uint32(value))
		index += count
		return err
	}); err != nil {
		return err
	}
	for _, tile := range tiles {
		pos, ok := javafields.TilePosition(tile)
		id := stream.ID(tile)
		if !ok || id == "" {
			return fmt.Errorf("schem: invalid block entity Pos/Id")
		}
		dst.PlaceBlockEntity(pos, minimum, id, javafields.TilePayload(tile))
	}
	for _, raw := range h.Entities {
		pos, ok := stream.Float3(raw["Pos"])
		id := stream.ID(raw)
		if ok && id != "" {
			payload := entityPayload(raw)
			// 旧文件的 Data 内也可能带有大写 Id，沿用原有的命名优先级。
			if nested, ok := payload["Id"].(string); ok && nested != "" {
				id = nested
			}
			dst.PlaceEntity(payload, pos, minimum, id)
		}
	}
	return nil
}

// entityPayload 取出 Sponge v3 的实体内容，旧版则保留平铺的额外字段。
func entityPayload(raw nbt.Compound) nbt.Compound {
	if data, ok := raw["Data"].(map[string]any); ok {
		return data
	}
	data := maps.Clone(raw)
	delete(data, "Id")
	delete(data, "Data")
	return data
}
