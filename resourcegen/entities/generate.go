package entities

import (
	"encoding/json"
	"fmt"
	"sort"

	"neomega-converter-core/internal/mcid"
	lookup "neomega-converter-core/mapping/entities"
)

func Names(data []byte) ([]string, error) {
	var raw map[string]int32
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("entity_id_map.json: %w", err)
	}
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, mcid.Namespaced(name))
	}
	sort.Strings(names)
	return names, nil
}

// Build 将上游实体清单与两侧异名、要跳过的实体和船材质规则装配在一起。
func Build(source, supplements []byte) (lookup.Data, error) {
	var data lookup.Data
	names, err := Names(source)
	if err != nil {
		return data, err
	}
	data.Names = names
	err = json.Unmarshal(supplements, &data.Supplements)
	return data, err
}
