package task

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"server-installer/internal/config"
	"server-installer/internal/logstore"
	"strings"
	"sync"
	"time"
)

type Executor interface {
	Execute(context.Context, config.Job, config.Target, func(Result), io.Writer, io.Writer) (int, error)
}
type Manager struct {
	LogDir   string
	spools   []*logstore.Store
	spoolDir string
	mu       sync.Mutex
	cancel   context.CancelFunc
	targets  map[string]context.CancelFunc
	results  []Result
	done     chan struct{}
	running  bool
}

func (m *Manager) Snapshot() []Result       { return m.snapshot(true) }
func (m *Manager) StatusSnapshot() []Result { return m.snapshot(false) }
func (m *Manager) snapshot(logs bool) []Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := append([]Result(nil), m.results...)
	for i := range out {
		out[i].Uploads = append([]UploadProgress(nil), out[i].Uploads...)
		if i < len(m.spools) {
			out[i].LogBytes = m.spools[i].Size()
			out[i].LogPath = m.spools[i].Path()
			if logs {
				out[i].Log = m.spools[i].Tail(logstore.TailCapacity)
			} else {
				out[i].Log = ""
			}
		}
	}
	return out
}
func (m *Manager) Preview(index int, version int64) (string, int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if index < 0 || index >= len(m.spools) {
		return "", 0
	}
	s := m.spools[index]
	size := s.Size()
	if size == version {
		return "", size
	}
	return logstore.TailLines(s.Tail(24*1024), 200), size
}
func (m *Manager) ClearSpools() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.spools {
		s.Close()
	}
	if m.spoolDir != "" {
		base := m.LogDir
		if base == "" {
			base = os.TempDir()
		}
		absBase, e1 := filepath.Abs(base)
		absDir, e2 := filepath.Abs(m.spoolDir)
		if e1 == nil && e2 == nil && filepath.Dir(absDir) == absBase && strings.HasPrefix(filepath.Base(absDir), "server-installer-log-") {
			os.RemoveAll(absDir)
		}
		m.spoolDir = ""
	}
}
func (m *Manager) Cancel() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cancel != nil {
		m.cancel()
	}
}
func (m *Manager) CancelTarget(address string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c := m.targets[address]; c != nil {
		c()
	}
}
func Validate(j config.Job) error {
	if len(j.Targets) == 0 {
		return fmt.Errorf("目标不能为空")
	}
	if j.Concurrency < 1 || j.Concurrency > j.MaxConcurrency || j.MaxConcurrency > 128 {
		return fmt.Errorf("并发范围必须为 1 到最大并发（最多 128）")
	}
	if j.ConnectTimeout <= 0 || j.ExecuteTimeout <= 0 {
		return fmt.Errorf("超时必须大于零")
	}
	if strings.ContainsRune(j.ScriptDir, 0) {
		return fmt.Errorf("脚本运行目录不能包含空字符")
	}
	if strings.ContainsRune(j.RemoteBase, 0) {
		return fmt.Errorf("附件目录不能包含空字符")
	}
	if !strings.EqualFold(filepath.Ext(j.Script), ".sh") {
		return fmt.Errorf("请选择 .sh 脚本")
	}
	seen := map[string]bool{}
	for _, p := range append(append([]string{}, j.Files...), j.Script) {
		s, e := os.Stat(p)
		if e != nil {
			return e
		}
		if !s.Mode().IsRegular() {
			return fmt.Errorf("不是普通文件：%s", p)
		}
		name := filepath.Base(p)
		if seen[name] {
			return fmt.Errorf("远程文件名冲突：%s", name)
		}
		seen[name] = true
	}
	addresses := map[string]bool{}
	for _, t := range j.Targets {
		if addresses[t.Address] {
			return fmt.Errorf("重复目标 %s", t.Address)
		}
		addresses[t.Address] = true
	}
	return nil
}
func (m *Manager) Start(j config.Job, e Executor, finished func(Record)) error {
	if err := Validate(j); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return fmt.Errorf("已有任务运行中")
	}
	if m.LogDir != "" {
		if err := os.MkdirAll(m.LogDir, 0700); err != nil {
			return err
		}
	}
	dir, err := os.MkdirTemp(m.LogDir, "server-installer-log-")
	if err != nil {
		return err
	}
	m.spoolDir = dir
	m.spools = make([]*logstore.Store, len(j.Targets))
	for i := range m.spools {
		m.spools[i] = logstore.New(filepath.Join(dir, fmt.Sprintf("host-%04d.log", i)))
	}
	ctx, cancel := context.WithCancel(context.Background())
	j.Targets = append([]config.Target(nil), j.Targets...)
	j.Files = append([]string(nil), j.Files...)
	m.cancel = cancel
	m.running = true
	m.done = make(chan struct{})
	m.targets = map[string]context.CancelFunc{}
	m.results = make([]Result, len(j.Targets))
	contexts := make([]context.Context, len(j.Targets))
	for i, t := range j.Targets {
		contexts[i], m.targets[t.Address] = context.WithCancel(ctx)
		m.results[i] = Result{Address: t.Address, State: Waiting, ExitCode: -1}
		for _, file := range j.Files {
			st, err := os.Stat(file)
			if err == nil {
				m.results[i].Uploads = append(m.results[i].Uploads, UploadProgress{Name: filepath.Base(file), Total: st.Size()})
			}
		}
	}
	go func() {
		start := time.Now()
		defer cancel()
		jobs := make(chan int)
		var wg sync.WaitGroup
		for w := 0; w < j.Concurrency; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					m.run(contexts[i], j, j.Targets[i], i, e)
				}
			}()
		}
		for i := range j.Targets {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		for _, s := range m.spools {
			s.Close()
		}
		rec := Record{ID: fmt.Sprintf("%d", start.UnixNano()), TemplateID: j.TemplateID, Name: j.Name, Script: filepath.Base(j.Script), Start: start, End: time.Now(), Results: m.Snapshot()}
		for _, p := range j.Files {
			rec.Files = append(rec.Files, filepath.Base(p))
		}
		if finished != nil {
			finished(rec)
		}
		m.mu.Lock()
		m.running = false
		m.targets = nil
		close(m.done)
		m.mu.Unlock()
	}()
	return nil
}
func (m *Manager) Done() <-chan struct{} { m.mu.Lock(); defer m.mu.Unlock(); return m.done }
func (m *Manager) run(ctx context.Context, j config.Job, t config.Target, i int, e Executor) {
	start := time.Now()
	code := -1
	var err error
	update := func(r Result) {
		m.mu.Lock()
		defer m.mu.Unlock()
		old := &m.results[i]
		for _, file := range r.Uploads {
			found := false
			for n := range old.Uploads {
				if old.Uploads[n].Name == file.Name {
					old.Uploads[n] = file
					found = true
					break
				}
			}
			if !found {
				old.Uploads = append(old.Uploads, file)
			}
		}
		if r.State != "" {
			old.State = r.State
		}
		if r.File != "" {
			old.File = r.File
			old.FileDone = r.FileDone
			old.FileTotal = r.FileTotal
			old.Uploaded = r.Uploaded
			old.UploadTotal = r.UploadTotal
		}
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("执行器异常")
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		r := &m.results[i]
		if err == nil && i < len(m.spools) {
			err = m.spools[i].Err()
		}
		r.Start = start
		r.End = time.Now()
		r.ExitCode = code
		r.State = Success
		if err != nil {
			r.State = Failed
			r.Error = redact(err.Error(), t.Auth)
		}
		if ctx.Err() != nil {
			r.State = Canceled
			r.Error = "任务已取消"
		}
		slog.Info("target finished", "address", t.Address, "state", r.State, "exit_code", code)
	}()
	if ctx.Err() != nil {
		err = ctx.Err()
		return
	}
	update(Result{State: Connecting})
	out := &logWriter{m: m, index: i, auth: t.Auth}
	stderr := &logWriter{m: m, index: i, auth: t.Auth}
	defer out.Flush()
	defer stderr.Flush()
	code, err = e.Execute(ctx, j, t, update, out, stderr)
	if err == nil && code != 0 {
		err = fmt.Errorf("脚本退出码 %d", code)
	}
}
func redact(s string, a config.Auth) string {
	for _, secret := range []string{a.Password, a.Passphrase} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[已隐藏]")
		}
	}
	return s
}

