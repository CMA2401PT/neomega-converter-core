package world

import (
	"context"

	"neomega-converter-core/internal/pipeline"
	"neomega-converter-core/structure/internal/stream"
)

// Destination 指定原生世界的暂存目录、存档名与可用于写出的预算。
// Budget 的任务及批次预留量由具体版本的写出器填入。
type Destination struct {
	Directory string
	Name      string
	Budget    pipeline.Limit
	Report    stream.Report
}

// Process 按预算封存游程并并行编码各片区，再按输入顺序交给唯一的写入者。
// 函数返回前会等待所有读取者退出，之后调用方可以关闭暂存文件。
func Process[T any](
	ctx context.Context,
	store *Store,
	buckets []*Bucket,
	limit pipeline.Limit,
	report stream.Report,
	encode func(context.Context, *Bucket) (T, error),
	write func(T) error,
) error {
	view, err := store.seal(max(0, int64(limit.MemoryMiB)*1024*1024-limit.TaskBytes-limit.Reserved))
	if err != nil {
		return err
	}
	defer view.Close()
	limit.Reserved += view.MappedBytes
	workers, err := pipeline.Workers(limit)
	if err != nil {
		return err
	}
	var completed int64
	total := int64(len(buckets))
	report("writing", 0, total)
	return pipeline.Run(ctx, workers, func(ctx context.Context, yield func(*Bucket) error) error {
		for _, b := range buckets {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := yield(b); err != nil {
				return err
			}
		}
		return nil
	}, encode, func(result T) error {
		if err := write(result); err != nil {
			return err
		}
		completed++
		report("writing", completed, total)
		return nil
	})
}
