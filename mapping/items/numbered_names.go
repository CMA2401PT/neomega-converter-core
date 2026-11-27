package items

import (
	"slices"
	"strings"
)

// NumberedNames 按 Bedrock 编号与 Java 短名查找附魔或药水。
type NumberedNames[N ~int16 | ~int32] struct{ names []string }

// JavaName 返回编号对应的 Java 短名。
func (n NumberedNames[N]) JavaName(id N) (string, bool) {
	if id < 0 || int(id) >= len(n.names) {
		return "", false
	}
	return n.names[id], true
}

// BedrockID 返回首个匹配的编号，同名药水可能占用多个编号。
func (n NumberedNames[N]) BedrockID(name string) (N, bool) {
	index := slices.Index(n.names, strings.TrimPrefix(name, "minecraft:"))
	if index < 0 {
		return 0, false
	}
	return N(index), true
}
