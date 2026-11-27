// Package items 生成两侧物品名、物品变体和组件编号的对应关系。
package items

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"neomega-blocks/blockconv"
	"neomega-converter-core/internal/mcid"
	lookup "neomega-converter-core/mapping/items"
)

type rawItem struct {
	BedrockIdentifier   string `json:"bedrock_identifier"`
	BedrockData         int32  `json:"bedrock_data"`
	FirstBlockRuntimeID *int32 `json:"firstBlockRuntimeId"`
}
type itemKey struct {
	name string
	data int32
}

// Build 保留每个 Java 物品的 Bedrock 名和变体，反查时优先选同名的 Java 物品。
func Build(source, supplements []byte, schema blockconv.Schema) (lookup.Data, error) {
	var data lookup.Data
	var raw map[string]rawItem
	if err := json.Unmarshal(source, &raw); err != nil {
		return data, fmt.Errorf("items.json: %w", err)
	}
	if err := json.Unmarshal(supplements, &data.Supplements); err != nil {
		return data, err
	}
	if data.Aliases == nil {
		data.Aliases = make(map[string]string)
	}

	forward := make(map[itemKey]string)
	for _, java := range slices.Sorted(maps.Keys(raw)) {
		item := raw[java]
		name := mcid.Namespaced(item.BedrockIdentifier)
		if name == "" {
			return data, fmt.Errorf("物品 %q 缺少 bedrock_identifier", java)
		}
		data.JavaToBedrock = append(data.JavaToBedrock, lookup.JavaToBedrockEntry{Java: java, Bedrock: name, Data: item.BedrockData})
		key := itemKey{name: name, data: item.BedrockData}
		// 按 Java 名排序后，首个候选是稳定的默认选择。同名候选出现时覆盖它。
		if _, exists := forward[key]; !exists || name == java {
			forward[key] = java
		}
		if disc, ok := strings.CutPrefix(name, "minecraft:music_disc_"); ok {
			data.Aliases["minecraft:record_"+disc] = name
		}
	}
	for key, java := range forward {
		data.BedrockToJava = append(data.BedrockToJava, lookup.BedrockToJavaEntry{Bedrock: key.name, Data: key.data, Java: java})
	}
	sort.Slice(data.BedrockToJava, func(i, j int) bool {
		a, b := data.BedrockToJava[i], data.BedrockToJava[j]
		if a.Bedrock == b.Bedrock {
			return a.Data < b.Data
		}
		return a.Bedrock < b.Bedrock
	})
	return data, checkBlockItems(schema, data.BedrockToJava, raw)
}

// 种子等物品名与放置的方块不同。超过 2% 的块物品无法对应时，供校验的属性域很可能选错了版本。
func checkBlockItems(schema blockconv.Schema, entries []lookup.BedrockToJavaEntry, raw map[string]rawItem) error {
	var blockItems, mismatches int
	for _, entry := range entries {
		if raw[entry.Java].FirstBlockRuntimeID == nil {
			continue
		}
		blockItems++
		if _, ok := schema.BlockProperties(entry.Java); !ok {
			mismatches++
		}
	}
	if blockItems == 0 {
		return errors.New("items.json 中没有块物品，Geyser 版本可能不对")
	}
	if mismatches*50 > blockItems {
		return fmt.Errorf("块物品名称校验失败：%d/%d 不在 Java 方块表中", mismatches, blockItems)
	}
	return nil
}
