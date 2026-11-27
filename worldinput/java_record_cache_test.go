package worldinput

import (
	"testing"

	"celler"
	"celler/java/region"
)

func TestJavaRecordCacheBudget(t *testing.T) {
	cache := newJavaRecordCache(300)
	a, b, c := celler.ChunkPos{X: 1}, celler.ChunkPos{X: 2}, celler.ChunkPos{X: 3}
	cache.put(a, JavaRecords{})
	cache.put(b, JavaRecords{})
	cache.get(a)
	cache.put(c, JavaRecords{})
	if _, ok := cache.get(b); ok {
		t.Fatal("最久未访问的空记录仍在缓存里")
	}
	if _, ok := cache.get(a); !ok {
		t.Fatal("最近访问的记录被淘汰")
	}
	// 两部分分别可以放入预算，合起来超过预算。替换后必须移除旧值。
	record := &region.Record{Data: make([]byte, 100)}
	cache.put(a, JavaRecords{record, record})
	if _, ok := cache.get(a); ok {
		t.Fatal("超过预算的替换保留了条目")
	}
	if _, ok := cache.get(c); !ok {
		t.Fatal("超过预算的单条记录挤掉了其他坐标")
	}
}
