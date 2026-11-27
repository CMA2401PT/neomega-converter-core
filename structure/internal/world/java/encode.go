package java

import (
	"context"

	"celler"
	cellerjava "celler/java"
	"neomega-converter-core/javaout"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world"
)

// encodedChunk 是一根已经编码并压缩好的区块。
type encodedChunk struct {
	pos     celler.ChunkPos
	records javaout.Records
}

// encodeBucket 把一个片区的游程展开成区块柱再编码。可变调色板和编码缓冲只属于当前任务，
// 片区之间只共享源数据。
func (s *Builder) encodeBucket(ctx context.Context, b *world.Bucket) ([]encodedChunk, error) {
	built := columns{}
	if err := s.store.ReadRuns(ctx, b, func(x, y, z, length int32, state uint32) error {
		built.placeRow(x, y, z, length, s.palette[state])
		return nil
	}); err != nil {
		return nil, err
	}
	for _, tile := range b.Tiles {
		col := built.at(tile.Pos.Chunk())
		col.blockEntities = append(col.blockEntities, cellerjava.BlockEntity(tile))
	}
	for _, entity := range b.Entities {
		pos, _ := stream.Float3(entity["Pos"])
		col := built.at(celler.ChunkPos{X: world.FloorCell(pos[0], 16), Z: world.FloorCell(pos[2], 16)})
		col.entities = append(col.entities, entity)
	}
	height := javaout.Height{Low: world.MinY >> 4, High: (s.highY >> 4) - 1}
	output := make([]encodedChunk, 0, len(built))
	for pos, col := range built {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		chunk := col.chunk(pos)
		if chunk == nil {
			continue
		}
		records, err := javaout.Encode(chunk, height)
		if err != nil {
			return nil, err
		}
		output = append(output, encodedChunk{pos: pos, records: records})
	}
	return output, nil
}
