package task_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/execution"
	"server-installer/internal/task"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Runs an actual SSH/SFTP protocol server over TCP and real local bash processes.
// It does not stand in for acceptance testing on a separate Linux host.
func sshServer(t *testing.T, home ...string) (string, ed25519.PrivateKey) {
	return sshServerWithReadCounter(t, nil, home...)
}
func sshServerWithReadCounter(t *testing.T, reads *atomic.Int64, home ...string) (string, ed25519.PrivateKey) {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if meta.User() == "root" && string(p) == "test-password" {
			return nil, nil
		}
		return nil, fmt.Errorf("denied")
	}, PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if string(key.Marshal()) == string(signer.PublicKey().Marshal()) {
			return nil, nil
		}
		return nil, fmt.Errorf("denied")
	}}
	cfg.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	var conns []net.Conn
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			raw, e := listener.Accept()
			if e != nil {
				return
			}
			mu.Lock()
			conns = append(conns, raw)
			mu.Unlock()
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer raw.Close()
				conn, chans, reqs, e := ssh.NewServerConn(raw, cfg)
				if e != nil {
					return
				}
				defer conn.Close()
				go ssh.DiscardRequests(reqs)
				for ch := range chans {
					if ch.ChannelType() != "session" {
						ch.Reject(ssh.UnknownChannelType, "session only")
						continue
					}
					channel, requests, e := ch.Accept()
					if e != nil {
						continue
					}
					wg.Add(1)
					go func() {
						defer wg.Done()
						defer channel.Close()
						for req := range requests {
							switch req.Type {
							case "subsystem":
								var p struct{ Name string }
								ssh.Unmarshal(req.Payload, &p)
								if p.Name != "sftp" {
									req.Reply(false, nil)
									continue
								}
								req.Reply(true, nil)
								var stream io.ReadWriteCloser = channel
								if reads != nil {
									stream = &observedSFTP{Channel: channel, reads: reads}
								}
								server, e := sftp.NewServer(stream)
								if e == nil {
									server.Serve()
									server.Close()
								}
								return
							case "exec":
								var p struct{ Command string }
								ssh.Unmarshal(req.Payload, &p)
								req.Reply(true, nil)
								bash := "bash"
								if runtime.GOOS == "windows" {
									bash = `C:\Program Files\Git\bin\bash.exe`
								}
								ctx, cancel := context.WithCancel(context.Background())
								defer cancel()
								go func() {
									for request := range requests {
										if request.Type == "signal" {
											cancel()
										}
										request.Reply(true, nil)
									}
									cancel()
								}()
								command := p.Command
								if len(home) > 0 {
									command = "export HOME=" + execution.Quote(home[0]) + "; " + command
								}
								cmd := exec.CommandContext(ctx, bash, "-c", command)
								if len(home) > 0 {
									cmd.Env = append(os.Environ(), "HOME="+home[0])
								}
								cmd.Stdout = channel
								cmd.Stderr = channel.Stderr()
								err := cmd.Run()
								code := 0
								if err != nil {
									code = 1
									if exit, ok := err.(*exec.ExitError); ok {
										code = exit.ExitCode()
									}
								}
								channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Code uint32 }{uint32(code)}))
								return
							default:
								req.Reply(false, nil)
							}
						}
					}()
				}
			}()
		}
	}()
	t.Cleanup(func() {
		listener.Close()
		<-done
		mu.Lock()
		for _, c := range conns {
			c.Close()
		}
		mu.Unlock()
		wg.Wait()
	})
	return listener.Addr().String(), private
}
func TestSSHAuthenticationAndTrust(t *testing.T) {
	address, private := sshServer(t)
	hosts := &connection.Hosts{Path: filepath.Join(t.TempDir(), "known_hosts")}
	target := config.Target{Address: address, Auth: config.Auth{User: "root", Password: "test-password"}}
	c, err := connection.Dial(context.Background(), target, 3*time.Second, hosts, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	data, err := os.ReadFile(hosts.Path)
	if err != nil || len(data) == 0 {
		t.Fatal("host key not saved")
	}
	target.Auth.Password = "wrong"
	if c, err = connection.Dial(context.Background(), target, 3*time.Second, hosts, nil); err == nil {
		c.Close()
		t.Fatal("wrong password accepted")
	}
	block, err := ssh.MarshalPrivateKey(private, "test")
	if err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(t.TempDir(), "id_ed25519")
	if err = os.WriteFile(keyPath, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}
	target.Auth = config.Auth{User: "root", KeyPath: keyPath}
	if c, err = connection.Dial(context.Background(), target, 3*time.Second, hosts, nil); err != nil {
		t.Fatal(err)
	} else {
		c.Close()
	}
	other, _ := sshServer(t)
	target.Address = other
	target.Auth = config.Auth{User: "root", Password: "test-password"}
	// Trust a different key under the same address; this must reject replacement.
	signer, _ := ssh.NewSignerFromKey(private)
	fake := knownhosts.Line([]string{knownhosts.Normalize(other)}, signer.PublicKey()) + "\n"
	if err = os.WriteFile(hosts.Path, []byte(fake), 0600); err != nil {
		t.Fatal(err)
	}
	if c, err = connection.Dial(context.Background(), target, 3*time.Second, hosts, nil); err == nil {
		c.Close()
		t.Fatal("changed host key accepted")
	}
}
func TestRealSSHScriptAndSFTP(t *testing.T) {
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(`C:\Program Files\Git\bin\bash.exe`); err != nil {
			t.Skip("Git bash not installed")
		}
	}
	root := t.TempDir()
	loginHome := filepath.ToSlash(filepath.Join(root, "login-home"))
	if err := os.MkdirAll(loginHome, 0700); err != nil {
		t.Fatal(err)
	}
	address, _ := sshServer(t, loginHome)
	base := filepath.ToSlash(filepath.Join(loginHome, "目录 ' with spaces"))

	script := filepath.Join(root, "安装 ' 测试.sh")
	attachment := filepath.Join(root, "配置 ' file.txt")
	if err := os.WriteFile(attachment, []byte("真实传输\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source := "#!/bin/bash\nprintf 'out\\n'\nprintf 'err\\n' >&2\ncat -- " + execution.Quote(filepath.ToSlash(filepath.Join(base, filepath.Base(attachment)))) + "\nexit 7\n"
	if err := os.WriteFile(script, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	j := config.Job{Script: script, Files: []string{attachment}, RemoteBase: filepath.Base(base), ConnectTimeout: 3 * time.Second, ExecuteTimeout: 3 * time.Second, Verify: true}
	target := config.Target{Address: address, Auth: config.Auth{User: "root", Password: "test-password"}}
	executor := &task.SSHExecutor{Hosts: &connection.Hosts{Path: filepath.Join(root, "known_hosts")}}
	var out, stderr strings.Builder
	var uploaded int64
	code, err := executor.Execute(context.Background(), j, target, func(r task.Result) {
		if r.Uploaded > uploaded {
			uploaded = r.Uploaded
		}
	}, &out, &stderr)
	if code != 7 || err == nil || !strings.Contains(out.String(), "真实传输") || !strings.Contains(stderr.String(), "err") {
		t.Fatalf("code=%d err=%v out=%s stderr=%s", code, err, out.String(), stderr.String())
	}
	if uploaded == 0 {
		t.Fatal("missing upload progress")
	}
	entries, err := os.ReadDir(base)
	if err != nil || len(entries) != 1 {
		t.Fatalf("attachments: %v %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(loginHome, filepath.Base(script))); err != nil {
		t.Fatal("script not in login home:", err)
	}
	homeFiles, _ := os.ReadDir(loginHome)
	if len(homeFiles) != 2 {
		t.Fatal("unexpected generated directories", homeFiles)
	}
	// Scripts must execute without any attachment, overwriting the prior script.
	j.Files = nil
	if err = os.WriteFile(script, []byte("printf 'standalone\\n'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	code, err = executor.Execute(context.Background(), j, target, func(task.Result) {}, io.Discard, io.Discard)
	if err != nil || code != 0 {
		t.Fatalf("standalone: %d %v", code, err)
	}
	// Custom directories control both upload and the script's working directory.
	for _, custom := range []string{"nested/run ' directory", ""} {
		if custom == "" {
			if runtime.GOOS == "windows" {
				continue
			}
			custom = filepath.ToSlash(filepath.Join(root, "absolute run"))
		}
		j.ScriptDir = custom
		if err = os.WriteFile(script, []byte("printf 'custom-directory' > marker.txt\n"), 0600); err != nil {
			t.Fatal(err)
		}
		code, err = executor.Execute(context.Background(), j, target, func(task.Result) {}, io.Discard, io.Discard)
		if err != nil || code != 0 {
			t.Fatalf("custom directory: %d %v", code, err)
		}
		resolved := custom
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(loginHome, resolved)
		}
		for _, name := range []string{filepath.Base(script), "marker.txt"} {
			if _, err := os.Stat(filepath.Join(resolved, name)); err != nil {
				t.Fatalf("missing file in script directory: %s: %v", name, err)
			}
		}
	}
	j.ScriptDir = ""
	// Deadline must interrupt a running SSH session.
	j.ExecuteTimeout = 100 * time.Millisecond
	if err = os.WriteFile(script, []byte("exec sleep 5\n"), 0600); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = executor.Execute(context.Background(), j, target, func(task.Result) {}, io.Discard, io.Discard)
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("timeout: %v %s", err, time.Since(start))
	}
}
func TestEncryptedKeyParser(t *testing.T) {
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "test", []byte("passphrase"))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "id_ed25519")
	if err = os.WriteFile(p, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = connection.Auth(config.Auth{KeyPath: p, Passphrase: "passphrase"}); err != nil {
		t.Fatal(err)
	}
	if _, err = connection.Auth(config.Auth{KeyPath: p, Passphrase: "bad"}); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
}
