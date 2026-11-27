package javafields

import (
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world/java"
	nbt "neomega-nbt/presets/v1"
)

// TilePosition 读取方块实体的坐标：Sponge 包装写在 Pos，原版写 x/y/z；Pos 优先。
func TilePosition(tile nbt.Compound) ([3]int32, bool) {
	if pos, ok := stream.Int3(tile["Pos"]); ok {
		return pos, true
	}
	x, okX := stream.Int32(tile["x"])
	y, okY := stream.Int32(tile["y"])
	z, okZ := stream.Int32(tile["z"])
	return [3]int32{x, y, z}, okX && okY && okZ
}

// TilePayload 取方块实体真正的字段表：Sponge 包装把内容放在 Data 下，原版平铺在同一层。
// 只有带 Pos 的条目才按包装解开，避免把普通条目里同名的 Data 当成内容。
func TilePayload(tile nbt.Compound) nbt.Compound {
	if _, wrapped := stream.Int3(tile["Pos"]); !wrapped {
		return tile
	}
	if data, ok := tile["Data"].(map[string]any); ok {
		return data
	}
	return tile
}

// PlaceRelativeEntities 将带有 id 和 Pos 的普通实体放在给定的区域原点旁。
func PlaceRelativeEntities(dst *java.Builder, entities []nbt.Compound, origin [3]int32) {
	for _, entity := range entities {
		id := stream.ID(entity)
		pos, ok := stream.Float3(entity["Pos"])
		if id != "" && ok {
			dst.PlaceEntity(entity, pos, origin, id)
		}
	}
}
