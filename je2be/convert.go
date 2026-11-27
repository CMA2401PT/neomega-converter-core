// Package java 把 Java 存档转换为 Bedrock。
//
// 和 bedrock 包命名一致：包名是输入版本，输出是另一个版本。
// 方块状态经 Java2BedrockBlockCvt.Convert 转成 NEMC/Bedrock 状态；
// 本包负责调色板、含水层、群系和 diagnostics。
package je2be

import (
	"fmt"
	"maps"
	"sort"

	"celler"
	cellerbedrock "celler/bedrock"
	cellerjava "celler/java"
	"celler/layer_storage"
	"neomega-blocks/blockconv"
	"neomega-blocks/ir"
	converter "neomega-converter-core"
	"neomega-converter-core/bedrockout"
	"neomega-converter-core/conversiondata"
	javaactors "neomega-converter-core/je2be/actors"
	"neomega-converter-core/je2be/blockentities"
	"neomega-converter-core/je2be/blockentities/banner"
	"neomega-converter-core/je2be/blockentities/beacon"
	"neomega-converter-core/je2be/blockentities/brewing_stand"
	"neomega-converter-core/je2be/blockentities/campfire"
	"neomega-converter-core/je2be/blockentities/chest"
	"neomega-converter-core/je2be/blockentities/command_block"
	"neomega-converter-core/je2be/blockentities/decorated_pot"
	"neomega-converter-core/je2be/blockentities/end_gateway"
	"neomega-converter-core/je2be/blockentities/furnace"
	"neomega-converter-core/je2be/blockentities/jukebox"
	"neomega-converter-core/je2be/blockentities/lectern"
	"neomega-converter-core/je2be/blockentities/mob_spawner"
	"neomega-converter-core/je2be/blockentities/shulker_box"
	"neomega-converter-core/je2be/blockentities/sign"
	"neomega-converter-core/mapping/biomes"
	nbt "neomega-nbt/presets/v1"
)

// Java 方块实体 id → Bedrock 规则。
type entityRule func(*conversiondata.JavaToBedrockBlockEntities, blockentities.Input) (blockentities.Result, error)

// plainRule 让只处理 NBT 的规则直接使用源数据。
func plainRule(fn blockentities.ConvertFunc) entityRule {
	return func(_ *conversiondata.JavaToBedrockBlockEntities, in blockentities.Input) (blockentities.Result, error) {
		return fn(in)
	}
}

// itemRule 只向容器或展示物品规则传入物品资源。
func itemRule(fn func(*conversiondata.JavaToBedrockItems, blockentities.Input) (blockentities.Result, error)) entityRule {
	return func(r *conversiondata.JavaToBedrockBlockEntities, in blockentities.Input) (blockentities.Result, error) {
		return fn(r.Items, in)
	}
}

var entityRules = map[string]entityRule{
	chest.ID:         itemRule(chest.Convert),
	chest.TrappedID:  itemRule(chest.Convert),
	furnace.ID:       itemRule(furnace.Convert),
	furnace.BlastID:  itemRule(furnace.Convert),
	furnace.SmokerID: itemRule(furnace.Convert),
	banner.ID: func(r *conversiondata.JavaToBedrockBlockEntities, in blockentities.Input) (blockentities.Result, error) {
		return banner.Convert(r.BannerPatterns, in)
	},
	sign.ID:          plainRule(sign.Convert),
	sign.HangingID:   plainRule(sign.Convert),
	shulker_box.ID:   itemRule(shulker_box.Convert),
	jukebox.ID:       itemRule(jukebox.Convert),
	lectern.ID:       itemRule(lectern.Convert),
	brewing_stand.ID: itemRule(brewing_stand.Convert),
	beacon.ID:        plainRule(beacon.Convert),
	mob_spawner.ID: func(r *conversiondata.JavaToBedrockBlockEntities, in blockentities.Input) (blockentities.Result, error) {
		return mob_spawner.Convert(r.Entities.Names, in)
	},
	campfire.ID:               itemRule(campfire.Convert),
	"minecraft:soul_campfire": itemRule(campfire.Convert),
	command_block.ID:          plainRule(command_block.Convert),
	end_gateway.ID:            plainRule(end_gateway.Convert),
	decorated_pot.ID:          itemRule(decorated_pot.Convert),
}

// 目标 subchunk 版本；celler 的 Encode 支持 1、8、9。
const sectionVersion byte = 9

var (
	airBlock   = cellerbedrock.Block{State: ir.IRBlock("minecraft:air []"), Version: bedrockout.BlockVersion}
	waterBlock = cellerbedrock.Block{
		State:   ir.IRBlock(`minecraft:water ["liquid_depth"=0]`),
		Version: bedrockout.BlockVersion,
	}
)

