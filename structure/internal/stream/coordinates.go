package stream

import (
	nbt "neomega-nbt/presets/v1"
)

// Int32 读取 NBT 的 byte、short、int，以及放得进 int32 的 long。
// 结构文件里尺寸有时是 short，有时是 int，调用处不应各自再判断类型。
func Int32(value any) (int32, bool) {
	switch typed := value.(type) {
	case int8:
		return int32(typed), true
	case int16:
		return int32(typed), true
	case int32:
		return typed, true
	case int64:
		if typed != int64(int32(typed)) {
			return 0, false
		}
		return int32(typed), true
	default:
		return 0, false
	}
}

// Int3 接收结构坐标的 IntArray 或 Int List，其余 NBT 数组仍保留原始标签类型。
func Int3(value any) ([3]int32, bool) {
	switch pos := value.(type) {
	case [3]int32:
		return pos, true
	case []int32:
		if len(pos) == 3 {
			return [3]int32{pos[0], pos[1], pos[2]}, true
		}
	}
	return [3]int32{}, false
}

// Float3 接收实体坐标的 Double 或 Float 列表，统一成三个 float64。
func Float3(value any) ([3]float64, bool) {
	switch typed := value.(type) {
	case []float64:
		if len(typed) != 3 {
			return [3]float64{}, false
		}
		return [3]float64(typed), true
	case []float32:
		if len(typed) != 3 {
			return [3]float64{}, false
		}
		return [3]float64{float64(typed[0]), float64(typed[1]), float64(typed[2])}, true
	default:
		return [3]float64{}, false
	}
}

// ID 读取方块实体或实体的 id：Sponge 用 Id，原版用小写 id，两种写法都出现在结构文件里。
func ID(compound nbt.Compound) string {
	if id, _ := compound["Id"].(string); id != "" {
		return id
	}
	id, _ := compound["id"].(string)
	return id
}
