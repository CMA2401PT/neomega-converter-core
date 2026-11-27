package structure

import (
	"neomega-converter-core/conversiondata"
	"neomega-converter-core/structure/internal/format/litematic"
	"neomega-converter-core/structure/internal/format/mcstructure"
	"neomega-converter-core/structure/internal/format/mcworld"
	"neomega-converter-core/structure/internal/format/schem"
	"neomega-converter-core/structure/internal/format/schematic"
	"neomega-converter-core/structure/internal/format/template"
	"neomega-converter-core/structure/internal/stream"
	"neomega-converter-core/structure/internal/world"
	"neomega-converter-core/structure/internal/world/java"
)

// conversion 只携带一次转换所需的输入和发布前的工作目录。
type conversion struct {
	source    stream.Source
	dest      world.Destination
	resources *conversiondata.Structure
}

// format 将扩展名与目标版本、实际转换入口绑定。
type format struct {
	edition Edition
	convert func(conversion) (int, error)
}

var formats = map[string]format{
	"schem":     javaFormat(schem.Decode),
	"litematic": javaFormat(litematic.Decode),
	"nbt":       javaFormat(template.Decode),
	"schematic": {Java, func(c conversion) (int, error) {
		return c.writeJava(func(src stream.Source, world *java.Builder) error {
			return schematic.Decode(src, world, c.resources.SchematicJava)
		})
	}},
	"mcstructure": {Bedrock, func(c conversion) (int, error) {
		return 0, mcstructure.Convert(c.source, c.dest, c.resources.Biomes)
	}},
	"mcworld": {Bedrock, func(c conversion) (int, error) {
		return 0, mcworld.Extract(c.source.Context, c.source.Path, c.dest.Directory, c.dest.Report)
	}},
}

type javaDecoder func(stream.Source, *java.Builder) error

// javaFormat 为只依赖源文件的 Java 格式选用共用的区块写出器。
func javaFormat(decode javaDecoder) format {
	return format{Java, func(c conversion) (int, error) { return c.writeJava(decode) }}
}

// writeJava 在整个解码和写出期间持有片区文件，错误和取消沿同一路径清理。
func (c conversion) writeJava(decode javaDecoder) (int, error) {
	world, err := java.NewBuilder(c.source.Context, c.source.TempDir)
	if err != nil {
		return 0, err
	}
	defer world.Close()
	if err := decode(c.source, world); err != nil {
		return 0, err
	}
	return world.Write(c.source.Context, c.dest)
}
