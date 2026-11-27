// Package items 根据调用方选择的数据查询物品映射。
package items

import (
	"maps"
	"slices"

	"neomega-converter-core/internal/mappingfile"
	"neomega-converter-core/mapping/metadata"
)

type BedrockToJavaEntry struct {
	Bedrock string `json:"bedrock"`
	Data    int32  `json:"data"`
	Java    string `json:"java"`
}
type JavaToBedrockEntry struct {
	Java    string `json:"java"`
	Bedrock string `json:"bedrock"`
	Data    int32  `json:"data"`
}

// Supplements 保存上游主表缺少的版本对应关系。
type Supplements struct {
	Enchantments []string          `json:"enchantments"`
	Potions      []string          `json:"potions"`
	Aliases      map[string]string `json:"aliases"`
}

// Data 是物品生成器与查询器之间交换的记录。
type Data struct {
	BedrockToJava []BedrockToJavaEntry `json:"forward"`
	JavaToBedrock []JavaToBedrockEntry `json:"reverse"`
	Supplements
}

// Table 将同一份物品资源中的三种查询交给各自的转换步骤。
type Table struct {
	info         metadata.Info
	IDs          IDs
	Enchantments NumberedNames[int16]
	Potions      NumberedNames[int32]
}

// New 使用调用方提供的记录构造独立索引。
func New(d Data) *Table {
	ids := IDs{
		aliases:       maps.Clone(d.Aliases),
		javaByBedrock: make(map[itemKey]string, len(d.BedrockToJava)),
		bedrockByJava: make(map[string]JavaToBedrockEntry, len(d.JavaToBedrock)),
	}
	for _, v := range d.BedrockToJava {
		ids.javaByBedrock[itemKey{v.Bedrock, v.Data}] = v.Java
	}
	for _, v := range d.JavaToBedrock {
		ids.bedrockByJava[v.Java] = v
	}
	return &Table{
		IDs:          ids,
		Enchantments: NumberedNames[int16]{names: slices.Clone(d.Enchantments)},
		Potions:      NumberedNames[int32]{names: slices.Clone(d.Potions)},
	}
}

// Metadata 返回加载文件的版本与来源。直接用 New 构造的表没有文件信息。
func (t *Table) Metadata() metadata.Info { return t.info.Clone() }

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mappingfile.Decode[Data](data, "items")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.info = a.Info
	return t, nil
}
