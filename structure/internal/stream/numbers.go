package stream

import (
	"encoding/binary"
	"fmt"
	"io"

	rawnbt "neomega-nbt"
	goencode "neomega-nbt/encoder-go-object"
)

// Numbers 在 NBT 接收端合并连续重复值，只把游程写进临时文件。
// 元数据可出现在数组之后，因此读取数组时不能假定尺寸或调色板已经可用。
type Numbers struct {
	Dir     string
	temp    *Records
	number  streamNumber
	value   uint64
	run     uint64
	Count   int64
	Varints bool
	partial uint32
	shift   uint
}

// streamNumber 是数组元素的接收器：每个元素推进一个计数为 1 的游程。
type streamNumber struct{ stream *Numbers }

func (v *streamNumber) GetReceiver(rawnbt.HighLevelValueType) (goencode.ValueReceiver, error) {
	return goencode.ValueReceiver{TrivialValReceiver: func(_ any, n int64) error { return v.stream.push(uint64(n), 1) }}, nil
}

func (s *Numbers) GetReceiver(t rawnbt.HighLevelValueType) (goencode.ValueReceiver, error) {
	if t.IsList() {
		return goencode.ValueReceiver{ListConstructor: &numberList{Numbers: s}}, nil
	}
	return goencode.ValueReceiver{ArrayConstructor: s}, nil
}

func (s *Numbers) start() error {
	temp, err := NewRecords(s.Dir, "numbers-*")
	if err != nil {
		return err
	}
	s.temp = temp
	s.number.stream = s
	return nil
}

func (s *Numbers) GetReusableElementPointer(rawnbt.HighLevelValueType, int) (any, error) {
	if err := s.start(); err != nil {
		return nil, err
	}
	return &s.number, nil
}
func (s *Numbers) OnNextElement() error     { return nil }
func (s *Numbers) HasFlag(rawnbt.Flag) bool { return false }
func (s *Numbers) EmptyArray(t rawnbt.HighLevelValueType) error {
	if err := s.start(); err != nil {
		return err
	}
	return s.finish()
}
func (s *Numbers) OnArrayFinish() error { return s.finish() }

// ConsumeByteArray 直接复用一块读缓冲，绕过每字节的 NBT 事件和反射。
// 返回 true 表示接收器已接管这块数据，上层不必再走元素接收路径。
func (s *Numbers) ConsumeByteArray(length int, read func([]byte) error) (bool, error) {
	if err := s.start(); err != nil {
		return true, err
	}
	var buffer [64 * 1024]byte
	for remaining := length; remaining > 0; {
		batch := buffer[:min(remaining, len(buffer))]
		if err := read(batch); err != nil {
			return true, err
		}
		for index := 0; index < len(batch); {
			b := batch[index]
			if !s.Varints || (s.shift == 0 && b < 128) {
				// 非 varint 数据，或者单字节值：整段相同字节合并成一个游程。
				end := index + 1
				for end < len(batch) && batch[end] == b {
					end++
				}
				if err := s.push(uint64(b), uint64(end-index)); err != nil {
					return true, err
				}
				index = end
				continue
			}
			index++
			// 调色板索引是 32 位 varint，最多 5 字节；非负 int32 的第 5 字节最多为 7。
			if s.shift == 28 && b > 7 {
				return true, fmt.Errorf("schem: invalid palette varint")
			}
			s.partial |= uint32(b&127) << s.shift
			if b&128 != 0 {
				s.shift += 7
				continue
			}
			if err := s.push(uint64(s.partial), 1); err != nil {
				return true, err
			}
			s.partial, s.shift = 0, 0
		}

		remaining -= len(batch)
	}
	if s.shift != 0 {
		return true, fmt.Errorf("schem: truncated palette varint")
	}
	return true, s.finish()
}

// push 把 count 个相同值并入当前游程，值变化时先写出上一个游程。
func (s *Numbers) push(value, count uint64) error {
	s.Count += int64(count)
	if s.run != 0 && s.value != value {
		if err := s.flush(); err != nil {
			return err
		}
	}
	s.value = value
	s.run += count
	return nil
}

func (s *Numbers) flush() error {
	if s.run == 0 {
		return nil
	}
	var data [20]byte
	n := binary.PutUvarint(data[:], s.value)
	n += binary.PutUvarint(data[n:], s.run)
	_, err := s.temp.Writer.Write(data[:n])
	s.run = 0
	return err
}

// finish 写出最后一个游程并完成压缩；之后可以 Open 读取。
func (s *Numbers) finish() error {
	if err := s.flush(); err != nil {
		return err
	}
	return s.temp.Finish()
}

// Close 释放没有正常收尾的临时文件。
func (s *Numbers) Close() error {
	if s.temp == nil {
		return nil
	}
	return s.temp.Close()
}

// numberList 是 Numbers 的 List 形式；元素逐个交给 streamNumber。
type numberList struct{ *Numbers }

func (s *numberList) GetReusableElementPointer(t rawnbt.HighLevelValueType, length int, _ bool) (any, error) {
	return s.Numbers.GetReusableElementPointer(t, length)
}
func (s *numberList) NonTypedEmptyList() error                         { return s.EmptyArray(rawnbt.TrivialInt) }
func (s *numberList) TypedEmptyList(t rawnbt.HighLevelValueType) error { return s.EmptyArray(t) }
func (s *numberList) OnListFinish() error                              { return s.finish() }

// Runs 每次只解出一个游程，消费方可以整段跳过空气。
type Runs struct {
	*RecordReader
	Value, Remaining uint64
}

// Open 从第一个游程开始回读。字段缺失与显式空数组分别处理。
func (s *Numbers) Open() (*Runs, error) {
	if s.temp == nil {
		return nil, fmt.Errorf("structure: missing numeric array")
	}
	r, err := s.temp.Reader()
	if err != nil {
		return nil, err
	}
	return &Runs{RecordReader: r}, nil
}

// Present 表示源文件包含这个数组，即使它的长度为零。
func (s *Numbers) Present() bool { return s.temp != nil }

// Next 换到下一个游程。读完整个文件时返回 io.EOF。
func (r *Runs) Next() error {
	value, err := binary.ReadUvarint(r.Reader)
	if err != nil {
		return err
	}
	count, err := binary.ReadUvarint(r.Reader)
	if err != nil {
		return err
	}
	r.Value, r.Remaining = value, count
	return nil
}

// One 解出下一个值，游程用尽时自动换到下一条。
func (r *Runs) One() (uint64, error) {
	if r.Remaining == 0 {
		if err := r.Next(); err != nil {
			return 0, err
		}
	}
	r.Remaining--
	return r.Value, nil
}

// EachRun 不展开重复值，让空间重排以游程为单位工作。
func (s *Numbers) EachRun(visit func(value, count uint64) error) error {
	r, err := s.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	for {
		if err := r.Next(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		if err := visit(r.Value, r.Remaining); err != nil {
			return err
		}
	}
}