// ConvertChunk 把一根 Java 柱子转成 Bedrock 中间结果。
func ConvertChunk(resources *conversiondata.JavaToBedrockChunk, pos celler.ChunkPos, dimension int32, src *cellerjava.Chunk) (*converter.BedrockChunk, error) {
	result := &converter.BedrockChunk{
		Pos:       pos,
		Dimension: dimension,
		Sections:  make(map[int32]*converter.BedrockSection),
	}
	ys, err := src.SectionYs()
	if err != nil {
		return nil, err
	}
	sort.Slice(ys, func(i, j int) bool { return ys[i] < ys[j] })

	unknown := make(map[ir.IRBlock]uint64)
	sources := make(map[int32]*cellerjava.Section, len(ys))
	for _, y := range ys {
		section, err := src.Section(y)
		if err != nil {
			return nil, fmt.Errorf("section %d: %w", y, err)
		}
		sources[y] = section
		// 只有光照的 section 没有方块调色板，不需要写出。
		if section.Blocks == nil {
			continue
		}
		result.Sections[y] = convertSection(resources.Items.Java2BedrockBlockCvt, resources.Biomes, section, unknown)
	}
	convertBlockEntities(resources.JavaToBedrockBlockEntities, src, result, sources, dimension)

	// 未知状态按名称排序，保证重复转换得到相同诊断顺序。
	states := make([]ir.IRBlock, 0, len(unknown))
	for state := range unknown {
		states = append(states, state)
	}
	sort.Slice(states, func(i, j int) bool { return states[i] < states[j] })
	for _, state := range states {
		result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{
			Kind:  converter.UnknownBlock,
			State: state,
			Count: unknown[state],
			Err:   fmt.Errorf("unknown Java block: %s", state),
		})
	}
	return result, nil
}

// ConvertChunkWithActors 在方块转换之后追加实体列表（来自 Java 的 entities region）。
func ConvertChunkWithActors(resources *conversiondata.JavaToBedrockChunk, pos celler.ChunkPos, dimension int32, src *cellerjava.Chunk, actors []nbt.Compound) (*converter.BedrockChunk, error) {
	result, err := ConvertChunk(resources, pos, dimension, src)
	if err != nil {
		return nil, err
	}
	unknown := make(map[string]int)
	for _, source := range actors {
		if javaactors.IsItemFrame(source) {
			placeItemFrame(resources.Items, result, source, result.ReportUnknownItem)
			continue
		}
		converted, known := javaactors.ConvertAll(resources.Entities, resources.Items, source, result.ReportUnknownItem)
		if len(converted) == 0 {
			if known {
				continue
			}
			identifier, _ := source["id"].(string)
			index, exists := unknown[identifier]
			if !exists {
				index = len(result.Diagnostics)
				unknown[identifier] = index
				result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{
					Kind:     converter.UnknownEntity,
					EntityID: identifier,
					Err:      fmt.Errorf("unknown Java entity: %q", identifier),
				})
			}
			result.Diagnostics[index].Count++
			continue
		}
		for _, actor := range converted {
			value := maps.Clone(actor.NBT)
			value["internalComponents"] = nbt.Compound{
				"EntityStorageKeyComponent": nbt.Compound{"StorageKey": string(actor.ID[:])},
			}
			result.Actors = append(result.Actors, converter.BedrockActor{ID: actor.ID, NBT: value})
		}
	}
	return result, nil
}

// convertBlockEntities 把 Java 的 block_entities 列表转成 Bedrock 方块实体。
func convertBlockEntities(resources *conversiondata.JavaToBedrockBlockEntities, src *cellerjava.Chunk, result *converter.BedrockChunk, sources map[int32]*cellerjava.Section, dimension int32) {
	documents, issues, err := src.BlockEntities()
	if err != nil {
		result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{Kind: converter.NBTError, Err: err})
		return
	}
	for _, issue := range issues {
		result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{Kind: converter.RuleError, Err: issue.Err})
	}
	unsupported := make(map[string]int)
	for _, document := range documents {
		pos := document.Pos
		id, _ := document.NBT["id"].(string)
		rule, ok := entityRules[id]
		if !ok {
			index, exists := unsupported[id]
			if !exists {
				index = len(result.Diagnostics)
				unsupported[id] = index
				result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{
					Kind:          converter.UnsupportedBlockEntity,
					BlockEntityID: id,
					Err:           fmt.Errorf("no Java block entity rule for %q", id),
				})
			}
			result.Diagnostics[index].Count++
			continue
		}
		section := sources[pos.Y>>4]
		if section == nil || section.Blocks == nil {
			result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{
				Kind: converter.RuleError, Pos: &pos,
				Err: fmt.Errorf("block entity is not in a converted section"),
			})
			continue
		}
		local := layer_storage.At(pos.X, pos.Y, pos.Z)
		javaState := section.Blocks.Get(local)
		base, ok, _ := convertBlock(resources.Items.Java2BedrockBlockCvt, javaState)
		if !ok {
			// 未知方块已经计入 unknown_block，不再重复报实体规则错误。
			continue
		}
		output, err := rule(resources, blockentities.Input{
			SourceState: javaState,
			Base:        base.State,
			Source:      document.NBT,
			WorldPos:    pos,
			Dimension:   dimension,
			ReportItem:  result.ReportUnknownItem,
		})
		if err != nil {
			result.Diagnostics = append(result.Diagnostics, converter.Diagnostic{
				Kind: converter.RuleError, Pos: &pos, State: base.State, Err: err,
			})
			continue
		}
		state := output.State
		if state == "" {
			state = base.State
		}
		if state != base.State {
			if target := result.Sections[pos.Y>>4]; target != nil && len(target.Layers) > 0 {
				target.Layers[0].Set(local, cellerbedrock.Block{State: state.Tidy(), Version: bedrockout.BlockVersion})
			}
		}
		if output.BlockEntity != nil {
			value := maps.Clone(output.BlockEntity)
			value["x"], value["y"], value["z"] = pos.X, pos.Y, pos.Z
			result.BlockEntities = append(result.BlockEntities, value)
		}
	}
}

