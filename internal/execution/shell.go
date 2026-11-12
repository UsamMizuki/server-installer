package execution

import (
	"context"
	"errors"
	"golang.org/x/crypto/ssh"
	"io"
	"strings"
)

func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }
func Run(ctx context.Context, c *ssh.Client, command string, stdout, stderr io.Writer) (int, error) {
	if err := ctx.Err(); err != nil {
		return -1, err
	}
	// Register before NewSession, which may itself block on a disconnected peer.
	stopClient := context.AfterFunc(ctx, func() { _ = c.Close() })
	defer stopClient()
	s, err := c.NewSession()
	if err != nil {
		return -1, err
	}
	defer s.Close()
	s.Stdout = stdout
	s.Stderr = stderr
	stop := context.AfterFunc(ctx, func() { _ = s.Signal(ssh.SIGTERM); _ = s.Close(); _ = c.Close() })
	defer stop()
	err = s.Run(command)
	if ctx.Err() != nil {
		return -1, ctx.Err()
	}
	if err == nil {
		return 0, nil
	}
	var exit *ssh.ExitError
	if errors.As(err, &exit) {
		return exit.ExitStatus(), err
	}
	return -1, err
}
func Script(ctx context.Context, c *ssh.Client, dir, script string, out, stderr io.Writer) (int, error) {
	return Run(ctx, c, "cd -- "+Quote(dir)+" && exec bash -- "+Quote(script), out, stderr)
}
