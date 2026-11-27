package conversiondata_test

import (
	"testing"
	"testing/fstest"

	"neomega-blocks/ir"
	hashtoblock "neomega-blocks/resourcegen/hash-to-block"
	"neomega-blocks/storage/num_lookup"
	"neomega-converter-core/conversiondata"
)

// 同一实现用三份文件即可转换一个方向；原始属性中的历史含义优先于默认属性。
func TestSingleDirectionFiles(t *testing.T) {
	const input ir.IRBlock = "example:source []"
	const legacy ir.IRBlock = `example:source ["old"="true"]`
	const modern ir.IRBlock = "example:modern []"
	const previous ir.IRBlock = "example:previous []"
	mapping := num_lookup.NewTwoLayerNumMap[uint32, uint32]()
	mapping.Set(input.Hash(), modern.Hash())
	mapping.Set(legacy.Hash(), previous.Hash())
	for _, side := range []struct{ source, target string }{{"java", "bedrock"}, {"bedrock", "java"}} {
		t.Run(side.source, func(t *testing.T) {
			files := fstest.MapFS{
				side.source + "_default_properties.json":              {Data: []byte(`{"example:source":"[]"}`)},
				side.source + "_hash_to_" + side.target + "_hash.bin": {Data: mapping.Dump()},
				side.target + "_hash_to_block.bin":                    {Data: hashtoblock.Generate([]ir.IRBlock{modern, previous})},
			}
			loader := conversiondata.NewLoader(files)
			open, opposite := loader.Java2BedrockBlockCvt, loader.Bedrock2JavaBlockCvt
			if side.source == "bedrock" {
				open, opposite = opposite, open
			}
			cvt, err := open()
			if err != nil {
				t.Fatal(err)
			}
			for _, test := range []struct{ in, want ir.IRBlock }{{input, modern}, {legacy, previous}, {`example:source ["ignored"="yes"]`, modern}} {
				got, ok := cvt.Convert(test.in)
				if !ok || got != test.want {
					t.Fatalf("%s 得到 %s, %v，期望 %s", test.in, got, ok, test.want)
				}
			}
			if _, ok := cvt.Convert("example:missing []"); ok {
				t.Fatal("未知输入命中映射")
			}
			if _, err := opposite(); err == nil {
				t.Fatal("缺少反向资源却成功打开")
			}
		})
	}
}
