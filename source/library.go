package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type LibState struct {
	Status    string `json:"status"` // none | downloading | verifying | extracting | ready | error
	Done      int64  `json:"done"`
	Total     int64  `json:"total"`
	Err       string `json:"err"`
	Dir       string `json:"dir"`
	Scatter   string `json:"scatter"`
	Tool      string `json:"tool"`
	Image     string `json:"image"`
	Installer string `json:"installer"`
}

type LibEntry struct {
	Item
	State    LibState `json:"state"`
	Embedded bool     `json:"embedded"`
}

var (
	libMu     sync.Mutex
	libStates = map[string]*LibState{}
)

func libRoot() string {
	d, err := os.UserCacheDir()
	if err != nil || d == "" {
		d = os.TempDir()
	}
	return filepath.Join(d, "F21ProFlasher", "lib")
}

func itemDir(it *Item) string { return filepath.Join(libRoot(), it.ID) }

func walkFind(dir string, match func(p string, d fs.DirEntry) bool) string {
	var found string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return nil
		}
		if !d.IsDir() && match(p, d) {
			found = p
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// discover fills the paths of a ready item.
func discover(it *Item, st *LibState) {
	dir := itemDir(it)
	st.Dir = dir
	switch it.Kind {
	case "rom":
		st.Scatter = walkFind(dir, func(p string, d fs.DirEntry) bool {
			return strings.HasSuffix(strings.ToLower(d.Name()), "scatter.txt")
		})
	case "tool":
		st.Tool = walkFind(dir, func(p string, d fs.DirEntry) bool { return strings.EqualFold(d.Name(), "flash_tool.exe") })
	case "driver":
		st.Installer = walkFind(dir, func(p string, d fs.DirEntry) bool {
			n := strings.ToLower(d.Name())
			return strings.HasSuffix(n, ".exe") && (strings.Contains(n, "install") || strings.Contains(n, "setup") || strings.Contains(n, "driver"))
		})
		if st.Installer == "" {
			st.Installer = walkFind(dir, func(p string, d fs.DirEntry) bool { return strings.HasSuffix(strings.ToLower(d.Name()), ".exe") })
		}
	case "image":
		var best string
		var bestSize int64
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				n := strings.ToLower(d.Name())
				if strings.HasSuffix(n, ".img") || strings.HasSuffix(n, ".bin") {
					if i, e := d.Info(); e == nil && i.Size() > bestSize {
						best, bestSize = p, i.Size()
					}
				}
			}
			return nil
		})
		st.Image = best
	}
}

func getState(it *Item) LibState {
	libMu.Lock()
	defer libMu.Unlock()
	if st, ok := libStates[it.ID]; ok && st.Status != "ready" && st.Status != "none" {
		return *st
	}
	st := &LibState{Status: "none", Dir: itemDir(it)}
	if _, err := os.Stat(filepath.Join(itemDir(it), ".ready")); err == nil {
		st.Status = "ready"
		discover(it, st)
	}
	libStates[it.ID] = st
	return *st
}

func setState(id string, f func(s *LibState)) {
	libMu.Lock()
	defer libMu.Unlock()
	s := libStates[id]
	if s == nil {
		s = &LibState{}
		libStates[id] = s
	}
	f(s)
}

func listLibrary() []LibEntry {
	out := make([]LibEntry, 0, len(catalog))
	for i := range catalog {
		out = append(out, LibEntry{Item: catalog[i], State: getState(&catalog[i]), Embedded: hasEmbedded(catalog[i].File)})
	}
	return out
}

func libBusy(id string) bool {
	libMu.Lock()
	defer libMu.Unlock()
	s := libStates[id]
	return s != nil && (s.Status == "downloading" || s.Status == "verifying" || s.Status == "extracting")
}

var httpClient = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	ResponseHeaderTimeout: 40 * time.Second,
	TLSHandshakeTimeout:   20 * time.Second,
}}

