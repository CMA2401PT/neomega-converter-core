package java

import (
	"maps"

	"celler"
	"neomega-converter-core/internal/mcid"
	"neomega-converter-core/structure/internal/world"
	nbt "neomega-nbt/presets/v1"
)

// PlaceBlockEntity 把方块实体搬到 Java 世界坐标：保留其余字段，重写 id 和 x/y/z。
// data 是 Sponge 的 Data 内容或原版方块实体的字段表；pos 相对于调用方给定的 origin。
func (s *Builder) PlaceBlockEntity(pos, origin [3]int32, id string, data nbt.Compound) {
	x, y, z := pos[0]+origin[0], pos[1]+origin[1], pos[2]+origin[2]
	value := nbt.Compound{}
	if data != nil {
		value = maps.Clone(data)
	}
	value["id"] = mcid.Namespaced(id)
	value["x"], value["y"], value["z"] = x, y, z
	s.store.AddTile(world.Tile{Pos: celler.BlockPos{X: x, Y: y, Z: z}, NBT: value})
}

// PlaceEntity 保留实体字段，把源坐标平移到世界坐标。id 为空时保留模板自身的原始 id。
func (s *Builder) PlaceEntity(data nbt.Compound, pos [3]float64, origin [3]int32, id string) {
	value := maps.Clone(data)
	if id != "" {
		value["id"] = mcid.Namespaced(id)
	}
	value["Pos"] = []float64{pos[0] + float64(origin[0]), pos[1] + float64(origin[1]), pos[2] + float64(origin[2])}
	s.store.AddEntity(value)
}
