package template

import (
	"testing"

	nbt "neomega-nbt/presets/v1"
)

// 直接把列表读到预装的字段，验证普通结构体收到每个方块后，流按原顺序写出记录。
func TestPlacementStreamReceivesCompounds(t *testing.T) {
	file := templateFile{Blocks: placementStream{dir: t.TempDir()}}
	blocks := &file.Blocks
	defer blocks.Close()
	err := nbt.DecodeFromSNBT(
		"{blocks:[{pos:[1,2,3],state:7},{pos:[4,5,6],state:9}]}",
		&file,
		nbt.OptDecodeFromSNBT{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if blocks.count != 2 {
		t.Fatalf("记录数 %d，期望 2", blocks.count)
	}
	records, err := blocks.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer records.Close()
	for _, want := range []struct {
		pos   [3]int32
		state uint32
	}{
		{[3]int32{1, 2, 3}, 7},
		{[3]int32{4, 5, 6}, 9},
	} {
		pos, state, err := nextPlacement(records)
		if err != nil || pos != want.pos || state != want.state {
			t.Fatalf("读到 (%v, %d)，期望 (%v, %d)，错误 %v", pos, state, want.pos, want.state, err)
		}
	}
}
