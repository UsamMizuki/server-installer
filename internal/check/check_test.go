package check

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"server-installer/internal/config"
	"strings"
	"testing"
	"time"
)

func TestCommands(t *testing.T) {
	file := filepath.Join(t.TempDir(), "commands.json")
	c := Command{Name: "服务状态", Body: "printf 'test'\nprintf 'err' >&2", TimeoutSeconds: 30}
	if err := Save(file, "", c); err != nil {
		t.Fatal(err)
	}
	all, err := Load(file)
	if err != nil || len(all) != 1 || all[0].Body != c.Body {
		t.Fatal("command not persisted")
	}
	if err = Save(file, "", c); err == nil {
		t.Fatal("duplicate accepted")
	}
	c.Name = "更新名称"
	if err = Save(file, "服务状态", c); err != nil {
		t.Fatal(err)
	}
	if err = Delete(file, c.Name); err != nil {
		t.Fatal(err)
	}
	all, err = Load(file)
	if err != nil || len(all) != 0 {
		t.Fatal("delete failed")
	}
	if err = (Command{}).Validate(); err == nil {
		t.Fatal("invalid command accepted")
	}
}
func TestLiveOutputIsolationAndCancellation(t *testing.T) {
	var r Runner
	started := make(chan struct{})
	targets := []config.Target{{Address: "127.0.0.1:22", Auth: config.Auth{Password: "secret"}}, {Address: "127.0.0.2:22"}}
	execute := func(ctx context.Context, target config.Target, c Command, w io.Writer) (int, error) {
		if target.Address == targets[1].Address {
			panic("isolate")
		}
		fmt.Fprint(w, "live secret\n")
		close(started)
		<-ctx.Done()
		return -1, ctx.Err()
	}
	if err := r.Start(targets, Command{Name: "check", Body: "echo check", TimeoutSeconds: 30}, 2, execute); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("no live output")
	}
	live := r.Snapshot()
	if !strings.Contains(live[0].Output, "live") || strings.Contains(live[0].Output, "secret") {
		t.Fatal("output missing or password exposed")
	}
	if err := r.Start(targets, Command{Name: "x", Body: "x", TimeoutSeconds: 1}, 1, execute); err == nil {
		t.Fatal("overlapping check allowed")
	}
	r.Cancel()
	select {
	case <-r.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation stuck")
	}
	if r.Active() || r.Snapshot()[0].State != "已取消" {
		t.Fatal("invalid final state")
	}
}
func TestPerHostTimeoutAndExitCode(t *testing.T) {
	var r Runner
	if err := r.Start([]config.Target{{Address: "one"}, {Address: "two"}}, Command{Name: "x", Body: "x", TimeoutSeconds: 1}, 2, func(ctx context.Context, target config.Target, c Command, w io.Writer) (int, error) {
		if target.Address == "one" {
			return 7, fmt.Errorf("exit 7")
		}
		<-ctx.Done()
		return -1, ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-r.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("timeout failed")
	}
	all := r.Snapshot()
	if all[0].ExitCode != 7 || all[0].State != "失败" || all[1].State != "失败" {
		t.Fatalf("%+v", all)
	}
}
