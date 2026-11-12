package connection

import (
	"context"
	"net"
	"path/filepath"
	"server-installer/internal/config"
	"testing"
	"time"
)

func TestHandshakeTimeout(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		c, e := listener.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 1024)
		for {
			if _, e = c.Read(buf); e != nil {
				return
			}
		}
	}()
	start := time.Now()
	c, err := Dial(context.Background(), config.Target{Address: listener.Addr().String(), Auth: config.Auth{User: "root"}}, 100*time.Millisecond, &Hosts{Path: filepath.Join(t.TempDir(), "known_hosts")}, nil)
	if c != nil {
		c.Close()
	}
	if err == nil || time.Since(start) > time.Second {
		t.Fatalf("handshake timeout: %v %s", err, time.Since(start))
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("connection not closed")
	}
}
