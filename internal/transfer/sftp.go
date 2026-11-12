package transfer

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/pkg/sftp"
	"io"
	"os"
	"path"
	"path/filepath"
)

type Progress func(name string, done, total, overall, all int64)

func Upload(ctx context.Context, c *sftp.Client, files []string, dir string, verify Verifier, progress Progress) error {
	var all, overall int64
	for _, p := range files {
		s, e := os.Stat(p)
		if e != nil {
			return e
		}
		if !s.Mode().IsRegular() {
			return fmt.Errorf("不是普通文件：%s", p)
		}
		all += s.Size()
	}
	for _, p := range files {
		if err := upload(ctx, c, p, path.Join(dir, filepath.Base(p)), verify, &overall, all, progress); err != nil {
			return fmt.Errorf("上传 %s: %w", filepath.Base(p), err)
		}
	}
	return nil
}
func upload(ctx context.Context, c *sftp.Client, local, remote string, verify Verifier, overall *int64, all int64, progress Progress) error {
	f, err := os.Open(local)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if existing, e := c.Lstat(remote); e == nil && !existing.Mode().IsRegular() {
		return fmt.Errorf("同名远程目标不是普通文件，拒绝覆盖：%s", remote)
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	dst, err := c.OpenFile(remote, os.O_CREATE|os.O_TRUNC|os.O_WRONLY)
	if err != nil {
		return err
	}
	h := sha256.New()
	buf := make([]byte, 64*1024)
	var done int64
	for {
		if err = ctx.Err(); err != nil {
			dst.Close()
			return err
		}
		n, re := f.Read(buf)
		if n > 0 {
			wn, we := dst.Write(buf[:n])
			if we != nil {
				dst.Close()
				return we
			}
			if wn != n {
				dst.Close()
				return io.ErrShortWrite
			}
			if verify != nil {
				h.Write(buf[:n])
			}
			done += int64(n)
			*overall += int64(n)
			if progress != nil {
				progress(filepath.Base(local), done, st.Size(), *overall, all)
			}
		}
		if re == io.EOF {
			break
		}
		if re != nil {
			dst.Close()
			return re
		}
	}
	if err = dst.Close(); err != nil {
		return err
	}
	if progress != nil {
		progress(filepath.Base(local), done, st.Size(), *overall, all)
	}
	if verify != nil {
		if err = verify(ctx, remote, h.Sum(nil)); err != nil {
			return err
		}
	}
	return nil
}
