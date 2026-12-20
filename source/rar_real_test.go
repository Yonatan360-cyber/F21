package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Runs only when F21_RAR_TEST points at a real firmware archive (used in CI).
func TestRealArchive(t *testing.T) {
	p := os.Getenv("F21_RAR_TEST")
	if p == "" {
		t.Skip("no archive given")
	}
	dest := t.TempDir()
	if err := ExtractArchive(p, dest, filepath.Base(p), func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	found := false
	filepath.Walk(dest, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.Contains(strings.ToLower(info.Name()), "scatter") {
			found = true
		}
		return nil
	})
	if !found {
		t.Fatal("extracted but no scatter file found")
	}
}
