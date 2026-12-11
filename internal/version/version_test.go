package version

import "testing"

func TestStringLeavesTheCommitOut(t *testing.T) {
	old := Commit
	t.Cleanup(func() { Commit = old })
	for _, c := range []string{"", "unknown", "abc1234", "abc1234-dirty"} {
		Commit = c
		if got := String(); got != Version {
			t.Fatalf("commit %q: %s", c, got)
		}
	}
}