func downloadTo(url, part string, st func(done, total int64)) error {
	var have int64
	if fi, err := os.Stat(part); err == nil {
		have = fi.Size()
	}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "F21ProFlasher/2")
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	flags := os.O_CREATE | os.O_WRONLY
	switch resp.StatusCode {
	case 200:
		have = 0
		flags |= os.O_TRUNC
	case 206:
		flags |= os.O_APPEND
	case 416:
		return nil // already complete
	default:
		return fmt.Errorf("השרת החזיר %d", resp.StatusCode)
	}
	total := resp.ContentLength
	if total > 0 {
		total += have
		if err := ensureSpace(filepath.Dir(part), (total-have)+total*13/10+256<<20); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(part, flags, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	buf := make([]byte, 256<<10)
	done := have
	last := time.Now()
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return fmt.Errorf("כתיבה נכשלה (%v). בדוק שיש מקום פנוי בדיסק", werr)
			}
			done += int64(n)
			if time.Since(last) > 300*time.Millisecond {
				st(done, total)
				last = time.Now()
			}
		}
		if err == io.EOF {
			st(done, total)
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// finishInstall verifies src (already on disk), extracts it and marks the item ready.
func finishInstall(it *Item, src string) error {
	dir := itemDir(it)
	if it.SHA256 != "" {
		setState(it.ID, func(s *LibState) { s.Status = "verifying"; s.Done = 0 })
		fi, _ := os.Stat(src)
		if fi != nil {
			setState(it.ID, func(s *LibState) { s.Total = fi.Size() })
		}
		sum, err := fileSHA256(src, func(n int64) { setState(it.ID, func(s *LibState) { s.Done += n }) })
		if err != nil {
			return err
		}
		if !strings.EqualFold(sum, it.SHA256) {
			os.Remove(src)
			return errors.New("החתימה (SHA-256) של הקובץ לא תואמת למה שמופיע בקטלוג, לכן הקובץ נמחק. הוא פגום או שונה")
		}
	}
	if isArchive(it.File) {
		setState(it.ID, func(s *LibState) { s.Status = "extracting"; s.Done, s.Total = 0, 0 })
		dest := filepath.Join(dir, "x")
		os.RemoveAll(dest)
		err := ExtractArchive(src, dest, it.File, func(d, t int) { setState(it.ID, func(s *LibState) { s.Done, s.Total = int64(d), int64(t) }) })
		if err != nil {
			os.RemoveAll(dest)
			return err
		}
		os.Remove(src)
	} else {
		final := filepath.Join(dir, it.File)
		if src != final {
			if err := os.Rename(src, final); err != nil {
				return err
			}
		}
	}
	return os.WriteFile(filepath.Join(dir, ".ready"), []byte("ok"), 0o644)
}

func StartDownload(id string) error {
	it := findItem(id)
	if it == nil {
		return errors.New("פריט לא קיים")
	}
	if libBusy(id) {
		return errors.New("כבר בתהליך")
	}
	if len(it.URLs) == 0 && !hasEmbedded(it.File) {
		return errors.New("אין קישור הורדה ישיר לפריט הזה. פתח אותו בדפדפן")
	}
	setState(id, func(s *LibState) { *s = LibState{Status: "downloading", Dir: itemDir(it)} })
	go func() {
		dir := itemDir(it)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			setState(id, func(s *LibState) { s.Status, s.Err = "error", err.Error() })
			return
		}
		part := filepath.Join(dir, it.File+".part")
		if hasEmbedded(it.File) {
			setState(id, func(s *LibState) { s.Status = "extracting" })
			err := error(nil)
			if f, oerr := openBundle(it.File); oerr == nil {
				if fi, serr := f.Stat(); serr == nil {
					err = ensureSpace(dir, fi.Size()*23/10+256<<20)
				}
				f.Close()
			}
			if err == nil {
				err = copyEmbedded(it.File, part)
			}
			if err == nil {
				err = finishInstall(it, part)
			}
			if err != nil {
				setState(id, func(s *LibState) { s.Status, s.Err = "error", err.Error() })
				return
			}
			setState(id, func(s *LibState) { s.Status = "ready" })
			getStateRefresh(it)
			return
		}
		var lastErr error
		for _, u := range it.URLs {
			setState(id, func(s *LibState) { s.Status, s.Err = "downloading", "" })
			err := downloadTo(u, part, func(d, t int64) { setState(id, func(s *LibState) { s.Done, s.Total = d, t }) })
			if err == nil {
				if err = finishInstall(it, part); err == nil {
					setState(id, func(s *LibState) { s.Status = "ready" })
					getStateRefresh(it)
					return
				}
				if strings.Contains(err.Error(), "SHA-256") {
					lastErr = err
					continue
				}
				setState(id, func(s *LibState) { s.Status, s.Err = "error", err.Error() })
				return
			}
			lastErr = err
		}
		msg := "ההורדה נכשלה"
		if lastErr != nil {
			msg += ": " + lastErr.Error()
		}
		msg += ". אם אתה ברשת מסוננת, פתח בדפדפן והורד ידנית, ואז לחץ ייבוא."
		setState(id, func(s *LibState) { s.Status, s.Err = "error", msg })
	}()
	return nil
}

