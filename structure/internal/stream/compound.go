package stream

import (
	"fmt"
	"reflect"
	"strings"

	rawnbt "neomega-nbt"
	goencode "neomega-nbt/encoder-go-object"
)

// Fields 将 NBT 标签直接绑定到目标字段或流式接收器。未绑定的标签逐段丢弃。
type Fields map[string]any

// Bind 根据结构体的 nbt 标签绑定字段地址，保留调用方事先安放的数组接收器。
// 遇到嵌套或版本特有的布局，调用方可以单独替换相应标签的绑定。
func Bind(target any) Fields {
	value := reflect.ValueOf(target).Elem()
	typ := value.Type()
	fields := make(Fields, typ.NumField())
	for i := range typ.NumField() {
		field := typ.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("nbt"), ",")
		if name == "" {
			name = field.Name
		}
		if field.IsExported() && name != "-" {
			v := value.Field(i)
			// 字节数组的批量读取直接识别字段接收器，需要传入接收器本身。
			if v.Kind() == reflect.Pointer {
				fields[name] = v.Interface()
			} else {
				fields[name] = v.Addr().Interface()
			}
		}
	}
	return fields
}

func (f Fields) GetReciver(t rawnbt.HighLevelValueType) (goencode.ValueReciver, error) {
	if t != rawnbt.ComplexCompound {
		return goencode.ValueReciver{}, fmt.Errorf("structure: expected compound, got %v", t)
	}
	return goencode.ValueReciver{CompoundConstructor: f}, nil
}
func (Fields) OnResetCompound() error  { return nil }
func (Fields) OnNextElement() error    { return nil }
func (Fields) OnCompoundFinish() error { return nil }
func (f Fields) GetTagPointer(tag string, _ rawnbt.HighLevelValueType) (any, error) {
	if ptr, ok := f[tag]; ok {
		return ptr, nil
	}
	return &discarded, nil
}
