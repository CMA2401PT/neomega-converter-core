package litematic

import (
	"fmt"
	"math/bits"
)

// packedLayout 是 BlockStates 的位打包方式：老版本每个 long 从边界重新开始，
// 新版本是连续位流，一个索引可以跨两个 long。
type packedLayout int

const (
	spanningLayout packedLayout = iota // 连续位流
	wordLayout                         // 每个 long 各自打包，尾部补齐
)

// eachRun 解出区域的全部方块，把连续相同的调色板索引合并成游程后交给 visit。
// 由调色板和源数组的长度确定索引位宽及 long 的填充方式。
func (r *region) eachRun(name string, volume uint64, visit func(start, length uint64, state uint32) error) error {
	width := uint(max(2, bits.Len(uint(len(r.BlockStatePalette)-1))))
	// 两种打包方式写入的 long 数不同：连续位流按位数算，逐 long 打包按每 long 能放几个索引算。
	spanningWords := (volume*uint64(width) + 63) / 64
	packedWords := (volume + uint64(64/width) - 1) / uint64(64/width)
	words := uint64(r.BlockStates.Count)
	if words != spanningWords && words != packedWords && !(len(r.BlockStatePalette) == 1 && words == 0) {
		return fmt.Errorf("litematic: region %q invalid BlockStates length", name)
	}
	layout := wordLayout
	if words == spanningWords {
		layout = spanningLayout
	}

	reader, err := r.BlockStates.Open()
	if err != nil {
		return err
	}
	defer reader.Close()
	if r.BlockStates.Count == 0 {
		// 单条目调色板可用显式空数组表示整片区域使用零号状态。
		return visit(0, volume, 0)
	}
	mask := uint64(1<<width) - 1
	var word uint64
	remaining := uint(0)
	var runState uint32
	var runStart, runLength uint64
	flush := func() error {
		if runLength == 0 {
			return nil
		}
		return visit(runStart, runLength, runState)
	}
	for index := uint64(0); index < volume; index++ {
		if remaining == 0 {
			next, err := reader.One()
			if err != nil {
				return err
			}
			word, remaining = next, 64
		}
		value := word & mask
		if remaining < width {
			// 当前 long 剩下的位不够一个索引，取下一个 long 的低位补齐索引。
			tail := remaining
			next, err := reader.One()
			if err != nil {
				return err
			}
			value = (word | next<<tail) & mask
			word, remaining = next>>(width-tail), 64-(width-tail)
		} else {
			word >>= width
			remaining -= width
		}
		if layout == wordLayout && remaining < width {
			remaining = 0 // 丢弃这个 long 尾部的填充位
		}
		if runLength > 0 && runState != uint32(value) {
			if err := flush(); err != nil {
				return err
			}
			runLength = 0
		}
		if runLength == 0 {
			runStart, runState = index, uint32(value)
		}
		runLength++
	}
	return flush()
}