func convertSection(blocks *blockconv.BlockConverter, biomes *biomes.Table, section *cellerjava.Section, unknown map[ir.IRBlock]uint64) *converter.BedrockSection {
	palette := section.Blocks.GetUsedPalette()
	// 先数每个源调色板条目占了多少格，未知方块按格数上报。
	counts := make([]uint64, len(palette))
	for index := range 4096 {
		counts[section.Blocks.GetIndex(layer_storage.At(index>>8, index&15, index>>4&15))]++
	}

	converted := make([]cellerbedrock.Block, len(palette))
	waterlogged := make([]bool, len(palette))
	hasWater := false
	for index, state := range palette {
		block, ok, wet := convertBlock(blocks, state)
		converted[index] = block
		waterlogged[index] = wet
		hasWater = hasWater || wet
		if !ok && counts[index] > 0 {
			unknown[state] += counts[index]
		}
	}
	base := &layer_storage.Palette[cellerbedrock.Block]{
		Data:           append([]uint32(nil), section.Blocks.Data...),
		Palette:        converted,
		Level:          section.Blocks.Level,
		IdxsPerUint32:  section.Blocks.IdxsPerUint32,
		Mask:           section.Blocks.Mask,
		LastPaletteIdx: section.Blocks.LastPaletteIdx,
	}
	layers := []*layer_storage.Palette[cellerbedrock.Block]{base}
	if hasWater {
		// Bedrock 用第二层水表示 Java 的 waterlogged；不是每个 section 都有。
		water := layer_storage.MakePaletteStorage(airBlock)
		for index := range 4096 {
			pos := layer_storage.At(index>>8, index&15, index>>4&15)
			if waterlogged[section.Blocks.GetIndex(pos)] {
				water.Set(pos, waterBlock)
			}
		}
		layers = append(layers, water)
	}
	return &converter.BedrockSection{Layers: layers, Biomes: convertBiomes(biomes, section.Biomes)}
}

// convertBlock 去掉 Java 的 waterlogged 扩展属性，再转成 Bedrock 状态。
// 未知状态返回空气；第二个返回值表示是否转换成功，第三个表示含水。
func convertBlock(blocks *blockconv.BlockConverter, state ir.IRBlock) (block cellerbedrock.Block, ok bool, waterlogged bool) {
	stripped, wet := stripWaterlogged(state)
	converted, ok := blocks.Convert(stripped)
	if !ok {
		return airBlock, false, wet
	}
	return cellerbedrock.Block{State: converted.Tidy(), Version: bedrockout.BlockVersion}, true, wet
}

func stripWaterlogged(state ir.IRBlock) (ir.IRBlock, bool) {
	value, exists := state.States().Get("waterlogged")
	if !exists {
		return state, false
	}
	wet := false
	switch value := value.(type) {
	case string:
		wet = value == "true"
	case bool:
		wet = value
	case int8:
		wet = value != 0
	}
	stripped := ir.IRBlock(state.NameWithNameSpace() + " " + string(state.States().Delete("waterlogged"))).Tidy()
	return stripped, wet
}

// convertBiomes 把 Java 的 4×4×4 群系样本复制成 Bedrock 的 16³ 数组。
// 没有群系字段的 section 全部写 plains。
func convertBiomes(table *biomes.Table, biomes *[64]string) *layer_storage.Palette[int32] {
	palette := layer_storage.MakePaletteStorage(bedrockBiome(table, "minecraft:plains"))
	if biomes == nil {
		return palette
	}
	for y4 := 0; y4 < 4; y4++ {
		for z4 := 0; z4 < 4; z4++ {
			for x4 := 0; x4 < 4; x4++ {
				id := bedrockBiome(table, biomes[y4<<4|z4<<2|x4])
				for dy := 0; dy < 4; dy++ {
					for dz := 0; dz < 4; dz++ {
						for dx := 0; dx < 4; dx++ {
							palette.Set(layer_storage.At(x4*4+dx, y4*4+dy, z4*4+dz), id)
						}
					}
				}
			}
		}
	}
	return palette
}

func bedrockBiome(table *biomes.Table, java string) int32 {
	if id, ok := table.BedrockID(java); ok {
		return id
	}
	if id, ok := table.BedrockID("minecraft:plains"); ok {
		return id
	}
	return 1
}
