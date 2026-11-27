package java

import (
	"celler"
	cellerjava "celler/java"
	"celler/layer_storage"
	"neomega-blocks/ir"
	converter "neomega-converter-core"
	"neomega-converter-core/structure/internal/world"
	nbt "neomega-nbt/presets/v1"
)

// 没有群系的结构统一写 plains，Java section 需要这个字段。
var plainsBiomes = func() *[64]string {
	var biomes [64]string
	for i := range biomes {
		biomes[i] = "minecraft:plains"
	}
	return &biomes
}()

// column 是一根区块柱：按 section 存的方块、方块实体和实体。
type column struct {
	sections      map[int32]*layer_storage.Palette[ir.IRBlock]
	blockEntities []cellerjava.BlockEntity
	entities      []nbt.Compound
}

// columns 是按区块坐标索引的一批柱子。方块按源文件的扫描顺序进来，先合并到这里再写区块。
type columns map[celler.ChunkPos]*column

// at 取一根柱子，没有就建一根空的。
func (c columns) at(pos celler.ChunkPos) *column {
	col := c[pos]
	if col == nil {
		col = &column{sections: map[int32]*layer_storage.Palette[ir.IRBlock]{}}
		c[pos] = col
	}
	return col
}

// placeRow 将同一行按区块边界拆开，连续方块共用一次 section 查找。
// 后铺区域的空气只需要覆盖已经存在的 section。
func (c columns) placeRow(x, y, z, length int32, block ir.IRBlock) {
	if world.IsAir(block) {
		block = world.Air
	}
	for length > 0 {
		pos := celler.ChunkPos{X: x >> 4, Z: z >> 4}
		n := min(length, 16-(x&15))
		if palette := c.rowSection(pos, y>>4, block); palette != nil {
			for dx := int32(0); dx < n; dx++ {
				palette.Set(layer_storage.At(x+dx, y, z), block)
			}
		}
		x += n
		length -= n
	}
}

// rowSection 为空气覆盖复用已有 section。遇到非空气方块时才分配区块柱和调色板。
func (c columns) rowSection(pos celler.ChunkPos, y int32, block ir.IRBlock) *layer_storage.Palette[ir.IRBlock] {
	if block == world.Air {
		if col := c[pos]; col != nil {
			return col.sections[y]
		}
		return nil
	}
	col := c.at(pos)
	palette := col.sections[y]
	if palette == nil {
		palette = layer_storage.MakePaletteStorage(world.Air)
		col.sections[y] = palette
	}
	return palette
}

// chunk 组装一根可写出的区块；没有方块、方块实体和实体时返回 nil。
func (col *column) chunk(pos celler.ChunkPos) *converter.JavaChunk {
	chunk := &converter.JavaChunk{
		Pos:           pos,
		Sections:      map[int32]*converter.JavaSection{},
		BlockEntities: col.blockEntities,
		Entities:      col.entities,
	}
	for y, blocks := range col.sections {
		if !hasNonAir(blocks) {
			continue
		}
		chunk.Sections[y] = &converter.JavaSection{Blocks: blocks, Biomes: plainsBiomes}
	}
	if len(chunk.Sections) == 0 && len(chunk.BlockEntities) == 0 && len(chunk.Entities) == 0 {
		return nil
	}
	return chunk
}

// hasNonAir 报告一个 section 里是否还留着非空气方块。
// 调色板会留下被盖掉的旧方块，所以只能看格子里现在的值。
func hasNonAir(blocks *layer_storage.Palette[ir.IRBlock]) bool {
	found := false
	blocks.IterNonDefault(func(_ layer_storage.Position, block ir.IRBlock) bool {
		found = !world.IsAir(block)
		return !found
	})
	return found
}
