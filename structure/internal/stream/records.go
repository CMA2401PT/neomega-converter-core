package stream

import (
	"bufio"
	"compress/gzip"
	"os"
)

// Records 是压缩临时文件。调用方把记录写进 Writer，收尾时依次刷出
// Writer、zipped、packed 到文件；顺序不能换，gzip 的尾部必须写在压缩流之后。
type Records struct {
	path   string
	file   *os.File
	zipped *gzip.Writer
	packed *bufio.Writer // gzip 的输出缓冲
	Writer *bufio.Writer // 调用方的写入缓冲
}

// NewRecords 在 dir 下建一个压缩临时文件；调用方用完必须 Finish 或 Close。
func NewRecords(dir, pattern string) (*Records, error) {
	file, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return nil, err
	}
	w := &Records{path: file.Name(), file: file}
	w.packed = bufio.NewWriterSize(file, 64*1024)
	// BestSpeed 是合法级别，gzip 不会在这里返回错误。
	w.zipped, _ = gzip.NewWriterLevel(w.packed, gzip.BestSpeed)
	w.Writer = bufio.NewWriterSize(w.zipped, 64*1024)
	return w, nil
}

// Finish 刷出所有缓冲并关闭文件；重复调用只关一次。
func (w *Records) Finish() error {
	if w.file == nil {
		return nil
	}
	if err := w.Writer.Flush(); err != nil {
		return err
	}
	if err := w.zipped.Close(); err != nil {
		return err
	}
	if err := w.packed.Flush(); err != nil {
		return err
	}
	return w.Close()
}

// Close 释放没有正常收尾的临时文件，已关闭时什么也不做。
func (w *Records) Close() error {
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	// 多区域结构仍需回读这些文件，只保留路径即可释放每个区域的压缩缓冲。
	w.Writer, w.zipped, w.packed = nil, nil, nil
	return err
}

// Reader 从头回读已完成的记录。各读取者独占自己的解压缓冲。
func (w *Records) Reader() (*RecordReader, error) {
	file, err := os.Open(w.path)
	if err != nil {
		return nil, err
	}
	zipped, err := gzip.NewReader(bufio.NewReaderSize(file, 64*1024))
	if err != nil {
		file.Close()
		return nil, err
	}
	return &RecordReader{Reader: bufio.NewReaderSize(zipped, 64*1024), file: file, zipped: zipped}, nil
}

// RecordReader 同时持有解压流和底层文件句柄，调用方在回读结束后关闭。
type RecordReader struct {
	*bufio.Reader
	file   *os.File
	zipped *gzip.Reader
}

func (r *RecordReader) Close() { r.zipped.Close(); r.file.Close() }
