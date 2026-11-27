// Package patterns 根据调用方选择的数据查询旗帜图案映射。
package patterns

import (
	"neomega-converter-core/mapping"
)

type Entry struct {
	Code string `json:"code"`
	Java string `json:"java"`
}
type ReverseEntry struct {
	Java string `json:"java"`
	Code string `json:"code"`
}

// Data 是旗帜图案生成器与查询器之间交换的记录。
type Data struct {
	Forward []Entry        `json:"forward"`
	Reverse []ReverseEntry `json:"reverse"`
}

// Table 保存一份版本数据的查询索引，可以在多个转换任务之间共享。
type Table struct {
	mapping.Info
	patterns     map[string]string
	javaPatterns map[string]string
}

// New 从本主题的记录构造只读查询，可用来装配自定义数据。
func New(d Data) *Table {
	t := &Table{
		patterns:     make(map[string]string, len(d.Forward)),
		javaPatterns: make(map[string]string, len(d.Reverse)),
	}
	for _, v := range d.Forward {
		t.patterns[v.Code] = v.Java
	}
	for _, v := range d.Reverse {
		t.javaPatterns[v.Java] = v.Code
	}
	return t
}

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mapping.Decode[Data](data, "patterns")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.Info = a.Info
	return t, nil
}

// BannerPattern 把 Bedrock 旗帜图案代码转成 Java 图案名。
func (t *Table) BannerPattern(code string) (string, bool) {
	java, ok := t.patterns[code]
	return java, ok
}

// BannerPatternCode 把 Java 图案名转成 Bedrock 图案代码。
func (t *Table) BannerPatternCode(java string) (string, bool) {
	code, ok := t.javaPatterns[mapping.Namespaced(java)]
	return code, ok
}
