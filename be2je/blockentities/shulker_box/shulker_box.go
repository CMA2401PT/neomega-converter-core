package shulker_box

import (
	"fmt"
	"neomega-converter-core/conversiondata"

	"neomega-blocks/ir"
	"neomega-converter-core/be2je/blockentities"
	"neomega-converter-core/be2je/blockentities/container"
)

const ID string = "ShulkerBox"

func Convert(resources *conversiondata.BedrockToJavaItems, input blockentities.Input) (blockentities.Result, error) {
	// Bedrock 把朝向放在实体 NBT 中，基础方块状态无法提供它。
	directions := [...]string{"down", "up", "north", "south", "west", "east"}
	facing, ok := input.Source["facing"].(int8)
	if !ok || facing < 0 || int(facing) >= len(directions) {
		return blockentities.Result{}, fmt.Errorf("shulker box facing must be a Byte in 0..5")
	}
	states := input.Base.States().Set("facing", directions[facing])
	state := ir.IRBlock(input.Base.NameWithNameSpace() + " " + string(states)).Tidy()
	// Java 所有颜色的潜影盒共用一个方块实体 id，箱内物品照常转换。
	entity, err := container.Common(resources, input, "minecraft:shulker_box")
	if err != nil {
		return blockentities.Result{}, err
	}
	return blockentities.Result{State: state, BlockEntity: entity}, nil
}
