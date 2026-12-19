// Package testresources 让转换和修复的集成测试使用与命令相同的一套发布数据。
package testresources

import "neomega-converter/resources"

var Release = Must(resources.Open())

// Must 让缺失或损坏的测试资源在装配时报告原始错误。
func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
