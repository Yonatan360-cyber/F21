package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Protection levels for partitions.
const (
	LevelOK     = "ok"     // normal firmware partition
	LevelSoft   = "soft"   // partition table - off by default, user may enable
	LevelLocked = "locked" // IMEI / calibration - locked unless advanced unlock
	LevelNever  = "never"  // preloader - never flashed by this program
)

type Partition struct {
	Index    string `json:"index"`
	Name     string `json:"name"`
	File     string `json:"file"`
	Download bool   `json:"download"`
	Size     uint64 `json:"size"`
	Region   string `json:"region"`
	Exists   bool   `json:"exists"`
	FileSize int64  `json:"fileSize"`
	Level    string `json:"level"`
	Checked  bool   `json:"checked"`
}

type Scatter struct {
	Path     string      `json:"path"`
	Dir      string      `json:"dir"`
	Platform string      `json:"platform"`
	Project  string      `json:"project"`
	Storage  string      `json:"storage"`
	Parts    []Partition `json:"parts"`
}

func levelFor(name string) string {
	n := strings.ToLower(name)
	switch {
	case strings.HasPrefix(n, "preloader"):
		return LevelNever
	case n == "nvram", n == "nvdata", n == "nvcfg", n == "proinfo", n == "persist",
		n == "protect1", n == "protect2", n == "seccfg", n == "otp", n == "sec1", n == "efuse":
		return LevelLocked
	case n == "pgpt", n == "mbr", n == "ebr1", n == "ebr2", n == "sgpt":
		return LevelSoft
	}
	return LevelOK
}

func parseUint(s string) uint64 {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(s), "0x"), func() int {
		if strings.HasPrefix(strings.ToLower(s), "0x") {
			return 16
		}
		return 10
	}(), 64)
	if err != nil {
		return 0
	}
	return v
}

func kv(line string) (string, string, bool) {
	t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-"))
	i := strings.Index(t, ":")
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(t[:i]), strings.TrimSpace(t[i+1:]), true
}

