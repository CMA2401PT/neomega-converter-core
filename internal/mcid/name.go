// Package mcid 处理 Minecraft 资源标识符的默认命名空间。
package mcid

import "strings"

// Namespaced 补齐省略的 Minecraft 命名空间。
func Namespaced(name string) string {
	if name == "" {
		return ""
	}
	if strings.ContainsRune(name, ':') {
		return name
	}
	return "minecraft:" + name
}
