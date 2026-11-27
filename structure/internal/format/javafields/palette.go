package javafields

import (
	"fmt"

	"neomega-blocks/ir"
)

// PaletteEntry 是 Java 结构里的调色板条目：方块名加属性表。
type PaletteEntry struct {
	Name       string
	Properties map[string]any
}

// Palette 把 Java 调色板条目转成整理过的 IR 状态。
func Palette(entries []PaletteEntry) ([]ir.IRBlock, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("structure: empty Java palette")
	}
	result := make([]ir.IRBlock, len(entries))
	for i, entry := range entries {
		block, err := ir.NewIRBlockFromGo(entry.Name, entry.Properties)
		if err != nil {
			return nil, err
		}
		result[i] = block.Tidy()
	}
	return result, nil
}
