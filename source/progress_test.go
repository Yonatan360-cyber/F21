package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHeartbeatMsg(t *testing.T) {
	if m := heartbeatMsg(15); !strings.Contains(m, "15") {
		t.Errorf("should mention elapsed seconds: %q", m)
	}
	if m := heartbeatMsg(45); !strings.Contains(m, "כפתור החזרה") {
		t.Errorf("after 30s it should repeat the connect hint: %q", m)
	}
	if m := heartbeatMsg(15); strings.Contains(m, "כפתור החזרה") {
		t.Errorf("no hint in the first seconds: %q", m)
	}
}

func TestRecentLogTails(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "old.log")
	os.WriteFile(old, []byte("old line\n"), 0o644)
	past := time.Now().Add(-time.Hour)
	os.Chtimes(old, past, past)
	since := time.Now().Add(-time.Minute)
	os.MkdirAll(filepath.Join(dir, "Log"), 0o755)
	os.WriteFile(filepath.Join(dir, "Log", "SP_FT.log"), []byte("a\nb\nc\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "x.dll"), []byte("binary"), 0o644)
	got := recentLogTails(dir, since, 2)
	joined := strings.Join(got, "|")
	if !strings.Contains(joined, "SP_FT.log") || !strings.Contains(joined, "c") || strings.Contains(joined, "old line") || strings.Contains(joined, "binary") {
		t.Errorf("unexpected: %q", joined)
	}
	if strings.Contains(joined, "|a") {
		t.Errorf("only the last 2 lines expected: %q", joined)
	}
}
