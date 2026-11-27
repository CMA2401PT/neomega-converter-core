package stream

import (
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"

	nbt "neomega-nbt/presets/v1"
)

// Report 按阶段报告已完成的工作量。总量未知时传零。
type Report func(stage string, completed, total int64)

// Source 描述一次读取。大字段可以在 TempDir 暂存，转换入口统一清理目录。
type Source struct {
	Context context.Context
	Path    string
	TempDir string
	Report  Report
}

// Decode 直接从文件解压到调用方的接收器，结束时校验 gzip 尾部和多余数据。
func (s Source) Decode(target any, encoding nbt.Encoding) error {
	file, err := os.Open(s.Path)
	if err != nil {
		return err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return err
	}
	counted := &progressReader{reader: ContextReader{Context: s.Context, Reader: file}, total: stat.Size(), report: s.Report}
	s.Report("reading", 0, stat.Size())
	reader := bufio.NewReaderSize(counted, 64*1024)
	magic, err := reader.Peek(2)
	if err != nil {
		return err
	}
	if magic[0] == 0x1f && magic[1] == 0x8b {
		zipped, err := gzip.NewReader(reader)
		if err != nil {
			return err
		}
		defer zipped.Close()
		reader = bufio.NewReaderSize(zipped, 128*1024)
	}
	options := nbt.OptDecodeFromNBT{Encoding: encoding}
	if err := nbt.DecodeFromNBT(reader, target, options); err != nil {
		return err
	}
	if _, err = reader.ReadByte(); err != io.EOF {
		if err != nil {
			return err
		}
		return fmt.Errorf("structure: trailing NBT data")
	}
	s.Report("arranging", 0, 0)
	return s.Context.Err()
}

// ContextReader 在每次读取前检查取消；解压和复制都按块读取，取消不必等整份文件读完。
type ContextReader struct {
	Context context.Context
	Reader  io.Reader
}

func (r ContextReader) Read(data []byte) (int, error) {
	if err := r.Context.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(data)
}

// progressReader 计量实际读入的源文件字节，不额外读取或缓存数据。
type progressReader struct {
	reader      io.Reader
	done, total int64
	report      Report
}

func (r *progressReader) Read(data []byte) (int, error) {
	n, err := r.reader.Read(data)
	r.done += int64(n)
	r.report("reading", r.done, r.total)
	return n, err
}
