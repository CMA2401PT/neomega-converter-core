// Package conversiondata 按转换用途组合调用方选择的方块和非方块映射。
package conversiondata

import (
	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-converter-core/mapping/bannerpatterns"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/mapping/entities"
	"neomega-converter-core/mapping/items"
)

// BedrockToJavaBlocks 先升级旧 Bedrock 状态，再从对齐的状态转到 Java。
type BedrockToJavaBlocks struct {
	Updater              *blockconv.BlockUpdater[uint32, ir.IRBlock]
	Bedrock2JavaBlockCvt *blockconv.BlockConverter
}

// BedrockToJavaItems 还需要还原旧物品变体，才能把块物品交给方块转换。
type BedrockToJavaItems struct {
	Blocks        *BedrockToJavaBlocks
	LegacyPalette *blockconv.LegacyPalette
	Items         *items.Table
}

// JavaToBedrockItems 用 Java 属性域识别块物品，再还原其 Bedrock 状态。
type JavaToBedrockItems struct {
	Java2BedrockBlockCvt *blockconv.BlockConverter
	Schema               blockconv.Schema
	Items                *items.Table
}

// BedrockToJavaBlockEntities 为规则分派提供各规则会用到的资源。
type BedrockToJavaBlockEntities struct {
	Items          *BedrockToJavaItems
	BannerPatterns *bannerpatterns.Table
	Schema         blockconv.Schema
}

// JavaToBedrockBlockEntities 的实体名称表用于刷怪笼。
type JavaToBedrockBlockEntities struct {
	Items          *JavaToBedrockItems
	BannerPatterns *bannerpatterns.Table
	Entities       *entities.Table
}

// BedrockToJavaChunk 供完整区块翻译使用，包含群系和普通实体。
type BedrockToJavaChunk struct {
	*BedrockToJavaBlockEntities
	Biomes   *biomes.Table
	Entities *entities.Table
}

// JavaToBedrockChunk 供反向区块翻译使用。
type JavaToBedrockChunk struct {
	*JavaToBedrockBlockEntities
	Biomes *biomes.Table
}

// Structure 包含旧原理图的数字调色板和 Bedrock 写出时使用的群系编号。
type Structure struct {
	SchematicJava blockconv.SchematicJava
	Biomes        *biomes.Table
}
