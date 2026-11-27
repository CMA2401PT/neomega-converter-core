package patterns

import (
	lookup "neomega-converter-core/mapping/patterns"
	"testing"
)

func TestSupplementFillsEachMissingDirection(t *testing.T) {
	data, err := Build([]byte(`{"primary":{"id":"p"}}`), []byte(`{"minecraft:alias":"p","minecraft:primary":"old"}`))
	if err != nil {
		t.Fatal(err)
	}
	table := lookup.New(data)
	for _, code := range []string{"p", "old"} {
		if name, _ := table.BannerPattern(code); name != "minecraft:primary" {
			t.Errorf("代码 %s 返回 %s", code, name)
		}
	}
	for _, name := range []string{"primary", "alias"} {
		if code, _ := table.BannerPatternCode(name); code != "p" {
			t.Errorf("图案 %s 返回 %s", name, code)
		}
	}
}
