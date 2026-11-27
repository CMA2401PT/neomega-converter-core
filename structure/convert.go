// Package structure 将有限体积的结构文件流式写成 Java 或基岩版存档。
package structure

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"neomega-converter-core/conversiondata"
	"neomega-converter-core/internal/pipeline"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world"
)

// Edition 是写出的存档版本。
type Edition string

const (
	// Java 结构保留 Java 状态，写成 Java 世界。
	Java Edition = "java"
	// Bedrock 结构保留原生双层状态，写成基岩世界。
	Bedrock Edition = "bedrock"
)

// Result 说明实际写出的存档种类与位置，viewer 按 Edition 选择原生存档读取器。
type Result struct {
	Directory string
	Name      string
	Edition   Edition
	// Chunks 是生成的 Java 柱子数；原生 Bedrock 路径不扫描计数。
	Chunks int
}

// FileKind 返回支持的结构格式；空字符串表示不是本转换器的输入。
func FileKind(path string) string {
	kind := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	if _, ok := formats[kind]; ok {
		return kind
	}
	return ""
}

// WorldDirectory 返回与源文件同路径、去掉最后一个扩展名的存档目录。
func WorldDirectory(path string) string { return strings.TrimSuffix(path, filepath.Ext(path)) }

// ConvertFile 流式读取结构并生成原生存档。输出为空时使用源文件旁的同名目录。
// 已有非空目录不会覆盖；转换成功前只写临时目录，失败不留下半成品世界。
func ConvertFile(ctx context.Context, resources *conversiondata.Structure, input, output string, options ...Options) (Result, error) {
	opts := Options{}
	if len(options) > 0 {
		opts = options[0]
	}
	opts = opts.withDefaults()
	if opts.MemoryMiB < 64 || opts.Workers < 0 {
		return Result{}, fmt.Errorf("结构转换内存预算至少 64 MiB，workers 不能为负数")
	}
	kind := FileKind(input)
	inputFormat, ok := formats[kind]
	if !ok {
		return Result{}, fmt.Errorf("不支持的结构格式：%s", filepath.Ext(input))
	}
	if output == "" {
		output = WorldDirectory(input)
	}
	absolute, err := filepath.Abs(output)
	if err != nil {
		return Result{}, err
	}
	result := Result{
		Directory: absolute,
		Name:      strings.TrimSuffix(filepath.Base(input), filepath.Ext(input)),
		Edition:   inputFormat.edition,
	}
	// 检查发生在解析之前，避免大文件转换完成后才发现同名存档。
	if entries, err := os.ReadDir(absolute); err == nil && len(entries) > 0 {
		return result, fmt.Errorf("输出目录已有内容：%s", absolute)
	} else if err != nil && !os.IsNotExist(err) {
		return result, err
	}
	if err = os.MkdirAll(filepath.Dir(absolute), 0755); err != nil {
		return result, err
	}
	staging, err := os.MkdirTemp(filepath.Dir(absolute), ".structure-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(staging)
	worldDir := filepath.Join(staging, "world")
	if err = os.Mkdir(worldDir, 0755); err != nil {
		return result, err
	}
	report := newReporter(opts.Progress, time.Now())
	request := conversion{
		source: stream.Source{Context: ctx, Path: input, TempDir: staging, Report: report},
		dest: world.Destination{
			Directory: worldDir,
			Name:      result.Name,
			Budget:    pipeline.Limit{MemoryMiB: opts.MemoryMiB, Requested: opts.Workers},
			Report:    report,
		},
		resources: resources,
	}
	result.Chunks, err = inputFormat.convert(request)
	if err != nil {
		return result, err
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	report("finishing", 0, 0)
	// 仅移除先前确认过的空目录；非空目录在 Rename 时仍会失败。
	if err = os.Remove(absolute); err != nil && !os.IsNotExist(err) {
		return result, err
	}
	if err = os.Rename(worldDir, absolute); err != nil {
		return result, err
	}
	report("complete", 1, 1)
	return result, nil
}
