package execution

import "testing"

func TestQuote(t *testing.T) {
	for input, want := range map[string]string{"": "''", "a b": "'a b'", "x'; touch /tmp/pwn; '": "'x'\"'\"'; touch /tmp/pwn; '\"'\"''", "中文": "'中文'"} {
		if got := Quote(input); got != want {
			t.Errorf("%q != %q", got, want)
		}
	}
}
