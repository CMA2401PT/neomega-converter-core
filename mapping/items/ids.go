package items

import "neomega-converter-core/internal/mcid"

type itemKey struct {
	name string
	data int32
}

// IDs 按名称和变体查物品。两个方向各有自己的首选条目。
type IDs struct {
	aliases       map[string]string
	javaByBedrock map[itemKey]string
	bedrockByJava map[string]JavaToBedrockEntry
}

// ToJava 把 Bedrock 物品名与 data value 转成 Java 物品 id。
// 精确的 data value 没有条目时回退到 data 0，与 mcconv 的查表顺序一致。
func (ids *IDs) ToJava(bedrock string, data int32) (string, bool) {
	name := mcid.Namespaced(bedrock)
	if name == "" {
		return "", false
	}
	if renamed, ok := ids.aliases[name]; ok {
		name = renamed
	}
	if java, ok := ids.javaByBedrock[itemKey{name: name, data: data}]; ok {
		return java, true
	}
	java, ok := ids.javaByBedrock[itemKey{name: name}]
	return java, ok
}

// ToBedrock 把 Java 物品 id 转成 Bedrock 名称和 data value。
func (ids *IDs) ToBedrock(java string) (bedrock string, data int32, ok bool) {
	entry, ok := ids.bedrockByJava[mcid.Namespaced(java)]
	if !ok {
		return "", 0, false
	}
	return entry.Bedrock, entry.Data, true
}
