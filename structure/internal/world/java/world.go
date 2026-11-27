package java

import (
	"context"

	cellerjava "celler/java"
	"neomega-converter-core/javaout"
	"neomega-converter-core/structure/internal/world"
	nbt "neomega-nbt/presets/v1"
)

// Write 把暂存片区里的方块写成 Java 存档，返回写出的区块数。
func (s *Builder) Write(ctx context.Context, dest world.Destination) (int, error) {
	// 按整个片区的高度预留调色板、编码结果和压缩工作区；这是并发估算，不是堆上限。
	dest.Budget.TaskBytes = max(int64(32*1024*1024), world.Width*world.Width*int64(s.highY-world.MinY)*4)
	save, err := cellerjava.OpenDirectory(dest.Directory, cellerjava.Options{})
	if err != nil {
		return 0, err
	}
	defer save.Close()
	count := 0
	err = world.Process(
		ctx,
		s.store,
		s.store.Ordered(),
		dest.Budget,
		dest.Report,
		s.encodeBucket,
		func(chunks []encodedChunk) error {
			for _, chunk := range chunks {
				if err := chunk.records.Write(save, cellerjava.Overworld, chunk.pos); err != nil {
					return err
				}
				count++
			}
			return nil
		},
	)
	if err != nil {
		return count, err
	}
	level, err := javaLevel(dest.Directory, dest.Name, s.spawn, s.highY)
	if err != nil {
		return count, err
	}
	if err = save.WriteLevel(level); err != nil {
		return count, err
	}
	return count, save.Commit()
}

// javaLevel 生成这次转换的 level.dat：创造模式的虚空超平坦主世界，出生点就是结构顶面。
// 高出主世界的结构再写一份扩展高度的数据包。
func javaLevel(dir, name string, spawn [3]int32, highY int32) (nbt.Document, error) {
	data := javaout.NewLevelData()
	data["LevelName"] = name
	data["SpawnX"], data["SpawnY"], data["SpawnZ"] = spawn[0], spawn[1], spawn[2]
	data["GameType"] = int32(1)
	data["allowCommands"] = int8(1)
	data["WorldGenSettings"] = javaout.WorldGenSettings(0, true, javaout.FlatGenerator("minecraft:plains", nil))
	level := javaout.Level(data)
	if highY > world.MaxY {
		if err := writeHeightPack(dir, &level, highY); err != nil {
			return nbt.Document{}, err
		}
	}
	return level, nil
}
