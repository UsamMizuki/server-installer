package task

import (
	"context"
	"fmt"
	"github.com/pkg/sftp"
	"io"
	"os"
	"path"
	"path/filepath"
	"server-installer/internal/config"
	"server-installer/internal/connection"
	"server-installer/internal/execution"
	"server-installer/internal/transfer"
	"strings"
)

type SSHExecutor struct{ Hosts *connection.Hosts }

func (e *SSHExecutor) Execute(ctx context.Context, j config.Job, t config.Target, update func(Result), out, stderr io.Writer) (int, error) {
	c, err := connection.Dial(ctx, t, j.ConnectTimeout, e.Hosts, nil)
	if err != nil {
		return -1, err
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	client, err := sftp.NewClient(c)
	if err != nil {
		return -1, err
	}
	defer client.Close()
	var home strings.Builder
	homeCtx, homeCancel := context.WithTimeout(ctx, j.ConnectTimeout)
	_, err = execution.Run(homeCtx, c, `printf '%s' "$HOME"`, &home, stderr)
	homeCancel()
	if err != nil {
		return -1, fmt.Errorf("读取登录用户主目录：%w", err)
	}
	dir := home.String()
	if dir == "" || strings.ContainsRune(dir, 0) {
		return -1, fmt.Errorf("登录用户主目录无效")
	}
	loginHome := dir
	if j.ScriptDir != "" {
		dir = j.ScriptDir
		if !path.IsAbs(dir) {
			dir = path.Join(loginHome, dir)
		}
		if err = client.MkdirAll(dir); err != nil {
			return -1, fmt.Errorf("创建脚本运行目录：%w", err)
		}
	}
	fmt.Fprintln(out, "脚本执行目录：", dir)
	update(Result{State: Uploading})
	var scriptSize, attachmentSize int64
	st, err := os.Stat(j.Script)
	if err != nil {
		return -1, err
	}
	scriptSize = st.Size()
	for _, file := range j.Files {
		st, err := os.Stat(file)
		if err != nil {
			return -1, err
		}
		attachmentSize += st.Size()
	}
	progress := func(offset int64, attachment bool) transfer.Progress {
		return func(name string, done, total, overall, all int64) {
			r := Result{State: Uploading, File: name, FileDone: done, FileTotal: total, Uploaded: offset + overall, UploadTotal: scriptSize + attachmentSize}
			if attachment {
				r.Uploads = []UploadProgress{{Name: name, Done: done, Total: total, Complete: done == total}}
			}
			update(r)
		}
	}
	var verify transfer.Verifier
	if j.Verify {
		verify = transfer.SSHVerifier(c, j.ExecuteTimeout, out)
	}
	err = transfer.Upload(ctx, client, []string{j.Script}, dir, verify, progress(0, false))
	if err != nil {
		return -1, err
	}
	if len(j.Files) > 0 {
		attachmentDir := j.RemoteBase
		if attachmentDir == "" {
			attachmentDir = loginHome
		} else if !path.IsAbs(attachmentDir) {
			attachmentDir = path.Join(loginHome, attachmentDir)
		}
		if err = client.MkdirAll(attachmentDir); err != nil {
			return -1, fmt.Errorf("创建附件目录：%w", err)
		}
		fmt.Fprintln(out, "附件上传目录：", attachmentDir)
		err = transfer.Upload(ctx, client, j.Files, attachmentDir, verify, progress(scriptSize, true))
		if err != nil {
			return -1, err
		}
	}
	update(Result{State: Running})
	execCtx, cancel := context.WithTimeout(ctx, j.ExecuteTimeout)
	defer cancel()
	return execution.Script(execCtx, c, dir, filepath.Base(j.Script), out, stderr)
}
