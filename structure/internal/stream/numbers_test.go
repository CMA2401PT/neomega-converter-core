package stream

import (
	"os"
	"testing"
)

func TestStreamingSequenceDoesNotRetainArray(t *testing.T) {
	s := &Numbers{Dir: t.TempDir(), Varints: true}
	total := 64 * 1024 * 64
	calls := 0
	handled, err := s.ConsumeByteArray(total, func(buffer []byte) error { calls++; clear(buffer); return nil })
	if err != nil || !handled || calls != 64 || s.Count != int64(total) {
		t.Fatal(handled, err, calls, s.Count)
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
