package bed

import (
	"fmt"

	"neomega-blocks/ir"
	"neomega-converter-core/be2je/blockentities"
	"neomega-converter-core/internal/dye"
)

const ID = "Bed"

func Convert(input blockentities.Input) (blockentities.Result, error) {
	// 颜色只存在于 Bedrock NBT，改名时保留基础转换得到的朝向、床头尾和占用状态。
	color, ok := input.Source["color"].(int8)
	name, valid := dye.BedColor(color)
	if !ok || !valid {
		return blockentities.Result{}, fmt.Errorf("bed color must be a Byte in 0..15")
	}
	state := ir.IRBlock("minecraft:" + name + "_bed " + string(input.Base.States())).Tidy()
	return blockentities.Result{State: state}, nil
}
