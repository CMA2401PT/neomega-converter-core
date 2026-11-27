package biomes_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"testing"

	"neomega-converter-core/internal/mappingfile"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/mapping/items"
	"neomega-converter-core/mapping/metadata"
)

// 同一编号可由不同应用解释为不同群系，两张表都只依赖自己的归档。
func TestOpenIndependentVersions(t *testing.T) {
	var tables []*biomes.Table
	for _, name := range []string{"example:first", "example:second"} {
		archive := mappingfile.Archive[biomes.Data]{
			Info: metadata.Info{Topic: "biomes", BedrockVersion: name},
			Data: biomes.Data{BedrockToJava: []biomes.BedrockToJavaEntry{{ID: 7, Java: name}}},
		}
		var buf bytes.Buffer
		writer := gzip.NewWriter(&buf)
		if err := json.NewEncoder(writer).Encode(archive); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		table, err := biomes.Open(buf.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := items.Open(buf.Bytes()); err == nil {
			t.Fatal("群系归档被当作物品归档加载")
		}
		tables = append(tables, table)
	}
	for _, table := range tables {
		if name, ok := table.JavaName(7); !ok || name != table.Metadata().BedrockVersion {
			t.Fatalf("版本 %s 的群系 7 = %s, %v", table.Metadata().BedrockVersion, name, ok)
		}
	}
}
