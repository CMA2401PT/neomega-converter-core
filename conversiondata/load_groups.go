package conversiondata

import (
	"io/fs"

	"neomega-blocks/blockconv"
)

// BedrockToJavaItems 为 Bedrock 物品补上旧变体和块物品所需的查询。
func (l *Loader) BedrockToJavaItems() (*BedrockToJavaItems, error) {
	return l.bedrockToJavaItemsCache.get(func() (*BedrockToJavaItems, error) {
		blocks, err := l.BedrockToJavaBlocks()
		if err != nil {
			return nil, err
		}
		names, err := fs.ReadFile(l.files, "bedrock_legacy_name_aux_to_hash.bin")
		if err != nil {
			return nil, err
		}
		palette, err := fs.ReadFile(l.files, "bedrock_legacy_palette_by_hash.bin")
		if err != nil {
			return nil, err
		}
		legacy, err := blockconv.NewLegacyPalette(names, palette)
		if err != nil {
			return nil, err
		}
		items, err := l.Items()
		if err != nil {
			return nil, err
		}
		return &BedrockToJavaItems{
			Blocks:        blocks,
			LegacyPalette: legacy,
			Items:         items,
		}, nil
	})
}

// JavaToBedrockItems 组合 Java 物品查询、方块属性域和单向方块转换。
func (l *Loader) JavaToBedrockItems() (*JavaToBedrockItems, error) {
	return l.javaToBedrockItemsCache.get(func() (*JavaToBedrockItems, error) {
		blocks, err := l.Java2BedrockBlockCvt()
		if err != nil {
			return nil, err
		}
		schema, err := l.Schema()
		if err != nil {
			return nil, err
		}
		items, err := l.Items()
		if err != nil {
			return nil, err
		}
		return &JavaToBedrockItems{
			Java2BedrockBlockCvt: blocks,
			Schema:               schema,
			Items:                items,
		}, nil
	})
}

// BedrockToJavaBlockEntities 装配 Bedrock 方块实体规则所用的物品、图案和方块能力。
func (l *Loader) BedrockToJavaBlockEntities() (*BedrockToJavaBlockEntities, error) {
	return l.bedrockToJavaBlockEntitiesCache.get(func() (*BedrockToJavaBlockEntities, error) {
		items, err := l.BedrockToJavaItems()
		if err != nil {
			return nil, err
		}
		patterns, err := l.BannerPatterns()
		if err != nil {
			return nil, err
		}
		schema, err := l.Schema()
		if err != nil {
			return nil, err
		}
		return &BedrockToJavaBlockEntities{
			Items:          items,
			BannerPatterns: patterns,
			Schema:         schema,
		}, nil
	})
}

// JavaToBedrockBlockEntities 装配 Java 方块实体规则所用的物品、图案和实体表。
func (l *Loader) JavaToBedrockBlockEntities() (*JavaToBedrockBlockEntities, error) {
	return l.javaToBedrockBlockEntitiesCache.get(func() (*JavaToBedrockBlockEntities, error) {
		items, err := l.JavaToBedrockItems()
		if err != nil {
			return nil, err
		}
		patterns, err := l.BannerPatterns()
		if err != nil {
			return nil, err
		}
		entities, err := l.Entities()
		if err != nil {
			return nil, err
		}
		return &JavaToBedrockBlockEntities{
			Items:          items,
			BannerPatterns: patterns,
			Entities:       entities,
		}, nil
	})
}

// BedrockToJavaChunk 为整根 Bedrock 区块准备方块实体规则、群系和普通实体。
func (l *Loader) BedrockToJavaChunk() (*BedrockToJavaChunk, error) {
	return l.bedrockToJavaChunkCache.get(func() (*BedrockToJavaChunk, error) {
		rules, err := l.BedrockToJavaBlockEntities()
		if err != nil {
			return nil, err
		}
		biomes, err := l.Biomes()
		if err != nil {
			return nil, err
		}
		entities, err := l.Entities()
		if err != nil {
			return nil, err
		}
		return &BedrockToJavaChunk{
			BedrockToJavaBlockEntities: rules,
			Biomes:                     biomes,
			Entities:                   entities,
		}, nil
	})
}

// JavaToBedrockChunk 为整根 Java 区块准备方块实体规则和群系表。
func (l *Loader) JavaToBedrockChunk() (*JavaToBedrockChunk, error) {
	return l.javaToBedrockChunkCache.get(func() (*JavaToBedrockChunk, error) {
		rules, err := l.JavaToBedrockBlockEntities()
		if err != nil {
			return nil, err
		}
		biomes, err := l.Biomes()
		if err != nil {
			return nil, err
		}
		return &JavaToBedrockChunk{
			JavaToBedrockBlockEntities: rules,
			Biomes:                     biomes,
		}, nil
	})
}

// Structure 为结构导入准备旧原理图调色板和 Bedrock 写出所用的群系表。
func (l *Loader) Structure() (*Structure, error) {
	return l.structureCache.get(func() (*Structure, error) {
		schematic, err := l.schematic()
		if err != nil {
			return nil, err
		}
		biomes, err := l.Biomes()
		if err != nil {
			return nil, err
		}
		return &Structure{
			SchematicJava: schematic,
			Biomes:        biomes,
		}, nil
	})
}
