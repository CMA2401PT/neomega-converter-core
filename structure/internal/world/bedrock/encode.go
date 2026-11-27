package bedrockworld

import (
	"context"
	"encoding/binary"

	"celler"
	"celler/bedrock"
	"celler/layer_storage"
	converter "neomega-converter-core"
	"neomega-converter-core/bedrockout"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world"
)

// encodeBucket 逐段展开一个片区的 Z 轴游程，保留两层各自的方块状态和版本。
func encodeBucket(ctx context.Context, table *biomes.Table, sink *world.Store, b *world.Bucket, blocks []bedrock.Block) ([]*bedrock.EncodedChunk, error) {
	chunks := map[celler.ChunkPos]*converter.BedrockChunk{}
	chunkAt := func(p celler.ChunkPos) *converter.BedrockChunk {
		chunk := chunks[p]
		if chunk == nil {
			chunk = &converter.BedrockChunk{Pos: p, Sections: map[int32]*converter.BedrockSection{}}
			chunks[p] = chunk
		}
		return chunk
	}
	err := sink.ReadRuns(ctx, b, func(x, y, z, length int32, state uint32) error {
		layer, index := int(state)/len(blocks), int(state)%len(blocks)
		for length > 0 {
			n := min(length, 16-(z&15))
			chunk := chunkAt(celler.ChunkPos{X: x >> 4, Z: z >> 4})
			section := chunk.Sections[y>>4]
			if section == nil {
				empty := bedrock.Block{State: world.Air, Version: blocks[index].Version}
				section = &converter.BedrockSection{Layers: []*layer_storage.Palette[bedrock.Block]{
					layer_storage.MakePaletteStorage(empty),
					layer_storage.MakePaletteStorage(empty),
				}}
				chunk.Sections[y>>4] = section
			}
			for dz := int32(0); dz < n; dz++ {
				section.Layers[layer].Set(layer_storage.At(x, y, z+dz), blocks[index])
			}
			z += n
			length -= n
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, tile := range b.Tiles {
		chunk := chunkAt(tile.Pos.Chunk())
		chunk.BlockEntities = append(chunk.BlockEntities, tile.NBT)
	}
	for _, entity := range b.Entities {
		pos, _ := stream.Float3(entity["Pos"])
		chunk := chunkAt(celler.ChunkPos{X: world.FloorCell(pos[0], 16), Z: world.FloorCell(pos[2], 16)})
		var key [8]byte
		binary.LittleEndian.PutUint64(key[:], uint64(entity["UniqueID"].(int64)))
		chunk.Actors = append(chunk.Actors, converter.BedrockActor{ID: key, NBT: entity})
	}
	output := make([]*bedrock.EncodedChunk, 0, len(chunks))
	for _, chunk := range chunks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		encoded, err := bedrockout.EncodeChunk(table, chunk)
		if err != nil {
			return nil, err
		}
		output = append(output, encoded)
	}
	return output, nil
}
