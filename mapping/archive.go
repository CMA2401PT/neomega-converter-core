// Package mapping 定义主题文件的版本、来源和编码。应用可以分别加载每个主题。
package mapping

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Source 描述某一类数据的上游位置和许可。
type Source struct {
	Name    string            `json:"name"`
	URL     string            `json:"url"`
	Ref     string            `json:"ref"`
	Commit  string            `json:"commit"`
	License string            `json:"license"`
	Files   map[string]string `json:"files"`
}

// Info 记录选定的两侧版本以及本主题实际使用的上游文件。
type Info struct {
	Topic          string   `json:"topic"`
	JavaVersion    string   `json:"java_version"`
	BedrockVersion string   `json:"bedrock_version"`
	Sources        []Source `json:"sources"`
}

type Archive[T any] struct {
	Info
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

// Namespaced 补齐省略的 Minecraft 命名空间。
func Namespaced(name string) string {
	if name == "" {
		return ""
	}
	if strings.ContainsRune(name, ':') {
		return name
	}
	return "minecraft:" + name
}
