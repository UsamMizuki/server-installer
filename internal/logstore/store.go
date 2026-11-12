// Package logstore keeps a bounded live tail while preserving full output on disk.
package logstore

import (
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

const TailCapacity = 64 * 1024

type Store struct {
	tailMu     sync.Mutex
	mu         sync.Mutex
	path       string
	file       *os.File
	ring       []byte
	next, size int
	total      atomic.Int64
	err        error
}

func New(path string) *Store { return &Store{path: path} }
func (s *Store) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return 0, s.err
	}
	if s.file == nil {
		var err error
		s.file, err = os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			s.err = err
			return 0, err
		}
	}
	n, err := s.file.Write(p)
	if err != nil {
		s.err = err
	}
	s.tailMu.Lock()
	defer s.tailMu.Unlock()
	s.total.Add(int64(n))
	if len(s.ring) == 0 {
		s.ring = make([]byte, TailCapacity)
	}
	data := p[:n]
	if len(data) >= TailCapacity {
		copy(s.ring, data[len(data)-TailCapacity:])
		s.next = 0
		s.size = TailCapacity
	} else {
		first := copy(s.ring[s.next:], data)
		copy(s.ring, data[first:])
		s.next = (s.next + len(data)) % TailCapacity
		s.size = min(TailCapacity, s.size+len(data))
	}
	return n, err
}
func (s *Store) Tail(limit int) string {
	s.tailMu.Lock()
	defer s.tailMu.Unlock()
	n := min(s.size, max(0, limit))
	if n == 0 {
		return ""
	}
	start := (s.next - n + TailCapacity) % TailCapacity
	out := make([]byte, n)
	first := copy(out, s.ring[start:min(TailCapacity, start+n)])
	copy(out[first:], s.ring[:n-first])
	for len(out) > 0 && !utf8.RuneStart(out[0]) {
		out = out[1:]
	}
	return strings.ToValidUTF8(string(out), "�")
}
func (s *Store) Size() int64 { return s.total.Load() }
func (s *Store) Err() error  { s.mu.Lock(); defer s.mu.Unlock(); return s.err }
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}
func (s *Store) Path() string { return s.path }
func TailLines(text string, lines int) string {
	if lines < 1 {
		return ""
	}
	end := len(text)
	if end > 0 && text[end-1] == '\n' {
		end--
	}
	for n := 0; n < lines; n++ {
		i := strings.LastIndexByte(text[:end], '\n')
		if i < 0 {
			return text
		}
		if n == lines-1 {
			return text[i+1:]
		}
		end = i
	}
	return text
}
