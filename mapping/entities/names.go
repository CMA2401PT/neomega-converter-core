package entities

import (
	"strings"

	"neomega-converter-core/internal/mcid"
)

// Names 保存 Bedrock 已知实体以及两侧名称不同的特例。
type Names struct {
	bedrockNames                map[string]bool
	javaAliases, bedrockAliases map[string]string
}

// HasBedrockID 报告版本数据是否收录了这个 Bedrock 实体。
func (n Names) HasBedrockID(id string) bool { return n.bedrockNames[mcid.Namespaced(id)] }

// JavaAlias 查询有异名记录的实体，返回 Java 短名。
func (n Names) JavaAlias(bedrock string) (string, bool) {
	name, ok := n.javaAliases[strings.TrimPrefix(bedrock, "minecraft:")]
	return name, ok
}

// BedrockAlias 查询有异名记录的实体，返回 Bedrock 短名。
func (n Names) BedrockAlias(java string) (string, bool) {
	name, ok := n.bedrockAliases[strings.TrimPrefix(java, "minecraft:")]
	return name, ok
}
