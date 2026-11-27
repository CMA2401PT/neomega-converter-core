package loottable

import "testing"

func TestJavaID(t *testing.T) {
	for _, test := range []struct{ in, want string }{
		{"loot_tables/chests/simple_dungeon.json", "minecraft:chests/simple_dungeon"},
		{"chests/simple_dungeon.json", "minecraft:chests/simple_dungeon"},
		{"minecraft:chests/simple_dungeon", "minecraft:chests/simple_dungeon"},
		{"custom:path", "custom:path"},
	} {
		if got := JavaID(test.in); got != test.want {
			t.Fatalf("JavaID(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}
