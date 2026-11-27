package litematic

import (
	"fmt"
	"maps"
	"slices"

	"neomega-converter-core/structure/internal/format/javafields"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world/java"
	rawnbt "neomega-nbt"
	goencode "neomega-nbt/encoder-go-object"
	nbt "neomega-nbt/presets/v1"
)

// vector 是 NBT 里的三字段整数坐标。
type vector struct {
	X int32 `nbt:"x"`
	Y int32 `nbt:"y"`
	Z int32 `nbt:"z"`
}

// region 是一个 litematic 区域。Size 可以为负，表示区域从 Position 往负方向展开。
type region struct {
	Position          vector
	Size              vector
	BlockStatePalette []javafields.PaletteEntry
	BlockStates       *stream.Numbers
	TileEntities      []nbt.Compound
	Entities          []nbt.Compound
}

// regionMap 接收 Regions 下按名字排列的区域；每个区域自己带一份方块数组。
type regionMap struct {
	dir     string
	regions map[string]*region
}

func (r *regionMap) GetReciver(rawnbt.HighLevelValueType) (goencode.ValueReciver, error) {
	return goencode.ValueReciver{CompoundConstructor: r}, nil
}
func (r *regionMap) OnResetCompound() error  { r.regions = make(map[string]*region); return nil }
func (r *regionMap) OnNextElement() error    { return nil }
func (r *regionMap) OnCompoundFinish() error { return nil }
func (r *regionMap) GetTagPointer(name string, _ rawnbt.HighLevelValueType) (any, error) {
	region := &region{BlockStates: &stream.Numbers{Dir: r.dir}}
	r.regions[name] = region
	return stream.Bind(region), nil
}

// bounds 返回区域的最小角与尺寸；负尺寸把最小角挪到负方向那一端。
func (r *region) bounds() (minimum, size [3]int32) {
	minimum = [3]int32{r.Position.X, r.Position.Y, r.Position.Z}
	size = [3]int32{r.Size.X, r.Size.Y, r.Size.Z}
	for axis := range 3 {
		if size[axis] < 0 {
			minimum[axis] += size[axis] + 1
			size[axis] = -size[axis]
		}
	}
	return
}

// litematicFile 是 litematic 的根标签。一个文件可以有多个命名区域，按名字排序后依次铺开。
type litematicFile struct {
	Version int32
	Regions *regionMap
}

// Decode 把 litematic 写成 Java 存档。后铺的区域覆盖先铺的：同范围的方块实体要清掉，
// 空气也要真正写下去。
func Decode(src stream.Source, dst *java.Builder) error {
	h := &litematicFile{Regions: &regionMap{dir: src.TempDir}}
	defer func() {
		for _, region := range h.Regions.regions {
			region.BlockStates.Close()
		}
	}()
	if err := src.Decode(stream.Bind(h), nbt.EncodingBigEndian); err != nil {
		return err
	}
	if h.Version < 4 || h.Version > 7 {
		return fmt.Errorf("litematic: unsupported version %d", h.Version)
	}
	names := slices.Sorted(maps.Keys(h.Regions.regions))
	if len(names) == 0 {
		return fmt.Errorf("litematic: no regions")
	}
	minimum, extent := h.Regions.regions[names[0]].bounds()
	maximum := [3]int32{minimum[0] + extent[0], minimum[1] + extent[1], minimum[2] + extent[2]}
	for _, name := range names {
		low, size := h.Regions.regions[name].bounds()
		for axis := range 3 {
			if size[axis] <= 0 {
				return fmt.Errorf("litematic: invalid region size")
			}
			minimum[axis] = min(minimum[axis], low[axis])
			maximum[axis] = max(maximum[axis], low[axis]+size[axis])
		}
	}
	offset, err := dst.Fit(minimum, maximum)
	if err != nil {
		return err
	}

	for position, name := range names {
		region := h.Regions.regions[name]
		low, size := region.bounds()
		low[1] += offset
		area := dst.Region(low, size, position > 0)
		palette, err := javafields.Palette(region.BlockStatePalette)
		if err != nil {
			return err
		}
		base := dst.AddPalette(palette...)
		volume := uint64(size[0]) * uint64(size[1]) * uint64(size[2])
		err = region.eachRun(name, volume, func(start, length uint64, state uint32) error {
			if int(state) >= len(palette) {
				return fmt.Errorf("litematic: palette index %d", state)
			}
			return area.PlaceRun(start, length, base+state)
		})
		if err != nil {
			return err
		}
		for _, tile := range region.TileEntities {
			pos, ok := javafields.TilePosition(tile)
			id := stream.ID(tile)
			if !ok || id == "" {
				return fmt.Errorf("litematic: invalid tile entity")
			}
			dst.PlaceBlockEntity(pos, low, id, tile)
		}
		// 实体坐标相对区域原点，负尺寸时原点不是最小角。
		origin := [3]int32{region.Position.X, region.Position.Y + offset, region.Position.Z}
		javafields.PlaceRelativeEntities(dst, region.Entities, origin)
	}
	return nil
}
