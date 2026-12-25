package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestToolProbe runs the REAL flash_tool.exe (the one embedded in this EXE) against a REAL
// firmware package, with exactly the arguments StartFlash uses, on a machine with no phone.
// It only runs on Windows when F21_TOOL_PROBE=1 and F21_RAR_TEST points at a firmware RAR.
// The tool is expected to sit waiting for a device; we stop it after a while and print its output.
func TestToolProbe(t *testing.T) {
	if runtime.GOOS != "windows" || os.Getenv("F21_TOOL_PROBE") == "" {
		t.Skip("probe runs only on Windows CI")
	}
	rar := os.Getenv("F21_RAR_TEST")
	if rar == "" {
		t.Skip("no firmware archive")
	}
	tmp := t.TempDir()

	// 1. the embedded flash tool, unpacked the way the library does it
	zipPath := filepath.Join(tmp, "sptool.zip")
	if err := copyEmbedded("SP_Flash_Tool_V5.zip", zipPath); err != nil {
		t.Fatalf("embedded tool missing: %v", err)
	}
	toolDir := filepath.Join(tmp, "tool")
	if err := ExtractArchive(zipPath, toolDir, "SP_Flash_Tool_V5.zip", func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	tool := localTool(toolDir)
	if tool == "" {
		t.Fatal("flash_tool.exe not found in the embedded tool")
	}

	// 2. the real firmware
	fwDir := filepath.Join(tmp, "fw")
	if err := ExtractArchive(rar, fwDir, filepath.Base(rar), func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	var scatter string
	filepath.Walk(fwDir, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() && scatter == "" && strings.HasSuffix(strings.ToLower(i.Name()), "scatter.txt") {
			scatter = p
		}
		return nil
	})
	if scatter == "" {
		t.Fatal("no scatter in firmware")
	}
	sc, err := ParseScatter(scatter)
	if err != nil {
		t.Fatal(err)
	}
	sel := map[string]bool{}
	for _, p := range sc.Parts {
		if p.Level == LevelOK && p.Exists && len(sel) < 1 {
			sel[p.Name] = true
		}
	}
	if len(sel) == 0 {
		t.Fatal("no flashable partition found")
	}
	safe, work, err := sc.BuildWorkDir(sel, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	da := FindDA(tool, sc.Dir)
	t.Logf("tool=%s", tool)
	t.Logf("da=%q selected=%v", da, sel)
	if b, err := os.ReadFile(safe); err == nil {
		t.Logf("--- rewritten scatter (first lines of preloader/selected rows) ---")
		for _, l := range strings.Split(string(b), "\n") {
			ll := strings.TrimSpace(l)
			if strings.HasPrefix(ll, "partition_name") || strings.HasPrefix(ll, "file_name") || strings.HasPrefix(ll, "is_download") {
				t.Log(ll)
			}
			if strings.HasPrefix(ll, "partition_name: boot") {
				break
			}
		}
	}

	run := func(label string, d time.Duration, args ...string) string {
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		cmd := exec.CommandContext(ctx, tool, args...)
		cmd.Dir = filepath.Dir(tool)
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		hideWindow(cmd)
		start := time.Now()
		err := cmd.Run()
		t.Logf("=== %s: %s (%v, ran %v)\n%s", label, strings.Join(args, " "), err, time.Since(start).Round(time.Second), out.String())
		// where does the tool write its progress? list files it touched
		roots := []string{filepath.Dir(tool), filepath.Dir(safe), os.TempDir(), os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA"), os.Getenv("USERPROFILE")}
		seen := map[string]bool{}
		n := 0
		for _, root := range roots {
			if root == "" {
				continue
			}
			base := strings.Count(filepath.ToSlash(root), "/")
			filepath.WalkDir(root, func(p string, e os.DirEntry, werr error) error {
				if werr != nil {
					return nil
				}
				if e.IsDir() {
					if strings.Count(filepath.ToSlash(p), "/")-base > 4 || strings.Contains(strings.ToLower(p), "go-build") || strings.Contains(strings.ToLower(p), "\\microsoft\\") {
						return filepath.SkipDir
					}
					return nil
				}
				fi, ierr := e.Info()
				if ierr != nil || fi.ModTime().Before(start) || seen[p] || n >= 25 {
					return nil
				}
				seen[p] = true
				n++
				t.Logf("  [%s] touched: %s (%d bytes)", label, p, fi.Size())
				low := strings.ToLower(p)
				if fi.Size() < 200000 && (strings.HasSuffix(low, ".log") || strings.HasSuffix(low, ".txt") || strings.HasSuffix(low, ".xml") || strings.HasSuffix(low, ".ini")) {
					if b, rerr := os.ReadFile(p); rerr == nil {
						ls := strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n")
						if len(ls) > 40 {
							ls = ls[len(ls)-40:]
						}
						t.Logf("    ---- tail of %s ----\n%s", filepath.Base(p), strings.Join(ls, "\n"))
					}
				}
				return nil
			})
		}
		return out.String()
	}

	run("help", 20*time.Second, "-h")
	args := []string{"-c", "download", "-s", safe}
	if da != "" {
		args = append([]string{"-d", da}, args...)
	}
	out := run("download without phone", 45*time.Second, args...)
	low := strings.ToLower(out)
	for _, bad := range []string{"unknown option", "unrecognized", "invalid option", "invalid argument", "usage:"} {
		if strings.Contains(low, bad) {
			t.Errorf("flash tool rejected our command line (%q in output)", bad)
		}
	}
}
