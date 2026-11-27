// Package entities 根据调用方选择的数据查询实体映射。
package entities

import (
	"neomega-converter-core/mapping"
	"strings"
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

// Table 保存一份版本数据的查询索引，可以在多个转换任务之间共享。
type Table struct {
	mapping.Info
	entities            map[string]bool
	javaIDs, bedrockIDs map[string]string
	skipped             map[string]bool
	BoatWoods           []string
}

// New 从本主题的记录构造只读查询，可用来装配自定义数据。
func New(d Data) *Table {
	t := &Table{
		entities:   make(map[string]bool, len(d.Names)),
		javaIDs:    d.Aliases,
		bedrockIDs: map[string]string{},
		skipped:    map[string]bool{},
		BoatWoods:  d.BoatWoods,
	}
	for _, id := range d.Names {
		t.entities[id] = true
	}
	for be, je := range d.Aliases {
		t.bedrockIDs[je] = be
	}
	for _, id := range d.Skipped {
		t.skipped[id] = true
	}
	return t
}

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mapping.Decode[Data](data, "entities")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.Info = a.Info
	return t, nil
}

// KnownEntity 报告 Bedrock 是否有这个实体标识。
func (t *Table) KnownEntity(id string) bool {
	return t.entities[mapping.Namespaced(id)]
}

// JavaEntityID 返回 Bedrock 实体名对应的 Java 名。
func (t *Table) JavaEntityID(bedrock string) (string, bool) {
	bedrock = strings.TrimPrefix(bedrock, "minecraft:")
	java, ok := t.javaIDs[bedrock]
	return java, ok
}

// BedrockEntityID 返回 Java 实体名对应的 Bedrock 名；没有特例时同名。
func (t *Table) BedrockEntityID(java string) string {
	java = strings.TrimPrefix(java, "minecraft:")
	if bedrock, ok := t.bedrockIDs[java]; ok {
		return bedrock
	}
	return java
}

// SkipEntity 报告一个实体名（两版之一）是否属于瞬时实体。
func (t *Table) SkipEntity(name string) bool {
	return t.skipped[strings.TrimPrefix(name, "minecraft:")]
}
