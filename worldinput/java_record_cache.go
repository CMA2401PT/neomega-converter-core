package worldinput

import (
	"container/list"

	"celler"
)

// cachedJavaRecord 保留实际计费大小，替换条目时归还原预算。
type cachedJavaRecord struct {
	pos    celler.ChunkPos
	record JavaRecords
	size   int
}

// javaRecordCache 由读取协程独占。预算同时覆盖地形和实体的压缩字节。
type javaRecordCache struct {
	limit, size int
	order       *list.List
	items       map[celler.ChunkPos]*list.Element
}

// newJavaRecordCache 为独立来源分配预算，避免不同会话共用淘汰状态。
func newJavaRecordCache(limit int) *javaRecordCache {
	return &javaRecordCache{
		limit: limit,
		order: list.New(),
		items: map[celler.ChunkPos]*list.Element{},
	}
}

// get 将命中项移到队首，使经常读取的数据优先保留。
func (c *javaRecordCache) get(pos celler.ChunkPos) (JavaRecords, bool) {
	if e, ok := c.items[pos]; ok {
		c.order.MoveToFront(e)
		return e.Value.(cachedJavaRecord).record, true
	}
	return JavaRecords{}, false
}

// put 计入条目开销后淘汰冷数据，超大单项直接交由调用方使用。
func (c *javaRecordCache) put(pos celler.ChunkPos, record JavaRecords) {
	// 没有地形和实体的坐标也占索引空间，每个坐标另计固定开销。
	size := 128
	for _, part := range record {
		if part != nil {
			size += len(part.Data)
		}
	}
	if old, ok := c.items[pos]; ok {
		c.size -= old.Value.(cachedJavaRecord).size
		c.order.Remove(old)
		delete(c.items, pos)
	}
	if size > c.limit {
		return
	}
	for c.size+size > c.limit {
		e := c.order.Back()
		item := e.Value.(cachedJavaRecord)
		c.size -= item.size
		delete(c.items, item.pos)
		c.order.Remove(e)
	}
	c.items[pos] = c.order.PushFront(cachedJavaRecord{
		pos:    pos,
		record: record,
		size:   size,
	})
	c.size += size
}
