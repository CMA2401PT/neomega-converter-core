package entities

import "slices"

// BoatWoods 按 Bedrock Variant 的编号顺序保存船材质。
type BoatWoods struct{ woods []string }

// Wood 返回船变体的材质短名。
func (b BoatWoods) Wood(variant int64) (string, bool) {
	if variant < 0 || variant >= int64(len(b.woods)) {
		return "", false
	}
	return b.woods[variant], true
}

// BedrockVariant 返回材质对应的 Bedrock 船变体编号。
func (b BoatWoods) BedrockVariant(wood string) (int32, bool) {
	index := slices.Index(b.woods, wood)
	if index < 0 {
		return 0, false
	}
	return int32(index), true
}
