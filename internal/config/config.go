package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

type Auth struct{ User, Password, KeyPath, Passphrase string }
type Target struct {
	Address string
	Auth    Auth
}
type Job struct {
	TemplateID                          int64
	Name, Script, ScriptDir, RemoteBase string
	Files                               []string
	Targets                             []Target
	Concurrency, MaxConcurrency         int
	ConnectTimeout, ExecuteTimeout      time.Duration
	Verify                              bool
}

func ParseTargets(text string) ([]Target, error) {
	var out []Target
	seen := map[string]bool{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		host := line
		port := "22"
		if net.ParseIP(line) == nil {
			var err error
			host, port, err = net.SplitHostPort(line)
			if err != nil {
				return nil, fmt.Errorf("第 %d 行：请输入 IP 或 IP:PORT（IPv6 端口使用 [IP]:PORT）", i+1)
			}
		}
		ip := net.ParseIP(host)
		n, err := strconv.Atoi(port)
		if ip == nil || err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("第 %d 行：IP 或端口无效", i+1)
		}
		address := net.JoinHostPort(ip.String(), strconv.Itoa(n))
		if seen[address] {
			return nil, fmt.Errorf("重复目标：%s", address)
		}
		seen[address] = true
		out = append(out, Target{Address: address})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("请至少输入一台服务器")
	}
	return out, nil
}
