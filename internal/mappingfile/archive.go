// Package mappingfile 读写生成器与主题查询包共用的映射文件格式。
package mappingfile

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"

	"neomega-converter-core/mapping/metadata"
)

type Archive[T any] struct {
	metadata.Info
	Data T `json:"data"`
}

// Decode 读取整个压缩流以校验校验和，并确认文件属于请求的主题。
func Decode[T any](data []byte, topic string) (Archive[T], error) {
	var a Archive[T]
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return a, err
	}
	defer reader.Close()
	raw, err := io.ReadAll(reader)
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(raw, &a); err != nil {
		return a, err
	}
	if a.Topic != topic {
		return a, fmt.Errorf("需要 %s 表，实际为 %q", topic, a.Topic)
	}
	return a, nil
}
