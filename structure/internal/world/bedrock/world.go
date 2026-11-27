package bedrockworld

import (
	"context"
	"os"
	"path/filepath"

	"celler/bedrock"
	"neomega-converter-core/bedrockout"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/structure/internal/world"
)

// bucketWorkspaceBytes 是单个片区展开双层方块、编码并压缩所需的工作区估算。
const bucketWorkspaceBytes = 64 * 1024 * 1024

// Write 按预算并行编码双层区块，在唯一的写入者中提交数据库批次。
func Write(
	ctx context.Context,
	dest world.Destination,
	table *biomes.Table,
	sink *world.Store,
	blocks []bedrock.Block,
	spawn [3]int32,
) error {
	save, err := bedrock.Open(dest.Directory, bedrock.Options{})
	if err != nil {
		return err
	}
	closed := false
	defer func() {
		if !closed {
			save.Close()
		}
	}()
	buckets := sink.Ordered()
	// 各片区在编码前分好连续编号，并行完成次序不会影响实体引用键。
	actorID := int64(1)
	for _, b := range buckets {
		for _, entity := range b.Entities {
			entity["UniqueID"] = actorID
			actorID++
		}
	}
	dest.Budget.TaskBytes = bucketWorkspaceBytes
	dest.Budget.Reserved = 2 * bedrockout.BatchBytes
	batch := bedrockout.NewBatch(save, true)
	err = world.Process(
		ctx,
		sink,
		buckets,
		dest.Budget,
		dest.Report,
		func(ctx context.Context, b *world.Bucket) ([]*bedrock.EncodedChunk, error) {
			return encodeBucket(ctx, table, sink, b, blocks)
		},
		func(chunks []*bedrock.EncodedChunk) error {
			for _, chunk := range chunks {
				if err := batch.Add(chunk, nil); err != nil {
					return err
				}
			}
			return nil
		},
	)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := batch.Flush(); err != nil {
		return err
	}
	// 创造模式的虚空超平坦世界，只写名称和出生点，其余字段由游戏取默认值。
	data := bedrockout.NewLevelData()
	data["LevelName"] = dest.Name
	data["SpawnX"], data["SpawnY"], data["SpawnZ"] = spawn[0], spawn[1], spawn[2]
	data["GameType"] = int32(1)
	data["Generator"] = int32(2)
	data["FlatWorldLayers"] = `{"biome_id":1,"block_layers":[]}`
	if err = save.WriteLevel(bedrockout.Level(data)); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dest.Directory, "levelname.txt"), []byte(dest.Name), 0644); err != nil {
		return err
	}
	closed = true
	return save.Close()
}
