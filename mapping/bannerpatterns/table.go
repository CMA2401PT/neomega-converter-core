// Package bannerpatterns 根据调用方选择的数据查询旗帜图案映射。
package bannerpatterns

import (
	"neomega-converter-core/internal/mappingfile"
	"neomega-converter-core/internal/mcid"
	"neomega-converter-core/mapping/metadata"
)

type BedrockToJavaEntry struct {
	Code string `json:"code"`
	Java string `json:"java"`
}
type JavaToBedrockEntry struct {
	Java string `json:"java"`
	Code string `json:"code"`
}

// Data 是旗帜图案生成器与查询器之间交换的记录。
type Data struct {
	BedrockToJava []BedrockToJavaEntry `json:"forward"`
	JavaToBedrock []JavaToBedrockEntry `json:"reverse"`
}

// Table 保存一份版本数据的查询索引，可以在多个转换任务之间共享。
type Table struct {
	info       metadata.Info
	javaByCode map[string]string
	codeByJava map[string]string
}

// New 从本主题的记录构造只读查询，可用来装配自定义数据。
func New(d Data) *Table {
	t := &Table{
		javaByCode: make(map[string]string, len(d.BedrockToJava)),
		codeByJava: make(map[string]string, len(d.JavaToBedrock)),
	}
	for _, v := range d.BedrockToJava {
		t.javaByCode[v.Code] = v.Java
	}
	for _, v := range d.JavaToBedrock {
		t.codeByJava[v.Java] = v.Code
	}
	return t
}

// Metadata 返回加载文件的版本与来源。直接用 New 构造的表没有文件信息。
func (t *Table) Metadata() metadata.Info { return t.info.Clone() }

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mappingfile.Decode[Data](data, "patterns")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.info = a.Info
	return t, nil
}

// JavaName 把 Bedrock 旗帜图案代码转成 Java 图案名。
func (t *Table) JavaName(code string) (string, bool) {
	java, ok := t.javaByCode[code]
	return java, ok
}

// BedrockCode 把 Java 图案名转成 Bedrock 图案代码。
func (t *Table) BedrockCode(java string) (string, bool) {
	code, ok := t.codeByJava[mcid.Namespaced(java)]
	return code, ok
}
