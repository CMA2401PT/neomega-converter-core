# 生成转换用的映射表

应用用版本锁选择 Java 和 Bedrock 版本。每个主题有自己的上游输入和输出文件。生成物同时保存两侧版本、上游提交和该主题实际读取的文件。应用可以随程序分发所需的表，也可以从外部目录加载。

| 主题 | 上游输入及生成规则 | 输出和用途 |
| --- | --- | --- |
| [items](items) | Geyser 的 `items.json` 提供双向物品对应关系。用同一 Java 版本的方块属性域核对块物品名。版本补充文件给出附魔和药水编号、旧物品名，生成器根据收录的唱片展开旧名。 | `items.json.gz` 用于背包、掉落物和容器物品。 |
| [biomes](biomes) | Geyser 给出 Java 群系与 Bedrock 编号，pmmp 的 `biome_id_map.json` 给出 Bedrock 名字。同一编号有多个 Java 候选时优先选同名者，反向表保留每个 Java 候选。 | `biomes.json.gz` 用于区块群系和超平坦世界设置。 |
| [patterns](patterns) | 从 pmmp 的 `banner_patterns.json` 取旗帜代码。两个方向分别保留上游条目，用版本补充文件填入缺项。 | `patterns.json.gz` 用于旗帜方块实体。 |
| [entities](entities) | 从 pmmp 的 `entity_id_map.json` 取已知实体名。版本补充文件给出两侧异名、转换时略过的实体以及船材质的编号顺序。 | `entities.json.gz` 用于普通实体和刷怪笼。 |

## 选择版本

[示例版本锁](../examples/mappings.lock.json)列出上游仓库、提交和输入文件的 SHA-256。每个主题只取自己使用的文件。物品、实体和旗帜目录下的 `<Java版本>-<Bedrock版本>.json` 是项目手工维护的生成输入，来自原有转换规则。更换这三类表的版本时，需要核对规则，并在对应主题目录为新的版本组合提供补充文件。药水、附魔、船材质按数组下标编码，调整顺序会改变编号。

## 随存档应用分发

同时需要方块表和非方块映射的程序可以在构建时调用 [world_tables.py](world_tables.py) 的 `generate`。调用方传入自己的版本、所需能力和输出目录。例如，绘图程序用 `bedrock-to-java-blocks` 读取方块，用 `structure` 导入结构；整图转换程序按方向选择 `bedrock-to-java-chunk` 或 `java-to-bedrock-chunk`。相同的输入只生成一次。输出目录中的转换表可直接交给 `conversiondata.NewLoader`，返回的方块目录可继续用于同版本的模型烘焙。

## 生成并使用

在本模块目录执行以下命令可生成示例的群系表，并查询 Bedrock 编号 1 对应的 Java 群系。需要 Go、Python 3.9 或以上版本以及 curl。生成物品或整套方块资源还需要 uv 和同级的 neomega-blocks 仓库。

```sh
cd examples/biomes
go generate
go run .
```

另外三个独立示例在 [items](../examples/items/main.go)、[patterns](../examples/patterns/main.go) 和 [entities](../examples/entities/main.go)，运行方式相同。示例中的 `Open` 接收单个文件的字节。应用自己构造记录时，可以直接传给同包的 `New`。

应用有自己的版本锁时，从本模块目录直接调用生成器。省略 `--topic` 会生成四个文件；重复传入该选项可以只生成选中的几种。

```sh
python3 resourcegen/generate.py --lock examples/mappings.lock.json \
    --topic patterns --topic entities --out /tmp/conversion-mappings
```

本地有上游检出时，可用 `--source-dir` 指向含 `GeyserMC/mappings/` 和 `pmmp/BedrockData/` 的目录。生成器同样按版本锁核对输入。物品表默认按锁中的 Java 版本生成方块属性域；已有该版本的属性域时，可用 `--schema` 指向 `java_block_schema.list`。

整根区块转换需要方块和非方块资源。[区块示例](../examples/convert-chunk/generate.py)展示应用如何分别选择两套数据，并通过 `conversiondata.NewLoader(files).BedrockToJavaChunk()` 装配。上游署名与许可原文见 [NOTICE.md](NOTICE.md)。
