// Package items 根据调用方选择的数据查询物品映射。
package items

import (
	"neomega-converter-core/mapping"
	"strings"
)

type Entry struct {
	Bedrock string `json:"bedrock"`
	Data    int32  `json:"data"`
	Java    string `json:"java"`
}
type ReverseEntry struct {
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
	Forward []Entry        `json:"forward"`
	Reverse []ReverseEntry `json:"reverse"`
	Supplements
}
type itemKey struct {
	name string
	data int32
}

// Table 保存一份版本数据的查询索引，可以在多个转换任务之间共享。
type Table struct {
	mapping.Info
	rules     Supplements
	items     map[itemKey]string
	javaItems map[string]ReverseEntry
}

// New 从本主题的记录构造只读查询，可用来装配自定义数据。
func New(d Data) *Table {
	t := &Table{
		rules:     d.Supplements,
		items:     make(map[itemKey]string, len(d.Forward)),
		javaItems: make(map[string]ReverseEntry, len(d.Reverse)),
	}
	for _, v := range d.Forward {
		t.items[itemKey{v.Bedrock, v.Data}] = v.Java
	}
	for _, v := range d.Reverse {
		t.javaItems[v.Java] = v
	}
	return t
}

// Open 加载应用选择的主题文件。
func Open(data []byte) (*Table, error) {
	a, err := mapping.Decode[Data](data, "items")
	if err != nil {
		return nil, err
	}
	t := New(a.Data)
	t.Info = a.Info
	return t, nil
}

// Item 把 Bedrock 物品名与 data value 转成 Java 物品 id。
// 精确的 data value 没有条目时回退到 data 0，与 mcconv 的查表顺序一致。
func (t *Table) Item(bedrock string, data int32) (string, bool) {
	name := mapping.Namespaced(bedrock)
	if name == "" {
		return "", false
	}
	if renamed, ok := t.rules.Aliases[name]; ok {
		name = renamed
	}
	if java, ok := t.items[itemKey{name: name, data: data}]; ok {
		return java, true
	}
	java, ok := t.items[itemKey{name: name}]
	return java, ok
}

// BedrockItem 把 Java 物品 id 转成 Bedrock 名称和 data value。
func (t *Table) BedrockItem(java string) (bedrock string, data int32, ok bool) {
	entry, ok := t.javaItems[mapping.Namespaced(java)]
	if !ok {
		return "", 0, false
	}
	return entry.Bedrock, entry.Data, true
}

// EnchantmentID 把 Java 附魔名转回 Bedrock 编号。
func (t *Table) EnchantmentID(name string) (int16, bool) {
	name = strings.TrimPrefix(name, "minecraft:")
	for index, enchantment := range t.rules.Enchantments {
		if enchantment == name {
			return int16(index), true
		}
	}
	return 0, false
}

// PotionIndex 把 Java 药水名转回 Bedrock 的 Damage 编号。
func (t *Table) PotionIndex(name string) (int32, bool) {
	name = strings.TrimPrefix(name, "minecraft:")
	for index, potion := range t.rules.Potions {
		if potion == name {
			return int32(index), true
		}
	}
	return 0, false
}

// PotionName 按 Bedrock 的药水编号读取 Java 名称。
func (t *Table) PotionName(index int32) (string, bool) {
	if index < 0 || int(index) >= len(t.rules.Potions) {
		return "", false
	}
	return t.rules.Potions[index], true
}

// EnchantmentName 按 Bedrock 的附魔编号读取 Java 名称。
func (t *Table) EnchantmentName(id int16) (string, bool) {
	if id < 0 || int(id) >= len(t.rules.Enchantments) {
		return "", false
	}
	return t.rules.Enchantments[id], true
}
