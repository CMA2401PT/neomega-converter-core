// Package biomes 生成 Java 群系名称与 Bedrock 编号的双向对应关系。
package biomes

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"neomega-converter-core/internal/mcid"
	lookup "neomega-converter-core/mapping/biomes"
)

type rawBiome struct {
	BedrockID int32 `json:"bedrock_id"`
}

// Build 为每个 Java 群系保留原始编号，同一编号反查时优先选同名群系。
func Build(geyser, bedrock []byte) (lookup.Data, error) {
	var data lookup.Data
	var javaBiomes map[string]rawBiome
	if err := json.Unmarshal(geyser, &javaBiomes); err != nil {
		return data, fmt.Errorf("biomes.json: %w", err)
	}
	var bedrockIDs map[string]int32
	if err := json.Unmarshal(bedrock, &bedrockIDs); err != nil {
		return data, fmt.Errorf("biome_id_map.json: %w", err)
	}
	names := make(map[int32]string)
	for _, name := range slices.Sorted(maps.Keys(bedrockIDs)) {
		names[bedrockIDs[name]] = name
	}
	forward := make(map[int32]string)
	for _, java := range slices.Sorted(maps.Keys(javaBiomes)) {
		id := javaBiomes[java].BedrockID
		data.JavaToBedrock = append(data.JavaToBedrock, lookup.JavaToBedrockEntry{Java: java, ID: id})
		if _, exists := forward[id]; !exists || java == mcid.Namespaced(names[id]) {
			forward[id] = java
		}
	}
	for _, id := range slices.Sorted(maps.Keys(forward)) {
		data.BedrockToJava = append(data.BedrockToJava, lookup.BedrockToJavaEntry{ID: id, Bedrock: names[id], Java: forward[id]})
	}
	return data, nil
}
