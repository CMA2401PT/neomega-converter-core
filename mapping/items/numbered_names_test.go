package items

import "testing"

// 多个变体可能共用 Java 名，写回时选用第一个 Bedrock 编号。
func TestPotionNumbers(t *testing.T) {
	data := Data{Supplements: Supplements{Potions: []string{"water", "water", "healing"}}}
	table := New(data)
	data.Potions[0] = "changed"
	if id, ok := table.Potions.BedrockID("minecraft:water"); !ok || id != 0 {
		t.Fatalf("water 对应的首选编号 = %d, %v", id, ok)
	}
	if name, ok := table.Potions.JavaName(1); !ok || name != "water" {
		t.Fatalf("第二个变体的名称 = %q, %v", name, ok)
	}
}
