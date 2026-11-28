package stream

import (
	"bytes"
	"encoding/binary"
	"io"
	nbt "neomega-nbt/presets/v1"
	"os"
	"testing"
)

// 用零字节生成体积数据，同时统计转换器实际向流请求载荷的次数。
type zeroPayload struct{ reads int }

func (p *zeroPayload) Read(buf []byte) (int, error) {
	p.reads++
	clear(buf)
	return len(buf), nil
}

func TestStreamingSequenceDoesNotRetainArray(t *testing.T) {
	s := &Numbers{Dir: t.TempDir(), Varints: true}
	defer s.Close()
	const total = 4 << 20
	// 大端 Compound 的 x 字段为 4 MiB ByteArray；最后一个零是 Compound 的结束标签。
	header := binary.BigEndian.AppendUint32([]byte{10, 0, 0, 7, 0, 1, 'x'}, total)
	payload := &zeroPayload{}
	input := io.MultiReader(bytes.NewReader(header), io.LimitReader(payload, total), bytes.NewReader([]byte{0}))
	fields := struct {
		X *Numbers `nbt:"x"`
	}{X: s}
	err := nbt.DecodeFromNBT(input, &fields, nbt.OptDecodeFromNBT{Encoding: nbt.EncodingBigEndian})
	if err != nil || payload.reads != 64 || s.Count != int64(total) {
		t.Fatal(payload.reads, s.Count, err)
	}
	info, err := os.Stat(s.temp.path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() > 100 {
		t.Fatalf("single run expanded to %d bytes", info.Size())
	}
	runs := 0
	if err = s.EachRun(func(value, count uint64) error {
		runs++
		if value != 0 || count != uint64(total) {
			t.Fatal(value, count)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if runs != 1 {
		t.Fatal(runs)
	}
}
