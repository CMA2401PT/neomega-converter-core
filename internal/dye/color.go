// Package dye 解释床、旗帜和告示牌各自使用的染料编码。
package dye

import "strings"

// 床按白到黑排列。旗帜的编号正好相反。
var palette = [...]struct {
	name string
	rgb  int32
}{
	{"white", 0xF9FFFE},
	{"orange", 0xF9801D},
	{"magenta", 0xC74EBD},
	{"light_blue", 0x3AB3DA},
	{"yellow", 0xFED83D},
	{"lime", 0x80C71F},
	{"pink", 0xF38BAA},
	{"gray", 0x474F52},
	{"light_gray", 0x9D9D97},
	{"cyan", 0x169C9C},
	{"purple", 0x8932B8},
	{"blue", 0x3C44AA},
	{"brown", 0x835432},
	{"green", 0x5E7C16},
	{"red", 0xB02E26},
	{"black", 0x1D1D21},
}

// BedColor 返回 Bedrock 床的 color 字段对应的染料名。
func BedColor(code int8) (string, bool) {
	if code < 0 || int(code) >= len(palette) {
		return "", false
	}
	return palette[code].name, true
}

// BannerColor 返回 Bedrock 旗帜底色或图案颜色对应的染料名。
func BannerColor(code int32) (string, bool) {
	if code < 0 || int(code) >= len(palette) {
		return "", false
	}
	return palette[len(palette)-1-int(code)].name, true
}

// BannerCode 将 Java 染料名转成 Bedrock 旗帜的颜色编号。
func BannerCode(name string) (int32, bool) {
	name = strings.TrimPrefix(name, "minecraft:")
	for i, color := range palette {
		if name == color.name {
			return int32(len(palette) - 1 - i), true
		}
	}
	return 0, false
}

// RGB 返回 Java 染料名对应的 24 位颜色值。
func RGB(name string) (int32, bool) {
	name = strings.TrimPrefix(name, "minecraft:")
	for _, color := range palette {
		if name == color.name {
			return color.rgb, true
		}
	}
	return 0, false
}

// NearestName 按 RGB 三个通道的平方距离选出最接近的染料。
func NearestName(rgb int32) string {
	name := "black"
	best := int32(3*255*255 + 1)
	for _, dye := range palette {
		r := (rgb>>16)&255 - (dye.rgb>>16)&255
		g := (rgb>>8)&255 - (dye.rgb>>8)&255
		b := rgb&255 - dye.rgb&255
		// 平方距离保留同样的大小关系，无需开方。
		distance := r*r + g*g + b*b
		if distance < best {
			best, name = distance, dye.name
		}
	}
	return name
}
