package items

import (
	"neomega-converter-core/internal/testresources"
	"reflect"
	"testing"

	"neomega-blocks/ir"
	nbt "neomega-nbt/presets/v1"
)

func TestConvertItem(t *testing.T) {
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "log",
			src:  `{Name:"minecraft:oak_log",Count:12b,Slot:3b}`,
			want: `{id:"minecraft:oak_log",count:12,Slot:3b}`,
		},
		{
			name: "block aux and tag damage ignored with enchantments",
			src:  `{Name:"minecraft:oak_log",Count:1b,Damage:9s,tag:{Damage:4,ench:[{id:17s,lvl:3s},{id:40s,lvl:2s}]}}`,
			want: `{id:"minecraft:oak_log",count:1,components:{"minecraft:enchantments":{levels:{"minecraft:unbreaking":3,"minecraft:breach":2}}}}`,
		},
		{
			name: "block aux is not damage",
			src:  `{Name:"minecraft:oak_log",Count:1b,Damage:7s}`,
			want: `{id:"minecraft:oak_log",count:1}`,
		},
		{
			name: "block ignores tag short damage",
			src:  `{Name:"minecraft:oak_log",Count:1b,Damage:7,tag:{Damage:2s}}`,
			want: `{id:"minecraft:oak_log",count:1}`,
		},
		{
			name: "block ignores zero tag damage",
			src:  `{Name:"minecraft:oak_log",Count:1b,Damage:7s,tag:{Damage:0}}`,
			want: `{id:"minecraft:oak_log",count:1}`,
		},
		{
			// 当前表未命中 wool=14、log=2，按名称回退得到默认变体。
			name: "legacy wool aux falls back to name",
			src:  `{Name:"minecraft:wool",Count:1b,Damage:14s}`,
			want: `{id:"minecraft:white_wool",count:1}`,
		},
		{
			name: "legacy log aux falls back to name",
			src:  `{Name:"minecraft:log",Count:1b,Damage:2s}`,
			want: `{id:"minecraft:oak_log",count:1}`,
		},
		{
			name: "Block takes priority over name and aux",
			src:  `{Name:"minecraft:wool",Count:1b,Damage:11s,Block:{name:"minecraft:red_wool",states:{},version:18168865}}`,
			want: `{id:"minecraft:red_wool",count:1}`,
		},
		{
			name: "Block legacy states",
			src:  `{Name:"minecraft:planks",Count:1b,Block:{name:"minecraft:planks",states:{wood_type:"spruce"},version:18168865}}`,
			want: `{id:"minecraft:spruce_planks",count:1}`,
		},
		{
			name: "invalid aux falls back to name",
			src:  `{Name:"minecraft:oak_log",Count:1b,Damage:32767s}`,
			want: `{id:"minecraft:oak_log",count:1}`,
		},
		{
			name: "water potion",
			src:  `{Name:"minecraft:potion",Count:1b,Damage:0s}`,
			want: `{id:"minecraft:potion",count:1,components:{"minecraft:potion_contents":{potion:"minecraft:water"}}}`,
		},
		{
			name: "splash potion aux is not damage",
			src:  `{Name:"minecraft:splash_potion",Count:2b,Damage:21s,tag:{Damage:9}}`,
			want: `{id:"minecraft:splash_potion",count:2,components:{"minecraft:potion_contents":{potion:"minecraft:healing"}}}`,
		},
		{
			name: "lingering final potion",
			src:  `{Name:"minecraft:lingering_potion",Count:1b,Damage:46}`,
			want: `{id:"minecraft:lingering_potion",count:1,components:{"minecraft:potion_contents":{potion:"minecraft:infested"}}}`,
		},
		{
			name: "tipped arrow offset",
			src:  `{Name:"minecraft:arrow",Count:8b,Slot:0b,Damage:22s}`,
			want: `{id:"minecraft:tipped_arrow",count:8,Slot:0b,components:{"minecraft:potion_contents":{potion:"minecraft:healing"}}}`,
		},
		{
			name: "written book",
			src:  `{Name:"minecraft:written_book",Count:1b,tag:{title:"标题",author:"作者",generation:2s,pages:[{text:"§a第一页"},{text:""}]}}`,
			want: `{id:"minecraft:written_book",count:1,components:{"minecraft:written_book_content":{title:{raw:"标题"},author:"作者",generation:2,pages:[{raw:'{"text":"第一页","color":"green"}'},{raw:'{"text":""}'}],resolved:1b}}}`,
		},
		{
			name: "writable book",
			src:  `{Name:"minecraft:writable_book",Count:1b,tag:{pages:[{text:"§a草稿"}]}}`,
			want: `{id:"minecraft:writable_book",count:1,components:{"minecraft:writable_book_content":{pages:[{raw:"§a草稿"}]}}}`,
		},
		{
			name: "empty writable book",
			src:  `{Name:"minecraft:writable_book",Count:1b}`,
			want: `{id:"minecraft:writable_book",count:1,components:{"minecraft:writable_book_content":{pages:[]}}}`,
		},
		{
			name: "tool",
			src:  `{Name:"minecraft:diamond_sword",Count:1b}`,
			want: `{id:"minecraft:diamond_sword",count:1}`,
		},
		{
			name: "tool components",
			src:  `{Name:"minecraft:diamond_sword",Count:1b,Damage:100s,tag:{Damage:5,display:{Name:"剑",Lore:["第一行","第二行"]},Unbreakable:1b,RepairCost:3}}`,
			want: `{id:"minecraft:diamond_sword",count:1,components:{"minecraft:damage":5,"minecraft:custom_name":'{"text":"剑"}',"minecraft:lore":['{"text":"第一行"}','{"text":"第二行"}'],"minecraft:unbreakable":{},"minecraft:repair_cost":3}}`,
		},
		{
			name: "dyed colour",
			src:  `{Name:"minecraft:leather_chestplate",Count:1b,tag:{customColor:65280}}`,
			want: `{id:"minecraft:leather_chestplate",count:1,components:{"minecraft:dyed_color":{rgb:65280}}}`,
		},
		{
			name: "enchanted book",
			src:  `{Name:"minecraft:enchanted_book",Count:1b,tag:{ench:[{id:17s,lvl:3s}]}}`,
			want: `{id:"minecraft:enchanted_book",count:1,components:{"minecraft:stored_enchantments":{levels:{"minecraft:unbreaking":3}}}}`,
		},
		{
			name: "legacy scute",
			src:  `{Name:"minecraft:scute",Count:3b}`,
			want: `{id:"minecraft:turtle_scute",count:3}`,
		},
		{
			name: "legacy record",
			src:  `{Name:"minecraft:record_13",Count:1b}`,
			want: `{id:"minecraft:music_disc_13",count:1}`,
		},
		{name: "zero count", src: `{Name:"minecraft:oak_log",Count:0b}`},
		{name: "negative count", src: `{Name:"minecraft:oak_log",Count:-1b}`},
		{name: "air", src: `{Name:"minecraft:air",Count:1b}`},
		{name: "empty name", src: `{Name:"",Count:1b}`},
		{name: "decay", src: `{Name:"minecraft:potion",Count:1b,Damage:36s}`},
		{name: "negative potion", src: `{Name:"minecraft:potion",Count:1b,Damage:-1s}`},
		{name: "out of range potion", src: `{Name:"minecraft:potion",Count:1b,Damage:47s}`},
		{name: "decay arrow", src: `{Name:"minecraft:arrow",Count:1b,Damage:37s}`},
		{name: "out of range arrow", src: `{Name:"minecraft:arrow",Count:1b,Damage:48s}`},
		{
			name: "ordinary arrow",
			src:  `{Name:"minecraft:arrow",Count:1b,Damage:0s}`,
			want: `{id:"minecraft:arrow",count:1}`,
		},
		{
			name: "nested container",
			src:  `{Name:"minecraft:undyed_shulker_box",Count:1b,tag:{Items:[{Name:"minecraft:oak_log",Count:1b,Slot:0b}]}}`,
			want: `{id:"minecraft:shulker_box",count:1,components:{"minecraft:container":[{slot:0,item:{id:"minecraft:oak_log",count:1}}]}}`,
		},
		{
			// 容器里转不出的物品跳过，容器本身保留。
			name: "nested container drops unknown item",
			src:  `{Name:"minecraft:undyed_shulker_box",Count:1b,tag:{Items:[{Name:"minecraft:not_a_real_item",Count:1b,Slot:0b}]}}`,
			want: `{id:"minecraft:shulker_box",count:1}`,
		},
		{name: "unknown enchantment", src: `{Name:"minecraft:oak_log",Count:1b,tag:{ench:[{id:17s,lvl:3s},{id:41s,lvl:1s}]}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			src := decode(t, test.src)
			got := ConvertItem(testresources.BedrockToJavaItems(), src)
			if test.want == "" {
				if got != nil {
					t.Fatalf("expected skipped item, got %v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("supported item was skipped")
			}
			encoded, err := nbt.EncodeDocument(nbt.Document{Value: got}, nbt.EncodingBigEndian)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := nbt.DecodeDocument(encoded, nbt.EncodingBigEndian)
			if err != nil {
				t.Fatal(err)
			}
			want := decode(t, test.want)
			// SNBT 比较忽略空列表的元素类型，同时保留数值宽度。
			if snbt(t, decoded.Value) != snbt(t, want) {
				t.Fatalf("got %#v, want %#v", decoded.Value, want)
			}
		})
	}
}

func TestItemBlockAuxState(t *testing.T) {
	// 物品 ID 不体现原木朝向，直接检查状态以区分 aux 转换与名称回退。
	got, ok := itemBlock(testresources.BedrockToJavaItems(), nbt.Compound{}, "minecraft:birch_log", 2)
	want := ir.IRBlock(`minecraft:birch_log ["axis"="z"]`).Tidy()
	if !ok || got != want {
		t.Fatalf("got %s (%t), want %s", got, ok, want)
	}
}

func TestBookMultiline(t *testing.T) {
	text := "§a首行\n第二行\n第三行\n第四行\n第五行\n"
	for _, name := range []string{"written_book", "writable_book"} {
		t.Run(name, func(t *testing.T) {
			got := ConvertItem(testresources.BedrockToJavaItems(), nbt.Compound{
				"Name": "minecraft:" + name, "Count": int8(1),
				"tag": nbt.Compound{"pages": []nbt.Compound{{"text": text}}},
			})
			comps := got["components"].(nbt.Compound)
			content := comps["minecraft:"+name+"_content"].(nbt.Compound)
			pages, _ := nbt.Compounds(content["pages"])
			want := text
			if name == "written_book" {
				want = `{"text":"首行\n第二行\n第三行\n第四行\n第五行\n","color":"green"}`
			}
			if len(pages) != 1 || pages[0]["raw"] != want {
				t.Fatalf("unexpected pages: %v", pages)
			}
		})
	}
}

func decode(t *testing.T, text string) nbt.Compound {
	t.Helper()
	// 实际输入由二进制 NBT 解码，compound 列表具有确定的元素类型。
	encoded, err := nbt.SNBTToNBT(text, nbt.OptSNBTToNBT{Encoding: nbt.EncodingLittleEndian})
	if err != nil {
		t.Fatal(err)
	}
	document, err := nbt.DecodeDocument(encoded, nbt.EncodingLittleEndian)
	if err != nil {
		t.Fatal(err)
	}
	return document.Value
}

func snbt(t *testing.T, value nbt.Compound) string {
	t.Helper()
	text, err := nbt.EncodeToSNBT(value, nbt.OptEncodeToSNBT{SortMapKey: true})
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestConvertItemReported(t *testing.T) {
	var reported []string
	report := func(name string) { reported = append(reported, name) }
	if got := ConvertItemReported(testresources.BedrockToJavaItems(), nbt.Compound{"Name": "minecraft:not_a_real_item", "Count": int8(1)}, report); got != nil {
		t.Fatalf("unknown item converted: %v", got)
	}
	if got := ConvertItemReported(testresources.BedrockToJavaItems(), nbt.Compound{"Name": "minecraft:potion", "Count": int8(1), "Damage": int16(99)}, report); got != nil {
		t.Fatalf("bad potion converted: %v", got)
	}
	// 空气、空名字和非正数量不是“转换失败”，不应上报。
	if got := ConvertItemReported(testresources.BedrockToJavaItems(), nbt.Compound{"Name": "minecraft:air", "Count": int8(1)}, report); got != nil {
		t.Fatal("air converted")
	}
	if got := ConvertItemReported(testresources.BedrockToJavaItems(), nbt.Compound{"Name": "minecraft:oak_log", "Count": int8(0)}, report); got != nil {
		t.Fatal("empty stack converted")
	}
	if got := ConvertItemReported(testresources.BedrockToJavaItems(), nbt.Compound{"Name": "minecraft:oak_log", "Count": int8(1)}, report); got == nil {
		t.Fatal("valid item skipped")
	}
	want := []string{"minecraft:not_a_real_item", "minecraft:potion"}
	if !reflect.DeepEqual(reported, want) {
		t.Fatalf("reported = %v, want %v", reported, want)
	}
}
