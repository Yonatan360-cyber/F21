package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPayloadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "x.exe")
	os.WriteFile(exe, []byte("MZ-fake-exe"), 0o644)
	a, b := filepath.Join(dir, "a.rar"), filepath.Join(dir, "b.rar")
	os.WriteFile(a, []byte("AAAA"), 0o644)
	os.WriteFile(b, []byte("BBBBBB"), 0o644)
	if out, err := exec.Command("go", "run", "./cmd/pack", exe, a, b).CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	payPath, payEnts = "", map[string]payEntry{}
	readPayloadIndex(exe)
	for name, want := range map[string]string{"a.rar": "AAAA", "b.rar": "BBBBBB"} {
		f, err := openPayload(name)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(f)
		f.Close()
		if string(got) != want {
			t.Fatalf("%s: got %q want %q", name, got, want)
		}
	}
	if _, err := openPayload("nope"); err == nil {
		t.Fatal("expected not found")
	}
}
