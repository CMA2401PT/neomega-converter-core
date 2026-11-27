// 将 generate.py 已核对的主题输入编译为运行时可读取的归档。
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"neomega-blocks/blockconv"
	"neomega-converter-core/internal/mappingfile"
	"neomega-converter-core/mapping/metadata"
	"neomega-converter-core/resourcegen/biomes"
	"neomega-converter-core/resourcegen/entities"
	"neomega-converter-core/resourcegen/items"
	"neomega-converter-core/resourcegen/patterns"
)

type request struct {
	metadata.Info
	Inputs      map[string]json.RawMessage
	Supplements json.RawMessage
	SchemaPath  string
}

func build(r request) (any, error) {
	switch r.Topic {
	case "biomes":
		return biomes.Build(r.Inputs["biomes.json"], r.Inputs["biome_id_map.json"])
	case "patterns":
		return patterns.Build(r.Inputs["banner_patterns.json"], r.Supplements)
	case "entities":
		return entities.Build(r.Inputs["entity_id_map.json"], r.Supplements)
	case "items":
		schema, err := os.ReadFile(r.SchemaPath)
		if err != nil {
			return nil, err
		}
		return items.Build(r.Inputs["items.json"], r.Supplements, blockconv.NewSchema(schema))
	default:
		return nil, fmt.Errorf("未知主题 %q", r.Topic)
	}
}

func run() error {
	var r request
	if err := json.NewDecoder(os.Stdin).Decode(&r); err != nil {
		return err
	}
	data, err := build(r)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(mappingfile.Archive[any]{Info: r.Info, Data: data})
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
