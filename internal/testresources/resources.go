// Package testresources 为需要完整方块表的转换测试提供共享数据。
package testresources

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"

	"neomega-blocks/blockconv"
	"neomega-converter-core/conversiondata"
	"neomega-converter-core/mapping/bannerpatterns"
	"neomega-converter-core/mapping/biomes"
	"neomega-converter-core/mapping/entities"
	"neomega-converter-core/mapping/items"
)

// Loader 使用指定的集成测试目录。默认在首次运行时生成本地测试资源。
var Loader = sync.OnceValue(func() *conversiondata.Loader {
	dir := os.Getenv("NEOMEGA_CONVERSION_TABLES")
	if dir == "" {
		_, file, _, _ := runtime.Caller(0)
		here := filepath.Dir(file)
		dir = filepath.Join(here, "generated")
		cmd := exec.Command("python3", filepath.Join(here, "prepare.py"))
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			panic(err)
		}
	}
	return conversiondata.NewLoader(os.DirFS(dir))
})

// 测试固定使用已生成的数据，加载失败直接使该用例失败。
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}
func Bedrock2JavaBlockCvt() *blockconv.BlockConverter { return must(Loader().Bedrock2JavaBlockCvt()) }
func BedrockToJavaBlocks() *conversiondata.BedrockToJavaBlocks {
	return must(Loader().BedrockToJavaBlocks())
}
func BedrockToJavaChunk() *conversiondata.BedrockToJavaChunk {
	return must(Loader().BedrockToJavaChunk())
}
func BedrockToJavaItems() *conversiondata.BedrockToJavaItems {
	return must(Loader().BedrockToJavaItems())
}
func Biomes() *biomes.Table                           { return must(Loader().Biomes()) }
func Entities() *entities.Table                       { return must(Loader().Entities()) }
func Items() *items.Table                             { return must(Loader().Items()) }
func Java2BedrockBlockCvt() *blockconv.BlockConverter { return must(Loader().Java2BedrockBlockCvt()) }
func JavaToBedrockChunk() *conversiondata.JavaToBedrockChunk {
	return must(Loader().JavaToBedrockChunk())
}
func JavaToBedrockItems() *conversiondata.JavaToBedrockItems {
	return must(Loader().JavaToBedrockItems())
}
func BannerPatterns() *bannerpatterns.Table { return must(Loader().BannerPatterns()) }
func Schema() blockconv.Schema              { return must(Loader().Schema()) }
func Structure() *conversiondata.Structure  { return must(Loader().Structure()) }

func BedrockToJavaBlockEntities() *conversiondata.BedrockToJavaBlockEntities {
	return must(Loader().BedrockToJavaBlockEntities())
}
