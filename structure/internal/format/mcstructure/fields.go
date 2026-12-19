package mcstructure

import (
	"fmt"

	"neomega-converter-core/structure/internal/stream"
	rawnbt "neomega-nbt"
	goencode "neomega-nbt/encoder-go-object"
	nbt "neomega-nbt/presets/v1"
)

// layerStreams 接收 block_indices 的两层数组，每层一个 stream.Numbers。
type layerStreams struct {
	dir     string
	current *stream.Numbers
	layers  []*stream.Numbers
}

// GetReceiver 接管外层列表，每层交给子接收器读取。
func (l *layerStreams) GetReceiver(t rawnbt.HighLevelValueType) (goencode.ValueReceiver, error) {
	if !t.IsList() {
		return goencode.ValueReceiver{}, fmt.Errorf("mcstructure: block_indices: expected list, got %s", t)
	}
	return goencode.ValueReceiver{ListConstructor: l}, nil
}
func (l *layerStreams) HasFlag(rawnbt.Flag) bool { return false }

// GetReusableElementPointer 为整个层列表提供复用的数值接收器。
func (l *layerStreams) GetReusableElementPointer(rawnbt.HighLevelValueType, int, bool) (any, error) {
	l.current = &stream.Numbers{Dir: l.dir}
	return l.current, nil
}

// OnNextElement 保存刚写完的一层；current 会被重置给下一层用。
func (l *layerStreams) OnNextElement() error {
	saved := *l.current
	l.layers = append(l.layers, &saved)
	*l.current = stream.Numbers{Dir: l.dir}
	return nil
}
func (l *layerStreams) OnListFinish() error { l.layers = append(l.layers, l.current); return nil }
func (l *layerStreams) NonTypedEmptyList() error {
	return fmt.Errorf("mcstructure: missing block_indices")
}
func (l *layerStreams) TypedEmptyList(rawnbt.HighLevelValueType) error { return l.NonTypedEmptyList() }

// Close 释放没有正常收尾的临时文件。
func (l *layerStreams) Close() {
	for _, layer := range l.layers {
		layer.Close()
	}
	if l.current != nil {
		l.current.Close()
	}
}

// bedrockPaletteEntry 是基岩调色板条目：方块名、状态和条目版本。
type bedrockPaletteEntry struct {
	Name    string         `nbt:"name"`
	States  map[string]any `nbt:"states"`
	Version int32          `nbt:"version"`
}

// blockPositionData 是按体积索引排列的方块实体数据。
type blockPositionData struct {
	Entity nbt.Compound `nbt:"block_entity_data"`
}

// nativeStructure 是 .mcstructure 的根标签；双层方块、条目版本和实体都保留原样。
type nativeStructure struct {
	Format    int32    `nbt:"format_version"`
	Origin    [3]int32 `nbt:"structure_world_origin"`
	Size      [3]int32 `nbt:"size"`
	Structure struct {
		Indices  layerStreams   `nbt:"block_indices"`
		Entities []nbt.Compound `nbt:"entities"`
		Palette  struct {
			Default struct {
				Blocks    []bedrockPaletteEntry        `nbt:"block_palette"`
				Positions map[string]blockPositionData `nbt:"block_position_data"`
			} `nbt:"default"`
		} `nbt:"palette"`
	} `nbt:"structure"`
}
