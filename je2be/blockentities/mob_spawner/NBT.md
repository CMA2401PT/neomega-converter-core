# Java 刷怪笼 → Bedrock MobSpawner

Java 和 Bedrock 的计时字段同名，实体标识的位置不同。

## 源字段（Java）

| 字段 | 转换 |
|---|---|
| `Delay`、`MinSpawnDelay`、`MaxSpawnDelay`、`SpawnCount`、`MaxNearbyEntities`、`RequiredPlayerRange`、`SpawnRange` | 同名 Short |
| `SpawnData.entity.id` | `EntityIdentifier`，使用实体表中的 Bedrock 异名，未登记异名也保留实体名 |

## 降级

计时字段不是整数时跳过；`SpawnData` 缺失时只写可读取的计时字段。
`SpawnPotentials`、`SpawnData.entity` 的其余 NBT（装备、属性等）不转换，刷怪笼会
生成同类但无额外数据的实体。
