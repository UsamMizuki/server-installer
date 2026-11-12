package task_test

import (
	"context"
	"encoding/binary"
	"golang.org/x/crypto/ssh"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/task"
	"sync/atomic"
	"testing"
	"time"
)

type observedSFTP struct {
	ssh.Channel
	reads  *atomic.Int64
	buffer []byte
}

func (s *observedSFTP) Read(p []byte) (int, error) {
	n, err := s.Channel.Read(p)
	s.buffer = append(s.buffer, p[:n]...)
	for len(s.buffer) >= 5 {
		length := int(binary.BigEndian.Uint32(s.buffer[:4]))
		if len(s.buffer) < length+4 {
			break
		}
		if s.buffer[4] == 5 {
			s.reads.Add(1)
		}
		s.buffer = s.buffer[length+4:]
	}
	return n, err
}
func TestChecksumDoesNotDownloadUploadedFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(`C:\Program Files\Git\bin\bash.exe`); err != nil {
			t.Skip("Git bash not installed")
		}
	}
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.Mkdir(home, 0700); err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int64
	address, _ := sshServerWithReadCounter(t, &reads, filepath.ToSlash(home))
	script := filepath.Join(root, "verify.sh")
	if err := os.WriteFile(script, []byte("echo passed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "附件 ' file.bin")
	payload := make([]byte, 2*1024*1024)
	for i := range payload {
		payload[i] = byte(i % 251)
	}
	if err := os.WriteFile(file, payload, 0600); err != nil {
		t.Fatal(err)
	}
	executor := task.SSHExecutor{Hosts: &connection.Hosts{Path: filepath.Join(root, "known_hosts")}}
	code, err := executor.Execute(context.Background(), config.Job{Script: script, Files: []string{file}, RemoteBase: "attachments", Verify: true, ConnectTimeout: 3 * time.Second, ExecuteTimeout: 5 * time.Second}, config.Target{Address: address, Auth: config.Auth{User: "root", Password: "test-password"}}, func(task.Result) {}, io.Discard, io.Discard)
	if err != nil || code != 0 {
		t.Fatalf("%d %v", code, err)
	}
	if reads.Load() != 0 {
		t.Fatalf("verification downloaded data: %d SFTP READ requests", reads.Load())
	}
}
