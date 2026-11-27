// Package patterns 生成旗帜图案名称与 Bedrock 图案代码的双向对应关系。
package patterns

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"neomega-converter-core/mapping"
	lookup "neomega-converter-core/mapping/patterns"
)

type rawPattern struct {
	ID string `json:"id"`
}

// Build 用版本补充规则填入上游缺少的方向，两侧已有的映射各自优先。
func Build(source, supplements []byte) (lookup.Data, error) {
	var data lookup.Data
	var raw map[string]rawPattern
	if err := json.Unmarshal(source, &raw); err != nil {
		return data, fmt.Errorf("banner_patterns.json: %w", err)
	}
	var extra map[string]string
	if err := json.Unmarshal(supplements, &extra); err != nil {
		return data, err
	}
	forward, reverse := make(map[string]string), make(map[string]string)
	for _, name := range slices.Sorted(maps.Keys(raw)) {
		code := raw[name].ID
		if code != "" {
			java := mapping.Namespaced(name)
			forward[code], reverse[java] = java, code
		}
	}
	for _, java := range slices.Sorted(maps.Keys(extra)) {
		code := extra[java]
		if _, exists := forward[code]; !exists {
			forward[code] = java
		}
		if _, exists := reverse[java]; !exists {
			reverse[java] = code
		}
	}
	for _, code := range slices.Sorted(maps.Keys(forward)) {
		data.Forward = append(data.Forward, lookup.Entry{Code: code, Java: forward[code]})
	}
	for _, java := range slices.Sorted(maps.Keys(reverse)) {
		data.Reverse = append(data.Reverse, lookup.ReverseEntry{Java: java, Code: reverse[java]})
	}
	return data, nil
}
