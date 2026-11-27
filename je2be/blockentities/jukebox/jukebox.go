// Package jukebox 把 Java 唱片机转回 Bedrock。
package jukebox

import (
	"neomega-converter-core/conversiondata"
	"neomega-converter-core/je2be/blockentities"
	"neomega-converter-core/je2be/items"
	nbt "neomega-nbt/presets/v1"
)

const ID = "minecraft:jukebox"

func Convert(resources *conversiondata.JavaToBedrockItems, input blockentities.Input) (blockentities.Result, error) {
	entity := nbt.Compound{"id": "Jukebox"}
	if raw, ok := input.Source["RecordItem"].(nbt.Compound); ok {
		if converted := items.ConvertItem(resources, raw, input.ReportItem); converted != nil {
			delete(converted, "Slot")
			entity["RecordItem"] = converted
		}
	}
	return blockentities.Result{State: input.Base, BlockEntity: entity}, nil
}
