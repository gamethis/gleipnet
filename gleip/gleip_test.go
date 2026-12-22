package gleip

import "testing"

func TestRun(t *testing.T) {
	if code := run([]string{"version"}); code != 0 {
		t.Fatalf("gleip version exited %d", code)
	}
	if code := run([]string{"no-such-command"}); code == 0 {
		t.Fatal("an unknown command must not exit 0")
	}
}
