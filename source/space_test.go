package main

import "testing"

func TestEnsureSpace(t *testing.T) {
	old := freeSpaceFn
	defer func() { freeSpaceFn = old }()
	freeSpaceFn = func(string) int64 { return 1 << 30 }
	if err := ensureSpace(".", 5<<30); err == nil {
		t.Error("expected not-enough-space error")
	}
	if err := ensureSpace(".", 100<<20); err != nil {
		t.Errorf("unexpected: %v", err)
	}
	freeSpaceFn = func(string) int64 { return -1 }
	if err := ensureSpace(".", 50<<30); err != nil {
		t.Error("unknown free space must not block")
	}
}
