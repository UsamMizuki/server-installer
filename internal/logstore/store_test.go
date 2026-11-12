package logstore

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBoundedTailAndFullDiskOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.log")
	s := New(path)
	var expected strings.Builder
	for i := 0; i < 500; i++ {
		text := strings.Repeat("中文日志0123456789\n", 100)
		expected.WriteString(text)
		if _, err := s.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != expected.String() {
		t.Fatal("full output lost")
	}
	tail := s.Tail(24 * 1024)
	if len(tail) > 24*1024 || !strings.HasSuffix(expected.String(), tail) || s.Size() != int64(expected.Len()) {
		t.Fatal("tail is not bounded or ordered")
	}
	if len(TailLines(tail, 10)) >= len(tail) {
		t.Fatal("line limit not applied")
	}
}
func TestRingAcrossWrites(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "ring.log"))
	defer s.Close()
	var all []byte
	for _, n := range []int{10, 50000, 30000, 100000, 1, 12000} {
		p := bytes.Repeat([]byte{byte(n%127 + 1)}, n)
		all = append(all, p...)
		s.Write(p)
	}
	if got := s.Tail(TailCapacity); got != string(all[len(all)-TailCapacity:]) {
		t.Fatal("ring order corrupted")
	}
}

var benchmarkSink string

func BenchmarkLegacyStringAppend(b *testing.B) {
	chunk := strings.Repeat("log-line 0123456789\n", 3600)[:64*1024]
	b.ReportAllocs()
	b.SetBytes(8 * 1024 * 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		text := ""
		for j := 0; j < 128; j++ {
			text += chunk
		}
		benchmarkSink = text
	}
}
func BenchmarkSpoolBoundedTail(b *testing.B) {
	chunk := []byte(strings.Repeat("log-line 0123456789\n", 3600)[:64*1024])
	dir := b.TempDir()
	b.ReportAllocs()
	b.SetBytes(8 * 1024 * 1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s := New(filepath.Join(dir, "bench.log"))
		for j := 0; j < 128; j++ {
			if _, err := s.Write(chunk); err != nil {
				b.Fatal(err)
			}
		}
		benchmarkSink = s.Tail(24 * 1024)
		s.Close()
	}
}
