// Package biomes 根据调用方选择的数据查询群系映射。
package biomes

import (
	"neomega-converter-core/internal/mappingfile"
	"neomega-converter-core/internal/mcid"
	"neomega-converter-core/mapping/metadata"
)

type BedrockToJavaEntry struct {
	ID      int32  `json:"id"`
	Bedrock string `json:"bedrock"`
	Java    string `json:"java"`
}
type JavaToBedrockEntry struct {
	Java string `json:"java"`
	ID   int32  `json:"id"`
}

// Data 是群系生成器与查询器之间交换的记录。
type Data struct {
	BedrockToJava []BedrockToJavaEntry `json:"forward"`
	JavaToBedrock []JavaToBedrockEntry `json:"reverse"`
}

// Table 保存一份版本数据的查询索引，可以在多个转换任务之间共享。
type Table struct {
	info          metadata.Info
	javaByBedrock map[int32]string
	bedrockByJava map[string]int32
}

// New 从本主题的记录构造只读查询，可用来装配自定义数据。
func New(d Data) *Table {
	t := &Table{
		javaByBedrock: make(map[int32]string, len(d.BedrockToJava)),
		bedrockByJava: make(map[string]int32, len(d.JavaToBedrock)),
	}
	for _, v := range d.BedrockToJava {
		t.javaByBedrock[v.ID] = v.Java
	}
	for _, v := range d.JavaToBedrock {
		t.bedrockByJava[v.Java] = v.ID
	}
	return t
}

// Metadata 返回加载文件的版本与来源。直接用 New 构造的表没有文件信息。
func (t *Table) Metadata() metadata.Info { return t.info.Clone() }

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mappingfile.Decode[Data](data, "biomes")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.info = a.Info
	return t, nil
}

// JavaName 把 Bedrock 生物群系数字 id 转成 Java 群系名。
func (t *Table) JavaName(id int32) (string, bool) {
	java, ok := t.javaByBedrock[id]
	return java, ok
}

// BedrockID 把 Java 群系名转成 Bedrock 数字 id。
func (t *Table) BedrockID(java string) (int32, bool) {
	id, ok := t.bedrockByJava[mcid.Namespaced(java)]
	return id, ok
}