// Secrets are filtered independently on each stream, including across Write boundaries.
type logWriter struct {
	m       *Manager
	index   int
	auth    config.Auth
	mu      sync.Mutex
	pending string
}

func (w *logWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pending += string(p)
	var b strings.Builder
	for len(w.pending) > 0 {
		position := -1
		matched := ""
		for _, secret := range []string{w.auth.Password, w.auth.Passphrase} {
			if secret == "" {
				continue
			}
			i := strings.Index(w.pending, secret)
			if i >= 0 && (position < 0 || i < position) {
				position = i
				matched = secret
			}
		}
		if position >= 0 {
			b.WriteString(w.pending[:position])
			b.WriteString("[已隐藏]")
			w.pending = w.pending[position+len(matched):]
			continue
		}
		keep := 0
		for _, secret := range []string{w.auth.Password, w.auth.Passphrase} {
			for n := 1; n < len(secret) && n <= len(w.pending); n++ {
				if n > keep && strings.HasSuffix(w.pending, secret[:n]) {
					keep = n
				}
			}
		}
		b.WriteString(w.pending[:len(w.pending)-keep])
		w.pending = w.pending[len(w.pending)-keep:]
		break
	}
	if err := w.append(b.String()); err != nil {
		return 0, err
	}
	return len(p), nil
}
func (w *logWriter) append(s string) error {
	w.m.mu.Lock()
	if w.index < len(w.m.spools) {
		store := w.m.spools[w.index]
		w.m.mu.Unlock()
		_, err := store.Write([]byte(s))
		return err
	}
	w.m.results[w.index].Log += s
	w.m.mu.Unlock()
	return nil
}
func (w *logWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.pending != "" {
		w.append("[已隐藏的末尾片段]")
		w.pending = ""
	}
}