func getStateRefresh(it *Item) {
	libMu.Lock()
	delete(libStates, it.ID)
	libMu.Unlock()
	getState(it)
}

var dupSuffix = regexp.MustCompile(` \(\d+\)`)

// ImportDownloaded finds a manually downloaded file in the usual folders.
func ImportDownloaded(id string) error {
	it := findItem(id)
	if it == nil {
		return errors.New("פריט לא קיים")
	}
	if libBusy(id) {
		return errors.New("כבר בתהליך")
	}
	home, _ := os.UserHomeDir()
	var cands []string
	for _, d := range []string{"Downloads", "Desktop", "Documents", ""} {
		dir := filepath.Join(home, d)
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			base := dupSuffix.ReplaceAllString(e.Name(), "")
			if strings.EqualFold(base, it.File) {
				cands = append(cands, filepath.Join(dir, e.Name()))
			}
		}
	}
	if len(cands) == 0 {
		return fmt.Errorf("לא נמצא קובץ בשם %s בתיקיות הורדות, שולחן עבודה או מסמכים", it.File)
	}
	sort.Strings(cands)
	src := cands[len(cands)-1]
	setState(id, func(s *LibState) { *s = LibState{Status: "verifying", Dir: itemDir(it)} })
	go func() {
		dir := itemDir(it)
		os.MkdirAll(dir, 0o755)
		// copy so the user's download stays where it is
		part := filepath.Join(dir, it.File)
		in, err := os.Open(src)
		if err == nil {
			err = writeStream(part, in)
			in.Close()
		}
		if err == nil {
			err = finishInstall(it, part)
		}
		if err != nil {
			setState(id, func(s *LibState) { s.Status, s.Err = "error", err.Error() })
			return
		}
		setState(id, func(s *LibState) { s.Status = "ready" })
		getStateRefresh(it)
	}()
	return nil
}

// InstallDriver downloads (if needed) and runs the driver installer elevated.
func InstallDriver() error {
	it := findItem("mtkdriver")
	st := getState(it)
	if st.Status != "ready" && (hasEmbedded(it.File) || len(it.URLs) > 0) {
		// the embedded driver is unpacked in the background at startup; make sure it is
		if !libBusy(it.ID) {
			StartDownload(it.ID)
		}
		for i := 0; i < 120 && st.Status != "ready"; i++ {
			time.Sleep(500 * time.Millisecond)
			st = getState(it)
			if st.Status == "error" {
				return errors.New("הכנת הדרייבר נכשלה: " + st.Err)
			}
		}
	}
	if st.Status != "ready" {
		return errors.New("הדרייבר עדיין לא מוכן. נסה שוב בעוד רגע")
	}
	if st.Installer == "" {
		return errors.New("לא נמצא קובץ התקנה בחבילת הדרייבר")
	}
	return runElevated(st.Installer)
}

// ToolPath returns the flash_tool.exe from the library, if installed.
func ToolPath() string {
	it := findItem("sptool")
	st := getState(it)
	if st.Status == "ready" {
		return st.Tool
	}
	return ""
}
