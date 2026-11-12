package config

import "testing"

func TestParseTargets(t *testing.T) {
	targets, err := ParseTargets("192.168.0.1\n192.168.0.2:2222\n::1\n[::2]:23\n")
	if err != nil || len(targets) != 4 || targets[1].Address != "192.168.0.2:2222" {
		t.Fatalf("%+v %v", targets, err)
	}
	for _, s := range []string{"", "foo", "1.2.3.4:0", "1.2.3.4:65536", "1.2.3.4\n1.2.3.4:22", "::1\n[::1]:22"} {
		if _, err := ParseTargets(s); err == nil {
			t.Errorf("expected rejection: %q", s)
		}
	}
}
