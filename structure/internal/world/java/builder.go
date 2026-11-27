package java

import (
	"context"
	"fmt"

	"neomega-blocks/ir"
	"neomega-converter-core/structure/internal/world"
)

// Builder 把 Java 调色板索引、方块实体和普通实体收集到同一个空间暂存文件。
type Builder struct {
	store   *world.Store
	palette []ir.IRBlock
	highY   int32
	spawn   [3]int32
}

// NewBuilder 创建沿 X 轴整理方块的暂存文件，默认世界上界是 320。
func NewBuilder(ctx context.Context, dir string) (*Builder, error) {
	store, err := world.New(ctx, dir, world.AlongX)
	if err != nil {
		return nil, err
	}
	return &Builder{store: store, highY: world.MaxY}, nil
}

// Close 在格式解码或世界写出结束后释放片区文件。
func (s *Builder) Close() error { return s.store.Close() }

// AddPalette 合并一个来源的调色板，返回其零号状态在世界调色板里的下标。
func (s *Builder) AddPalette(blocks ...ir.IRBlock) uint32 {
	base := uint32(len(s.palette))
	s.palette = append(s.palette, blocks...)
	return base
}

// Fit 根据整个结构的包围范围确定出生点，返回各区域统一使用的高度平移量。
func (s *Builder) Fit(minimum, maximum [3]int32) (int32, error) {
	offset, err := world.HeightOffset(minimum[1], maximum[1])
	if err != nil {
		return 0, err
	}
	minimum[1] += offset
	maximum[1] += offset
	s.spawn = world.SpawnPoint(minimum, maximum)
	return offset, nil
}

// Region 接收源文件中一个长方体内的方块。后铺区域的空气也覆盖之前的方块。
type Region struct {
	builder      *Builder
	origin, size [3]int32
	overlay      bool
}

// Region 开始放置一个区域。叠加区域同时清除其范围内原有的方块实体。
func (s *Builder) Region(origin, size [3]int32, overlay bool) Region {
	if overlay {
		s.store.ClearTiles(origin, size)
	}
	return Region{builder: s, origin: origin, size: size, overlay: overlay}
}

// Place 放置一个带局部坐标的模板方块。
func (r Region) Place(pos [3]int32, state uint32) error {
	keep, err := r.includes(state)
	if err != nil || !keep {
		return err
	}
	return r.appendRow(pos[0], pos[1], pos[2], 1, state)
}

// includes 检查调色板下标，并据区域的覆盖规则决定是否暂存空气。
func (r Region) includes(state uint32) (bool, error) {
	palette := r.builder.palette
	if uint64(state) >= uint64(len(palette)) || palette[state] == "" {
		return false, fmt.Errorf("structure: palette index %d", state)
	}
	return r.overlay || !world.IsAir(palette[state]), nil
}

// appendRow 将局部坐标移到世界坐标，同时保留写出扩展主世界所需的最高 section。
func (r Region) appendRow(x, y, z, length int32, state uint32) error {
	worldY := r.origin[1] + y
	s := r.builder
	s.highY = max(s.highY, (worldY>>4)*16+16)
	return s.store.Append(r.origin[0]+x, worldY, r.origin[2]+z, length, state)
}

// PlaceRun 将 Y-Z-X 扫描的一段方块按行拆开，不逐格计算除法与坐标。
// 整段空气可以一次跳过。后铺区域的空气需要保留，以覆盖之前的方块。
func (r Region) PlaceRun(index, count uint64, state uint32) error {
	keep, err := r.includes(state)
	if err != nil || !keep {
		return err
	}
	width, length := uint64(r.size[0]), uint64(r.size[2])
	for count > 0 {
		x := index % width
		row := index / width
		z := row % length
		y := row / length
		n := min(count, width-x)
		if err := r.appendRow(int32(x), int32(y), int32(z), int32(n), state); err != nil {
			return err
		}
		index += n
		count -= n
	}
	return nil
}
