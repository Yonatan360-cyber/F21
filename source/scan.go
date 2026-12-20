package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Found struct {
	Kind  string `json:"kind"` // scatter | zip | tool
	Path  string `json:"path"`
	Label string `json:"label"`
}

type ScanState struct {
	mu      sync.Mutex
	Running bool    `json:"running"`
	Items   []Found `json:"items"`
	Visited int     `json:"visited"`
}

var scan = &ScanState{}

func (s *ScanState) add(f Found) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, x := range s.Items {
		if x.Path == f.Path && x.Kind == f.Kind {
			return
		}
	}
	s.Items = append(s.Items, f)
}

func (s *ScanState) snapshot() ScanState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return ScanState{Running: s.Running, Items: append([]Found{}, s.Items...), Visited: s.Visited}
}

func scanRoots() []string {
	if v := os.Getenv("F21_SCAN_ROOTS"); v != "" {
		return filepath.SplitList(v)
	}
	roots := []string{libRoot()}
	home, _ := os.UserHomeDir()
	if home != "" {
		for _, d := range []string{"Downloads", "Desktop", "Documents", ""} {
			roots = append(roots, filepath.Join(home, d))
		}
	}
	if runtime.GOOS == "windows" {
		for c := 'C'; c <= 'Z'; c++ {
			p := string(c) + `:\`
			if _, err := os.Stat(p); err == nil {
				roots = append(roots, p)
			}
		}
	} else {
		roots = append(roots, "/mnt", "/media", "/Volumes")
	}
	return roots
}

var skipDirs = map[string]bool{
	"windows": true, "program files": true, "program files (x86)": true, "programdata": true,
	"$recycle.bin": true, "system volume information": true, "node_modules": true, ".git": true,
	"appdata": true, "proc": true, "sys": true, "dev": true, "library": true, "$windows.~bt": true,
}

func zipHasScatter(path string) (string, bool) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return "", false
	}
	defer zr.Close()
	for _, f := range zr.File {
		n := strings.ToLower(f.Name)
		if strings.HasSuffix(n, "scatter.txt") {
			return f.Name, true
		}
	}
	return "", false
}

// RunScan searches every drive. It is bounded by a deadline.
func RunScan() {
	scan.mu.Lock()
	if scan.Running {
		scan.mu.Unlock()
		return
	}
	scan.Running = true
	scan.Items = nil
	scan.Visited = 0
	scan.mu.Unlock()
	defer func() { scan.mu.Lock(); scan.Running = false; scan.mu.Unlock() }()

	deadline := time.Now().Add(120 * time.Second)
	seen := map[string]bool{}
	zips := 0
	for _, root := range scanRoots() {
		if root == "" || seen[root] {
			continue
		}
		seen[root] = true
		rootDepth := strings.Count(filepath.Clean(root), string(filepath.Separator))
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if time.Now().After(deadline) {
				return filepath.SkipAll
			}
			if err != nil {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if skipDirs[strings.ToLower(d.Name())] && p != root {
					return filepath.SkipDir
				}
				if strings.Count(filepath.Clean(p), string(filepath.Separator))-rootDepth > 8 {
					return filepath.SkipDir
				}
				scan.mu.Lock()
				scan.Visited++
				scan.mu.Unlock()
				return nil
			}
			name := strings.ToLower(d.Name())
			switch {
			case strings.HasSuffix(name, "scatter.txt") || (strings.Contains(name, "scatter") && strings.HasSuffix(name, ".txt") && !strings.Contains(name, ".f21safe")):
				scan.add(Found{Kind: "scatter", Path: p, Label: filepath.Dir(p)})
			case strings.HasSuffix(name, ".pac"):
				scan.add(Found{Kind: "pac", Path: p, Label: p})
			case name == "flash_tool.exe":
				scan.add(Found{Kind: "tool", Path: p, Label: filepath.Dir(p)})
			case strings.HasSuffix(name, ".zip") && zips < 600:
				zips++
				if _, ok := zipHasScatter(p); ok {
					scan.add(Found{Kind: "zip", Path: p, Label: p})
				}
			}
			return nil
		})
	}
}

func cacheDir() string {
	d, err := os.UserCacheDir()
	if err != nil || d == "" {
		d = os.TempDir()
	}
	return filepath.Join(d, "F21ProFlasher", "fw")
}

// ExtractZip unpacks a firmware zip and returns the path of its scatter file.
func ExtractZip(zipPath string, logf func(string)) (string, error) {
	st, err := os.Stat(zipPath)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(cacheDir(), fmt.Sprintf("%s_%d", sanitize(strings.TrimSuffix(filepath.Base(zipPath), filepath.Ext(zipPath))), st.Size()))
	marker := filepath.Join(dest, ".done")
	if _, err := os.Stat(marker); err != nil {
		os.RemoveAll(dest)
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return "", err
		}
		zr, err := zip.OpenReader(zipPath)
		if err != nil {
			return "", err
		}
		defer zr.Close()
		total := len(zr.File)
		for i, f := range zr.File {
			target := filepath.Join(dest, filepath.FromSlash(f.Name))
			rel, err := filepath.Rel(dest, target)
			if err != nil || strings.HasPrefix(rel, "..") {
				return "", errors.New("קובץ ZIP לא תקין (נתיב חשוד)")
			}
			if f.FileInfo().IsDir() {
				os.MkdirAll(target, 0o755)
				continue
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return "", err
			}
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			out, err := os.Create(target)
			if err != nil {
				rc.Close()
				return "", err
			}
			_, err = io.Copy(out, rc)
			out.Close()
			rc.Close()
			if err != nil {
				return "", fmt.Errorf("חילוץ נכשל (%v) — ייתכן שאין מספיק מקום פנוי בדיסק", err)
			}
			if i%5 == 0 {
				logf(fmt.Sprintf("מחלץ... %d/%d", i+1, total))
			}
		}
		os.WriteFile(marker, []byte("ok"), 0o644)
	}
	var found string
	filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), "scatter.txt") && found == "" {
			found = p
		}
		return nil
	})
	if found == "" {
		return "", errors.New("לא נמצא קובץ scatter בתוך ה-ZIP")
	}
	return found, nil
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '.' || r == '_' || r == '-' || r == ' ' || r > 127 || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

// FindDA looks for a download agent. A DA shipped with the firmware wins;
// otherwise the one bundled with SP Flash Tool is used. Preferred names first.
func FindDA(toolPath, fwDir string) string {
	prefer := []string{"mtk_allinone_da.bin", "da_pl.bin", "da_swsec.bin"}
	for _, dir := range []string{fwDir, filepath.Dir(toolPath)} {
		if dir == "" || dir == "." {
			continue
		}
		ents, _ := os.ReadDir(dir)
		have := map[string]string{}
		other := ""
		for _, e := range ents {
			n := strings.ToLower(e.Name())
			if e.IsDir() || !strings.HasSuffix(n, ".bin") || !strings.Contains(n, "da") || strings.Contains(n, "preloader") {
				continue
			}
			have[n] = filepath.Join(dir, e.Name())
			if other == "" {
				other = have[n]
			}
		}
		for _, n := range prefer {
			if p, ok := have[n]; ok {
				return p
			}
		}
		if other != "" {
			return other
		}
	}
	return ""
}
