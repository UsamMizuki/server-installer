package connection

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"net"
	"os"
	"server-installer/internal/config"
	"sync"
	"time"
)

type Confirm func(context.Context, string, string) bool
type Hosts struct {
	Path    string
	Confirm Confirm
	mu      sync.Mutex
}

func (h *Hosts) Callback(ctx context.Context) ssh.HostKeyCallback {
	return func(host string, addr net.Addr, key ssh.PublicKey) error {
		h.mu.Lock()
		defer h.mu.Unlock()
		f, err := os.OpenFile(h.Path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		f.Close()
		check, err := knownhosts.New(h.Path)
		if err != nil {
			return err
		}
		err = check(host, addr, key)
		if err == nil {
			return nil
		}
		var mismatch *knownhosts.KeyError
		if !errors.As(err, &mismatch) || len(mismatch.Want) > 0 {
			return fmt.Errorf("主机密钥不匹配，拒绝连接 %s: %w", host, err)
		}
		if h.Confirm != nil && !h.Confirm(ctx, host, ssh.FingerprintSHA256(key)) {
			return fmt.Errorf("未信任主机 %s", host)
		}
		f, err = os.OpenFile(h.Path, os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = fmt.Fprintln(f, knownhosts.Line([]string{knownhosts.Normalize(host)}, key))
		return err
	}
}

// Dialer is the extension point for a future SSH jump host.
type Dialer interface {
	DialContext(context.Context, string, string) (net.Conn, error)
}

func Dial(ctx context.Context, t config.Target, timeout time.Duration, hosts *Hosts, dialer Dialer) (*ssh.Client, error) {
	method, err := Auth(t.Auth)
	if err != nil {
		return nil, err
	}
	if dialer == nil {
		dialer = &net.Dialer{Timeout: timeout}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := dialer.DialContext(ctx, "tcp", t.Address)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	deadline, _ := ctx.Deadline()
	raw.SetDeadline(deadline)
	user := t.Auth.User
	if user == "" {
		user = "root"
	}
	c, ch, req, err := ssh.NewClientConn(raw, t.Address, &ssh.ClientConfig{User: user, Auth: []ssh.AuthMethod{method}, HostKeyCallback: hosts.Callback(ctx)})
	if !stop() || ctx.Err() != nil {
		raw.Close()
		return nil, ctx.Err()
	}
	if err != nil {
		raw.Close()
		return nil, err
	}
	raw.SetDeadline(time.Time{})
	return ssh.NewClient(c, ch, req), nil
}
