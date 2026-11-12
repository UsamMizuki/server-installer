package task_test

import (
	"os"
	"path/filepath"
	"runtime"
	"server-installer/internal/check"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"strings"
	"testing"
	"time"
)

func TestCheckRealSSHCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(`C:\Program Files\Git\bin\bash.exe`); err != nil {
			t.Skip("Git bash not installed")
		}
	}
	address, _ := sshServer(t)
	hosts := &connection.Hosts{Path: filepath.Join(t.TempDir(), "known_hosts")}
	var runner check.Runner
	defer runner.Cancel()
	command := check.Command{Name: "退出码检查", Body: "printf 'check-out\\n'; printf 'check-err\\n' >&2; exit 9", TimeoutSeconds: 5}
	if err := runner.Start([]config.Target{{Address: address, Auth: config.Auth{User: "root", Password: "test-password"}}}, command, 1, check.SSH(hosts, 3*time.Second)); err != nil {
		t.Fatal(err)
	}
	select {
	case <-runner.Done():
	case <-time.After(8 * time.Second):
		t.Fatal("SSH check did not complete")
	}
	r := runner.Snapshot()[0]
	if r.ExitCode != 9 || r.State != "失败" || !strings.Contains(r.Output, "check-out") || !strings.Contains(r.Output, "check-err") {
		t.Fatalf("unexpected SSH result: %+v", r)
	}
}
