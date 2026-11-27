// Package metadata 描述应用加载的映射文件所选的版本和数据来源。
package metadata

import (
	"maps"
	"slices"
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

// Clone 返回可独立修改的来源清单。
func (i Info) Clone() Info {
	i.Sources = slices.Clone(i.Sources)
	for n := range i.Sources {
		i.Sources[n].Files = maps.Clone(i.Sources[n].Files)
	}
	return i
}
