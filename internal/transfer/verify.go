package transfer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/ssh"
	"io"
	"path"
	"server-installer/internal/execution"
	"strings"
	"time"
)

type Verifier func(context.Context, string, []byte) error
type RunCommand func(context.Context, string, io.Writer, io.Writer) (int, error)

func SSHVerifier(client *ssh.Client, timeout time.Duration, log io.Writer) Verifier {
	return remoteVerifier(func(ctx context.Context, command string, out, stderr io.Writer) (int, error) {
		return execution.Run(ctx, client, command, out, stderr)
	}, timeout, log)
}
func remoteVerifier(run RunCommand, timeout time.Duration, log io.Writer) Verifier {
	return func(ctx context.Context, remote string, expected []byte) error {
		if log != nil {
			fmt.Fprintln(log, "正在服务器校验 SHA256：", path.Base(remote))
		}
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		// Redirect stdin so sha256sum returns a digest for '-', without echoing or
		// escaping filenames containing spaces, quotes, backslashes or newlines.
		command := `command -v sha256sum >/dev/null 2>&1 || { printf 'sha256sum is required for remote verification\n' >&2; exit 127; }; LC_ALL=C sha256sum < ` + execution.Quote(remote)
		out, stderr := &limitedOutput{}, &limitedOutput{}
		code, err := run(ctx, command, out, stderr)
		if err != nil || code != 0 {
			return fmt.Errorf("服务器 SHA256 校验命令失败（需要 sha256sum，退出码 %d）：%s %v", code, strings.TrimSpace(stderr.String()), err)
		}
		if err = compareDigest(out.String(), expected); err != nil {
			return err
		}
		if log != nil {
			fmt.Fprintln(log, "SHA256 校验通过：", path.Base(remote))
		}
		return nil
	}
}
func compareDigest(output string, expected []byte) error {
	fields := strings.Fields(output)
	if len(fields) != 2 || (fields[1] != "-" && fields[1] != "*-") {
		return fmt.Errorf("服务器 SHA256 返回格式无效")
	}
	actual, err := hex.DecodeString(fields[0])
	if err != nil || len(actual) != sha256.Size {
		return fmt.Errorf("服务器 SHA256 返回值无效")
	}
	if subtle.ConstantTimeCompare(actual, expected) != 1 {
		return fmt.Errorf("SHA256 校验失败：上传后服务器文件与本地文件不一致")
	}
	return nil
}

type limitedOutput struct{ buffer bytes.Buffer }

func (b *limitedOutput) String() string { return b.buffer.String() }

func (b *limitedOutput) Write(p []byte) (int, error) {
	if len(p) > 4096-b.buffer.Len() {
		return 0, fmt.Errorf("校验命令输出超过 4KB")
	}
	return b.buffer.Write(p)
}
