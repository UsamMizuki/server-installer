package transfer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"server-installer/internal/execution"
	"strings"
	"testing"
	"time"
)

func TestRemoteDigestComparison(t *testing.T) {
	sum := sha256.Sum256([]byte("payload"))
	valid := hex.EncodeToString(sum[:]) + "  -\n"
	if err := compareDigest(valid, sum[:]); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", strings.Repeat("0", 64) + "  -\n", "not-a-hash -", hex.EncodeToString(sum[:]) + " filename", "unexpected banner\n" + valid} {
		if err := compareDigest(bad, sum[:]); err == nil {
			t.Fatalf("accepted invalid digest %q", bad)
		}
	}
}
func TestSSHVerificationQuotesFilenameAndBoundsResponse(t *testing.T) {
	sum := sha256.Sum256([]byte("data"))
	remote := "/root/中文 ' file.zip"
	called := false
	verify := remoteVerifier(func(ctx context.Context, command string, out, stderr io.Writer) (int, error) {
		called = true
		if !strings.Contains(command, "sha256sum < "+execution.Quote(remote)) {
			t.Fatal("unsafe path quoting")
		}
		fmt.Fprintln(out, hex.EncodeToString(sum[:]), " -")
		return 0, nil
	}, time.Second, io.Discard)
	if err := verify(context.Background(), remote, sum[:]); err != nil || !called {
		t.Fatal(err)
	}
	var output limitedOutput
	if _, err := io.Copy(&output, strings.NewReader(strings.Repeat("x", 5000))); err == nil {
		t.Fatal("unbounded checksum output")
	}
}
func TestMissingRemoteTool(t *testing.T) {
	verify := remoteVerifier(func(ctx context.Context, command string, out, stderr io.Writer) (int, error) {
		fmt.Fprint(stderr, "sha256sum is required")
		return 127, fmt.Errorf("exit 127")
	}, time.Second, io.Discard)
	if err := verify(context.Background(), "/a.zip", nil); err == nil || !strings.Contains(err.Error(), "sha256sum") {
		t.Fatal("missing tool not explained")
	}
}
