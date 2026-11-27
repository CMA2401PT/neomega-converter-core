package structure

import (
	"time"

	"neomega-converter-core/internal/pipeline"
	"neomega-converter-core/structure/internal/stream"
)

// Progress 描述当前阶段的工作量。Total 为零表示该阶段无法预先计数。
// reading 按压缩源文件字节计数，writing 按片区计数，extracting 按 zip 条目计数；
// 这些都是阶段进度，不是按耗时加权的整体百分比。
type Progress struct {
	Stage          string  `json:"stage"`
	Completed      int64   `json:"completed"`
	Total          int64   `json:"total"`
	ElapsedSeconds float64 `json:"elapsedSeconds"`
}

// Options 控制转换的内存预算、结构写出并发数与同步进度通知。
type Options struct {
	// MemoryMiB 是映射与并行工作的预算；零值为 512，至少 64。
	MemoryMiB int
	// Workers 是结构写出并发数的上限；零值按 CPU 自动选择，仍受内存预算约束。
	Workers int
	// Progress 由转换调用协程串行通知；回调应尽快返回。
	Progress func(Progress)
}

// withDefaults 补上零值选项，调用方只需要写关心的字段。
func (o Options) withDefaults() Options {
	if o.MemoryMiB == 0 {
		o.MemoryMiB = pipeline.DefaultMemoryMiB
	}
	return o
}

// newReporter 返回带去重的进度回调：同一阶段 200 ms 内只转发一次，阶段切换和完成不节流。
// 没有回调时返回空函数，调用方不必再判空。
func newReporter(progress func(Progress), started time.Time) stream.Report {
	if progress == nil {
		return func(string, int64, int64) {}
	}
	var last time.Time
	stage := ""
	return func(stageName string, done, total int64) {
		value := Progress{Stage: stageName, Completed: done, Total: total}
		now := time.Now()
		if value.Stage == stage && value.Completed != value.Total && now.Sub(last) < 200*time.Millisecond {
			return
		}
		stage, last = value.Stage, now
		value.ElapsedSeconds = now.Sub(started).Seconds()
		progress(value)
	}
}
