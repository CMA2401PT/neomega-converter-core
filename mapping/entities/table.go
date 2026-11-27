// Package entities 根据调用方选择的数据查询实体映射。
package entities

import (
	"maps"
	"slices"
	"strings"

	"neomega-converter-core/internal/mappingfile"
	"neomega-converter-core/mapping/metadata"
)

// Supplements 保存上游主表缺少的版本对应关系。
type Supplements struct {
	Aliases   map[string]string `json:"aliases"`
	Skipped   []string          `json:"skipped"`
	BoatWoods []string          `json:"boat_woods"`
}

// Data 是实体生成器与查询器之间交换的记录。
type Data struct {
	Names []string `json:"names"`
	Supplements
}

// Table 提供实体名、普通实体的跳过规则和船的材质变体。
type Table struct {
	info      metadata.Info
	Names     Names
	skipped   map[string]bool
	BoatWoods BoatWoods
}

// New 使用调用方选定的实体数据构造独立索引。
func New(d Data) *Table {
	names := Names{
		bedrockNames:   make(map[string]bool, len(d.Names)),
		javaAliases:    maps.Clone(d.Aliases),
		bedrockAliases: make(map[string]string, len(d.Aliases)),
	}
	for _, id := range d.Names {
		names.bedrockNames[id] = true
	}
	for be, je := range d.Aliases {
		names.bedrockAliases[je] = be
	}
	skipped := make(map[string]bool, len(d.Skipped))
	for _, id := range d.Skipped {
		skipped[id] = true
	}
	return &Table{
		Names:     names,
		skipped:   skipped,
		BoatWoods: BoatWoods{woods: slices.Clone(d.BoatWoods)},
	}
}

// Metadata 返回加载文件的版本与来源。直接用 New 构造的表没有文件信息。
func (t *Table) Metadata() metadata.Info { return t.info.Clone() }

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mappingfile.Decode[Data](data, "entities")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.info = a.Info
	return t, nil
}

// ShouldSkipActor 报告普通实体转换是否应主动略过该名称，两侧共用这份规则。
func (t *Table) ShouldSkipActor(name string) bool {
	return t.skipped[strings.TrimPrefix(name, "minecraft:")]
}
