package world

import (
	"fmt"
	"math"

	"neomega-blocks/ir"
)

const Air ir.IRBlock = "minecraft:air []"

// 默认主世界高度。更高的 Java 结构由数据包声明扩展范围。
const (
	MinY int32 = -64
	MaxY int32 = 320
)

// IsAir 判断方块是否为空气；结构文件里的空气有三种写法，空串表示调色板空洞。
func IsAir(block ir.IRBlock) bool {
	switch block {
	case "", "minecraft:air []", "minecraft:cave_air []", "minecraft:void_air []":
		return true
	default:
		return false
	}
}

// SpawnPoint 把出生点放在结构顶面中心上方两格，打开时不会站在方块里面。
func SpawnPoint(min, max [3]int32) [3]int32 {
	return [3]int32{
		min[0] + (max[0]-min[0])/2,
		max[1] + 2,
		min[2] + (max[2]-min[2])/2,
	}
}

// FloorCell 返回浮点坐标落在哪个 cell 宽的格子里，负数向下取整。
func FloorCell(pos float64, cell int32) int32 {
	return int32(math.Floor(pos / float64(cell)))
}

// HeightOffset 尽量保留源高度；需要时整体平移，使 384 格高的结构也能完整放入主世界。
func HeightOffset(minY, maxY int32) (int32, error) {
	height := maxY - minY
	if height > 2096 {
		return 0, fmt.Errorf("structure: height %d exceeds supported Java height 2096", height)
	}
	if height > 384 {
		// 超过 384 格的结构靠数据包抬高世界高度，从主世界底部开始放。
		return MinY - minY, nil
	}
	if minY < MinY {
		return MinY - minY, nil
	}
	if maxY > MaxY {
		return MaxY - maxY, nil
	}
	return 0, nil
}
