package resources

import (
	"neomega-blocks/ir"
	"neomega-r3-world/fixer/solidtable"
	"testing"
)

// 发布包必须让石头的六面都能连接，而下半砖只覆盖底面。
func TestReleasedSolidFaces(t *testing.T) {
	release, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	f, err := release.files.Open("solid-faces/solid-faces.nvsolid")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	table, err := solidtable.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if table[ir.IRBlock("minecraft:stone []").Tidy().Hash()] != 63 || table[ir.IRBlock(`minecraft:stone_slab ["type"="bottom"]`).Tidy().Hash()] != 4 {
		t.Fatal("实心表与发布的方块身份不匹配")
	}
}
