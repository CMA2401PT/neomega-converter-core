// Package loottable 转换两版引用战利品表时使用的名称和路径。
package loottable

import "strings"

// BedrockPath 把 Java 资源位置换回 Bedrock 的 JSON 路径。
func BedrockPath(path string) string {
	path = strings.TrimPrefix(path, "minecraft:")
	return "loot_tables/" + path + ".json"
}

// JavaID 把 Bedrock 的 JSON 路径换成 Java 资源位置。
func JavaID(path string) string {
	path = strings.TrimPrefix(path, "loot_tables/")
	path = strings.TrimSuffix(path, ".json")
	if strings.ContainsRune(path, ':') {
		return path
	}
	return "minecraft:" + path
}