// ParseScatter reads a MediaTek "V2" (YAML-like) scatter file.
func ParseScatter(path string) (*Scatter, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sc := &Scatter{Path: path, Dir: filepath.Dir(path)}
	var cur *Partition
	flush := func() {
		if cur != nil {
			sc.Parts = append(sc.Parts, *cur)
			cur = nil
		}
	}
	for _, raw := range strings.Split(string(b), "\n") {
		line := strings.TrimRight(raw, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		k, v, ok := kv(line)
		if !ok {
			continue
		}
		if k == "partition_index" {
			flush()
			cur = &Partition{Index: v}
			continue
		}
		if cur == nil {
			switch k {
			case "platform":
				if sc.Platform == "" {
					sc.Platform = v
				}
			case "project":
				if sc.Project == "" {
					sc.Project = v
				}
			case "storage":
				if sc.Storage == "" {
					sc.Storage = v
				}
			}
			continue
		}
		switch k {
		case "partition_name":
			cur.Name = v
		case "file_name":
			cur.File = v
		case "is_download":
			cur.Download = strings.EqualFold(v, "true")
		case "partition_size":
			cur.Size = parseUint(v)
		case "region":
			cur.Region = v
		}
	}
	flush()
	if len(sc.Parts) == 0 {
		return nil, errors.New("זה לא קובץ scatter במבנה הנתמך (V2). חסרות הגדרות מחיצות")
	}
	for i := range sc.Parts {
		p := &sc.Parts[i]
		p.Level = levelFor(p.Name)
		if p.File != "" && !strings.EqualFold(p.File, "NONE") {
			if st, err := os.Stat(filepath.Join(sc.Dir, filepath.FromSlash(p.File))); err == nil && !st.IsDir() {
				p.Exists = true
				p.FileSize = st.Size()
			}
		}
		p.Checked = p.Download && p.Exists && p.Level == LevelOK
	}
	return sc, nil
}

// Validate returns blocking errors and non-blocking warnings.
func (s *Scatter) Validate() (errs []string, warns []string) {
	if !strings.EqualFold(s.Platform, "MT6761") {
		if strings.EqualFold(s.Platform, "MT8766") {
			errs = append(errs, "החבילה מיועדת לשבב MT8766 — זה לא מתאים ל-F21 Pro עם MT6761. הצריבה נחסמה")
		} else {
			errs = append(errs, fmt.Sprintf("החבילה מיועדת לשבב %q ולא ל-MT6761 של F21 Pro. הצריבה נחסמה", s.Platform))
		}
	}
	if s.Storage != "" && !strings.EqualFold(s.Storage, "EMMC") {
		errs = append(errs, "סוג האחסון בחבילה אינו EMMC. הצריבה נחסמה")
	}
	n := 0
	for _, p := range s.Parts {
		if p.Checked {
			n++
		}
	}
	if n == 0 {
		errs = append(errs, "לא נמצאו בחבילה קבצים לצריבה (בדוק שהחבילה חולצה במלואה)")
	}
	missing := 0
	for _, p := range s.Parts {
		if p.Download && !p.Exists && p.File != "" && !strings.EqualFold(p.File, "NONE") && p.Level == LevelOK {
			missing++
		}
	}
	if missing > 0 {
		warns = append(warns, fmt.Sprintf("%d קבצים שמוגדרים בחבילה חסרים בתיקייה, והם לא ייצרבו", missing))
	}
	return
}

// UserdataClass returns "32" or "64" guessed from userdata partition size, "" if unknown.
func (s *Scatter) UserdataClass() string {
	for _, p := range s.Parts {
		if strings.EqualFold(p.Name, "userdata") && p.Size > 0 {
			if p.Size > 34*1000*1000*1000 {
				return "64"
			}
			return "32"
		}
	}
	return ""
}

// BuildWorkDir creates a private work folder that contains ONLY the selected
// images (hard links, or copies when linking is impossible) plus a rewritten
// scatter in which every other partition has no file and is not downloaded.
// Protected partitions therefore cannot be written even if the flashing tool
// ignores the is_download flag. Returns the scatter path inside the work dir.
func (s *Scatter) BuildWorkDir(selected map[string]bool, overrides map[string]string) (string, string, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		return "", "", err
	}
	byName := map[string]Partition{}
	for _, p := range s.Parts {
		byName[p.Name] = p
	}
	lines := strings.Split(string(b), "\n")
	// pass 1: partition name for every line
	owner := make([]string, len(lines))
	cur := ""
	for i, raw := range lines {
		k, v, ok := kv(strings.TrimRight(raw, "\r"))
		if ok && k == "partition_index" {
			cur = ""
			for j := i + 1; j < len(lines); j++ {
				k2, v2, ok2 := kv(strings.TrimRight(lines[j], "\r"))
				if ok2 && k2 == "partition_index" {
					break
				}
				if ok2 && k2 == "partition_name" {
					cur = v2
					break
				}
			}
		}
		_ = v
		owner[i] = cur
	}
	// The flash tool reads the preloader file even when its row is unchecked
	// (STATUS_PRELOADER_INVALID otherwise), so keep it - never downloaded.
	keepFile := map[string]bool{}
	for _, p := range s.Parts {
		if p.Level == LevelNever && p.Exists && p.File != "" && !strings.EqualFold(p.File, "NONE") {
			keepFile[p.Name] = true
		}
	}
	// pass 2: rewrite
	for i, raw := range lines {
		name := owner[i]
		if name == "" {
			continue
		}
		line := strings.TrimRight(raw, "\r")
		k, _, ok := kv(line)
		if !ok || (k != "is_download" && k != "file_name") {
			continue
		}
		idx := strings.Index(line, k)
		var nl string
		switch {
		case k == "is_download" && selected[name]:
			nl = line[:idx] + "is_download: true"
		case k == "is_download":
			nl = line[:idx] + "is_download: false"
		case k == "file_name" && !selected[name] && keepFile[name]:
			continue // the preloader row keeps its file, unchecked, exactly as in the GUI
		case k == "file_name" && !selected[name]:
			nl = line[:idx] + "file_name: NONE"
		default:
			continue
		}
		if strings.HasSuffix(raw, "\r") {
			nl += "\r"
		}
		lines[i] = nl
	}
	work := filepath.Join(s.Dir, ".f21work")
	if err := prepDir(work); err != nil {
		work = filepath.Join(os.TempDir(), "F21Work")
		if err2 := prepDir(work); err2 != nil {
			return "", "", fmt.Errorf("אי אפשר ליצור תיקיית עבודה (%v)", err)
		}
	}
	for name := range selected {
		if !selected[name] {
			continue
		}
		p, ok := byName[name]
		src := filepath.Join(s.Dir, filepath.FromSlash(p.File))
		if ov, has := overrides[name]; has {
			if !ok || p.File == "" || strings.EqualFold(p.File, "NONE") {
				return "", "", fmt.Errorf("במחיצה %s אין קובץ יעד בחבילה", name)
			}
			src = ov
		} else if !ok || !p.Exists {
			return "", "", fmt.Errorf("הקובץ של %s חסר", name)
		}
		dst := filepath.Join(work, filepath.FromSlash(p.File))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", "", err
		}
		if err := os.Link(src, dst); err != nil {
			if err := copyFile(src, dst); err != nil {
				return "", "", fmt.Errorf("העתקת %s נכשלה: %v (אולי אין מקום בדיסק)", p.File, err)
			}
		}
	}
	for _, p := range s.Parts {
		if !keepFile[p.Name] || selected[p.Name] {
			continue
		}
		dst := filepath.Join(work, filepath.FromSlash(p.File))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return "", "", err
		}
		src := filepath.Join(s.Dir, filepath.FromSlash(p.File))
		if err := os.Link(src, dst); err != nil {
			if err := copyFile(src, dst); err != nil {
				return "", "", fmt.Errorf("העתקת %s נכשלה: %v", p.File, err)
			}
		}
	}
	out := filepath.Join(work, filepath.Base(s.Path))
	if err := os.WriteFile(out, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return "", "", err
	}
	return out, work, nil
}

func prepDir(d string) error {
	os.RemoveAll(d)
	return os.MkdirAll(d, 0o755)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
