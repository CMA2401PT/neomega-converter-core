// Package banner 把 Java 旗帜底色与图案转回 Bedrock。
package banner

import (
	"strings"

	"neomega-converter-core/internal/dye"
	"neomega-converter-core/je2be/blockentities"
	"neomega-converter-core/mapping/bannerpatterns"
	nbt "neomega-nbt/presets/v1"
)

const ID = "minecraft:banner"

func Convert(table *bannerpatterns.Table, input blockentities.Input) (blockentities.Result, error) {
	entity := nbt.Compound{"id": "Banner", "Type": int32(0)}
	// Java 颜色在方块名里；Bedrock 的 Base 是 0 黑..15 白。
	color := strings.TrimSuffix(strings.TrimSuffix(input.SourceState.ShortName(), "_wall_banner"), "_banner")
	if code, ok := dye.BannerCode(color); ok {
		entity["Base"] = code
	}
	patterns := []nbt.Compound{}
	if raw, exists := input.Source["patterns"]; exists {
		list, _ := nbt.Compounds(raw)
		for _, layer := range list {
			name, _ := layer["pattern"].(string)
			code, ok := table.BedrockCode(name)
			if !ok {
				continue
			}
			color, _ := layer["color"].(string)
			// 缺失或未知的颜色沿用 Bedrock 旗帜的 0 号颜色（黑色）。
			colorCode, _ := dye.BannerCode(color)
			patterns = append(patterns, nbt.Compound{
				"Pattern": code,
				"Color":   colorCode,
			})
		}
	}
	entity["Patterns"] = patterns
	return blockentities.Result{State: input.Base, BlockEntity: entity}, nil
}
