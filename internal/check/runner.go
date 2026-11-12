package check

import (
	"context"
	"fmt"
	"io"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/execution"
	"strings"
	"sync"
	"time"
)

type Result struct {
	Address, State, Output, Error string
	ExitCode                      int
}
type Execute func(context.Context, config.Target, Command, io.Writer) (int, error)
type Runner struct {
	mu      sync.Mutex
	results []Result
	targets []config.Target
	active  bool
	cancel  context.CancelFunc
	done    chan struct{}
}

func (r *Runner) Active() bool          { r.mu.Lock(); defer r.mu.Unlock(); return r.active }
func (r *Runner) Done() <-chan struct{} { r.mu.Lock(); defer r.mu.Unlock(); return r.done }
func (r *Runner) Cancel() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
}
func (r *Runner) Snapshot() []Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]Result(nil), r.results...)
	for i := range out {
		for _, s := range []string{r.targets[i].Auth.Password, r.targets[i].Auth.Passphrase} {
			if s != "" {
				out[i].Output = strings.ReplaceAll(out[i].Output, s, "[已隐藏]")
				out[i].Error = strings.ReplaceAll(out[i].Error, s, "[已隐藏]")
			}
		}
	}
	return out
}
func (r *Runner) Start(targets []config.Target, c Command, limit int, execute Execute) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("当前没有安装目标，请先启动一次安装任务")
	}
	if limit < 1 || limit > 128 {
		return fmt.Errorf("并发范围为 1 到 128")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active {
		return fmt.Errorf("Check 命令正在运行")
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.done = make(chan struct{})
	r.active = true
	r.targets = append([]config.Target(nil), targets...)
	r.results = make([]Result, len(targets))
	for i, t := range targets {
		r.results[i] = Result{Address: t.Address, State: "等待中", ExitCode: -1}
	}
	go func() {
		defer cancel()
		defer func() { r.mu.Lock(); r.active = false; close(r.done); r.mu.Unlock() }()
		jobs := make(chan int)
		var wg sync.WaitGroup
		for n := 0; n < min(limit, len(targets)); n++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					r.run(ctx, i, c, execute)
				}
			}()
		}
		for i := range targets {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
	}()
	return nil
}
func (r *Runner) run(ctx context.Context, index int, c Command, execute Execute) {
	var err error
	code := -1
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("命令执行异常")
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		v := &r.results[index]
		v.ExitCode = code
		v.State = "成功"
		if err != nil || code != 0 {
			v.State = "失败"
		}
		if err != nil {
			v.Error = err.Error()
		}
		if ctx.Err() != nil {
			v.State = "已取消"
			v.Error = "命令已取消"
		}
	}()
	if ctx.Err() != nil {
		err = ctx.Err()
		return
	}
	r.mu.Lock()
	r.results[index].State = "执行中"
	target := r.targets[index]
	r.mu.Unlock()
	hostCtx, cancel := context.WithTimeout(ctx, time.Duration(c.TimeoutSeconds)*time.Second)
	defer cancel()
	code, err = execute(hostCtx, target, c, writer{r, index})
	if hostCtx.Err() != nil {
		err = hostCtx.Err()
	}
}

type writer struct {
	runner *Runner
	index  int
}

func (w writer) Write(p []byte) (int, error) {
	w.runner.mu.Lock()
	defer w.runner.mu.Unlock()
	const limit = 64 * 1024
	old := w.runner.results[w.index].Output
	if len(p) >= limit {
		w.runner.results[w.index].Output = string(p[len(p)-limit:])
	} else {
		if len(old)+len(p) > limit {
			old = old[len(old)+len(p)-limit:]
		}
		w.runner.results[w.index].Output = old + string(p)
	}
	return len(p), nil
}
func SSH(hosts *connection.Hosts, timeout time.Duration) Execute {
	return func(ctx context.Context, t config.Target, c Command, out io.Writer) (int, error) {
		client, err := connection.Dial(ctx, t, timeout, hosts, nil)
		if err != nil {
			return -1, err
		}
		defer client.Close()
		return execution.Run(ctx, client, "exec bash -lc "+execution.Quote(c.Body), out, out)
	}
}
