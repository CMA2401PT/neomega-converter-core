package banner

import (
	"fmt"
	"neomega-converter-core/mapping"
	"neomega-converter-core/mapping/patterns"
	"strings"

	"neomega-blocks/ir"
	"neomega-converter-core/be2je/blockentities"

	nbt "neomega-nbt/presets/v1"
)

const ID string = "Banner"

func Convert(table *patterns.Table, input blockentities.Input) (blockentities.Result, error) {
	// 旗帜底色使用 Bedrock 的染料编号，不能沿用基础映射的颜色。
	base, ok := input.Source["Base"].(int32)
	if !ok || base < 0 || int(base) >= len(mapping.DyeNames) {
		return blockentities.Result{}, fmt.Errorf("banner Base must be an Int in 0..15")
	}
	suffix := "_banner"
	if strings.Contains(input.Base.NameWithNameSpace(), "wall") {
		suffix = "_wall_banner"
	}
	state := ir.IRBlock("minecraft:" + mapping.DyeNames[mapping.JavaDye(base)] + suffix + " " + string(input.Base.States())).Tidy()

	patterns, err := convertPatterns(table, input.Source)
	if err != nil {
		return blockentities.Result{}, err
	}
	entity := nbt.Compound{"id": "minecraft:banner", "patterns": patterns}
	return blockentities.Result{State: state, BlockEntity: entity}, nil
}

// convertPatterns 把 Bedrock 的 Pattern/Color 列表换成 Java 的图案名与染料名。
// 不认识的图案代码整条跳过，和 mcconv 一样保住旗帜本身。
func convertPatterns(table *patterns.Table, source nbt.Compound) ([]nbt.Compound, error) {
	raw, exists := source["Patterns"]
	if !exists {
		return []nbt.Compound{}, nil
	}
	list, ok := nbt.Compounds(raw)
	if !ok {
		return nil, fmt.Errorf("banner Patterns must be a compound list")
	}
	patterns := make([]nbt.Compound, 0, len(list))
	for _, layer := range list {
		code, _ := layer["Pattern"].(string)
		if code == "" {
			continue
		}
		name, ok := table.BannerPattern(code)
		if !ok {
			continue
		}
		color := int32(15)
		if value, ok := layer["Color"].(int32); ok && value >= 0 && value <= 15 {
			color = value
		}
		patterns = append(patterns, nbt.Compound{
			"pattern": name,
			"color":   mapping.DyeNames[mapping.JavaDye(color)],
		})
	}
	return patterns, nil
}
