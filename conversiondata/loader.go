// Package conversiondata 按需加载并缓存转换所需的只读映射表与方块转换器。
// 调用方通过 NewLoader(files) 创建加载器，再按场景获取对应的资源组。
package conversiondata

import (
	"fmt"
	"io/fs"
	"sync"

	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	"neomega-converter-core/mapping/bannerpatterns"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/mapping/entities"
	"neomega-converter-core/mapping/items"
)

// Loader 按需装配同一目录下的资源，供上层应用选择转换方向。每个解码结果可由多个资源组共用。
type Loader struct {
	files                           fs.FS
	javaDefaultsCache               cached[*blockconv.CanonBlock[ir.IRBlock]]
	bedrockDefaultsCache            cached[*blockconv.CanonBlock[ir.IRBlock]]
	bedrockTargetCache              cached[map[uint32]ir.IRBlock]
	javaTargetCache                 cached[map[uint32]ir.IRBlock]
	schemaCache                     cached[blockconv.Schema]
	schematicCache                  cached[blockconv.SchematicJava]
	itemsCache                      cached[*items.Table]
	biomesCache                     cached[*biomes.Table]
	bannerPatternsCache             cached[*bannerpatterns.Table]
	entitiesCache                   cached[*entities.Table]
	java2BedrockBlockCvtCache       cached[*blockconv.BlockConverter]
	bedrock2JavaBlockCvtCache       cached[*blockconv.BlockConverter]
	bedrockToJavaBlocksCache        cached[*BedrockToJavaBlocks]
	bedrockToJavaItemsCache         cached[*BedrockToJavaItems]
	javaToBedrockItemsCache         cached[*JavaToBedrockItems]
	bedrockToJavaChunkCache         cached[*BedrockToJavaChunk]
	javaToBedrockChunkCache         cached[*JavaToBedrockChunk]
	structureCache                  cached[*Structure]
	waterloggedCache                cached[*blockconv.WaterloggedStates]
	bedrockToJavaBlockEntitiesCache cached[*BedrockToJavaBlockEntities]
	javaToBedrockBlockEntitiesCache cached[*JavaToBedrockBlockEntities]
}

// NewLoader 绑定应用选择的目录。请求具体资源组时才打开对应文件。
func NewLoader(files fs.FS) *Loader { return &Loader{files: files} }

// cached 让并发转换任务共享一次装配及其错误。
type cached[T any] struct {
	once  sync.Once
	value T
	err   error
}

func (c *cached[T]) get(load func() (T, error)) (T, error) {
	c.once.Do(func() { c.value, c.err = load() })
	return c.value, c.err
}
func readTable[T any](files fs.FS, name string, cache *cached[T], decode func([]byte) (T, error)) (T, error) {
	return cache.get(func() (T, error) {
		raw, err := fs.ReadFile(files, name)
		if err != nil {
			var zero T
			return zero, err
		}
		value, err := decode(raw)
		if err != nil {
			return value, fmt.Errorf("%s: %w", name, err)
		}
		return value, nil
	})
}

// JavaDefaults 打开所选 Java 方块的默认属性。
func (l *Loader) JavaDefaults() (*blockconv.CanonBlock[ir.IRBlock], error) {
	return readTable(l.files, "java_default_properties.json", &l.javaDefaultsCache, blockconv.NewCanonBlock[ir.IRBlock])
}

func (l *Loader) bedrockDefaults() (*blockconv.CanonBlock[ir.IRBlock], error) {
	return readTable(l.files, "bedrock_default_properties.json", &l.bedrockDefaultsCache, blockconv.NewCanonBlock[ir.IRBlock])
}

func (l *Loader) bedrockTarget() (map[uint32]ir.IRBlock, error) {
	return readTable(l.files, "bedrock_hash_to_block.bin", &l.bedrockTargetCache, blockconv.NewHashToBlock[uint32, ir.IRBlock])
}

func (l *Loader) javaTarget() (map[uint32]ir.IRBlock, error) {
	return readTable(l.files, "java_hash_to_block.bin", &l.javaTargetCache, blockconv.NewHashToBlock[uint32, ir.IRBlock])
}

// Schema 读取 Java 方块属性域，供旧调色板解码和块物品识别使用。
func (l *Loader) Schema() (blockconv.Schema, error) {
	return readTable(l.files, "java_block_schema.list", &l.schemaCache, func(b []byte) (blockconv.Schema, error) { return blockconv.NewSchema(b), nil })
}

func (l *Loader) schematic() (blockconv.SchematicJava, error) {
	return readTable(l.files, "schematic_id_meta_to_java_block.json.gz", &l.schematicCache, blockconv.NewSchematicJava)
}

// Items 只打开物品映射和物品组件编号。
func (l *Loader) Items() (*items.Table, error) {
	return readTable(l.files, "items.json.gz", &l.itemsCache, items.Open)
}

// Biomes 只打开生物群系的名称和编号。
func (l *Loader) Biomes() (*biomes.Table, error) {
	return readTable(l.files, "biomes.json.gz", &l.biomesCache, biomes.Open)
}

// BannerPatterns 只打开旗帜图案表。
func (l *Loader) BannerPatterns() (*bannerpatterns.Table, error) {
	return readTable(l.files, "patterns.json.gz", &l.bannerPatternsCache, bannerpatterns.Open)
}

// Entities 只打开实体的名称、异名和变体表。
func (l *Loader) Entities() (*entities.Table, error) {
	return readTable(l.files, "entities.json.gz", &l.entitiesCache, entities.Open)
}
