package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Job struct {
	mu          sync.Mutex
	Phase       string   `json:"phase"` // idle | extracting | loaded | flashing | done | failed
	Log         []string `json:"log"`
	OK          bool     `json:"ok"`
	Message     string   `json:"message"`
	Unconfirmed bool     `json:"unconfirmed"` // exited cleanly but never printed a success marker
	Plan        *Plan    `json:"plan,omitempty"`
	cmd         *exec.Cmd
}

type Plan struct {
	Scatter  *Scatter `json:"scatter"`
	Errors   []string `json:"errors"`
	Warnings []string `json:"warnings"`
	Class    string   `json:"class"`
	Kind     string   `json:"kind"`
	Mismatch string   `json:"mismatch"`
	Tool     string   `json:"tool"`
	DA       string   `json:"da"`
}

var job = &Job{Phase: "idle"}

func (j *Job) logf(s string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Log = append(j.Log, s)
	if len(j.Log) > 4000 {
		j.Log = j.Log[len(j.Log)-3000:]
	}
}

func (j *Job) set(phase, msg string, ok bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Phase, j.Message, j.OK = phase, msg, ok
}

func (j *Job) snapshot() map[string]any {
	j.mu.Lock()
	defer j.mu.Unlock()
	return map[string]any{"phase": j.Phase, "log": append([]string{}, j.Log...), "ok": j.OK, "message": j.Message, "unconfirmed": j.Unconfirmed, "plan": j.Plan}
}

func (j *Job) busy() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.Phase == "flashing" || j.Phase == "extracting"
}

// Load parses a scatter (extracting a zip first when needed).
func Load(path, tool, level string) {
	job.mu.Lock()
	job.Log = nil
	job.Plan = nil
	job.mu.Unlock()
	go func() {
		p := path
		if strings.HasSuffix(strings.ToLower(p), ".zip") {
			job.set("extracting", "מחלץ את החבילה (עשוי לקחת דקה-שתיים)...", false)
			sp, err := ExtractZip(p, job.logf)
			if err != nil {
				job.set("failed", err.Error(), false)
				return
			}
			p = sp
		}
		sc, err := ParseScatter(p)
		if err != nil {
			job.set("failed", err.Error(), false)
			return
		}
		errs, warns := sc.Validate()
		if tool == "" {
			tool = ToolPath()
			for _, f := range scan.snapshot().Items {
				if tool == "" && f.Kind == "tool" {
					tool = f.Path
				}
			}
		}
		if tool == "" {
			if t := localTool(sc.Dir); t != "" {
				tool = t
			}
		}
		kind := Classify(path, sc.Project)
		if errs == nil {
			errs = []string{}
		}
		if warns == nil {
			warns = []string{}
		}
		pl := &Plan{Scatter: sc, Errors: errs, Warnings: warns, Class: sc.UserdataClass(), Tool: tool, Kind: kind, Mismatch: LevelMismatch(level, kind)}
		if tool != "" {
			pl.DA = FindDA(tool, sc.Dir)
		}
		job.mu.Lock()
		job.Plan = pl
		job.mu.Unlock()
		job.set("loaded", "", true)
	}()
}

func localTool(dir string) string {
	for d, i := dir, 0; i < 4; i, d = i+1, filepath.Dir(d) {
		var found string
		filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
			if err == nil && !e.IsDir() && strings.EqualFold(e.Name(), "flash_tool.exe") && found == "" {
				found = p
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

type FlashReq struct {
	Scatter  string   `json:"scatter"`
	Tool     string   `json:"tool"`
	DA       string   `json:"da"`
	Variant  string   `json:"variant"` // "32" | "64"
	Selected []string `json:"selected"`
	Unlock   bool     `json:"unlock"`
	Level    string   `json:"level"`
	Confirm  bool     `json:"confirm"` // user confirmed a level/kind mismatch
	ImageID  string   `json:"imageId"` // library image (e.g. super) to flash instead of the package file
	Ack      bool     `json:"ack"`
	Dry      bool     `json:"dry"`
}

func StartFlash(r FlashReq) error {
	if job.busy() {
		return errors.New("פעולה כבר רצה")
	}
	sc, err := ParseScatter(r.Scatter)
	if err != nil {
		return err
	}
	errs, _ := sc.Validate()
	if len(errs) > 0 {
		return errors.New(errs[0])
	}
	if !r.Ack {
		return errors.New("חובה לאשר את תיבת הסימון לפני צריבה")
	}
	if r.Variant != "32" && r.Variant != "64" {
		return errors.New("בחר את גרסת הטלפון (3GB/32GB או 4GB/64GB)")
	}
	if cls := sc.UserdataClass(); cls != "" && cls != r.Variant {
		return fmt.Errorf("החבילה נראית מתאימה לגרסת %sGB ואתה בחרת %sGB. הצריבה נחסמה כדי למנוע נזק", cls, r.Variant)
	}
	if m := LevelMismatch(r.Level, Classify(r.Scatter, sc.Project)); m != "" && !r.Confirm {
		return errors.New(m + " סמן את תיבת האישור אם אתה בטוח.")
	}
	sel := map[string]bool{}
	for _, n := range r.Selected {
		sel[n] = true
	}
	overrides := map[string]string{}
	if r.ImageID != "" {
		it := findItem(r.ImageID)
		if it == nil || it.Kind != "image" {
			return errors.New("תמונה לא קיימת בספרייה")
		}
		ist := getState(it)
		if ist.Status != "ready" || ist.Image == "" {
			return errors.New("התמונה עדיין לא הורדה")
		}
		var part *Partition
		for i := range sc.Parts {
			if sc.Parts[i].Name == it.Partition {
				part = &sc.Parts[i]
			}
		}
		if part == nil || part.Level != LevelOK {
			return fmt.Errorf("אין בחבילת הבסיס מחיצה %s שמותר לצרוב", it.Partition)
		}
		if fi, err := os.Stat(ist.Image); err != nil || (part.Size > 0 && uint64(fi.Size()) > part.Size) {
			return fmt.Errorf("התמונה גדולה מהמחיצה %s בחבילת הבסיס (חבילה לא מתאימה)", it.Partition)
		}
		overrides[it.Partition] = ist.Image
		sel[it.Partition] = true
	}
	var names []string
	for _, p := range sc.Parts {
		if !sel[p.Name] {
			continue
		}
		if _, ov := overrides[p.Name]; !p.Exists && !ov {
			return fmt.Errorf("הקובץ של %s חסר בחבילה", p.Name)
		}
		switch p.Level {
		case LevelNever:
			return fmt.Errorf("המחיצה %s (preloader) לעולם לא נצרבת בתוכנה הזו", p.Name)
		case LevelLocked:
			if !r.Unlock {
				return fmt.Errorf("המחיצה %s קשורה ל-IMEI ולכיול ולכן נעולה", p.Name)
			}
		}
		names = append(names, p.Name)
	}
	if len(names) == 0 {
		return errors.New("לא נבחרו מחיצות לצריבה")
	}
	if r.Tool == "" {
		return errors.New("לא נמצא flash_tool.exe. בחר אותו ידנית")
	}
	if _, err := os.Stat(r.Tool); err != nil {
		return errors.New("flash_tool.exe לא נמצא בנתיב שנבחר")
	}
	safe, work, err := sc.BuildWorkDir(sel, overrides)
	if err != nil {
		return err
	}
	args := []string{"-c", "download", "-s", safe}
	if r.DA != "" {
		args = append([]string{"-d", r.DA}, args...)
	}
	job.mu.Lock()
	job.Log = nil
	job.Unconfirmed = false
	job.mu.Unlock()
	job.logf("מחיצות שייצרבו: " + strings.Join(names, ", "))
	job.logf("מחיצות מוגנות (לא ייצרבו): preloader" + func() string {
		if r.Unlock {
			return ""
		}
		return ", IMEI/כיול"
	}())
	if r.Dry {
		job.logf("מצב ניסיון — לא הופעל כלי הצריבה. הפקודה הייתה: " + r.Tool + " " + strings.Join(args, " "))
		job.set("done", "מצב ניסיון הסתיים", true)
		os.RemoveAll(work)
		return nil
	}
	job.set("flashing", "כבה את הטלפון, החזק את כפתור החזרה וחבר USB. (ראה הוראות במסך)", false)
	go func() {
		defer os.RemoveAll(work)
		cmd := exec.Command(r.Tool, args...)
		cmd.Dir = filepath.Dir(r.Tool)
		job.logf("פקודה: " + r.Tool + " " + strings.Join(args, " "))
		hideWindow(cmd)
		pr, pw := io.Pipe()
		cmd.Stdout, cmd.Stderr = pw, pw
		job.mu.Lock()
		job.cmd = cmd
		job.mu.Unlock()
		if err := cmd.Start(); err != nil {
			job.set("failed", "לא ניתן להפעיל את כלי הצריבה: "+err.Error()+". נסה להריץ את התוכנה כמנהל (קליק ימני > הפעל כמנהל)", false)
			return
		}
		judge := &flashJudge{}
		done := make(chan struct{})
		started := time.Now()
		hbStop := make(chan struct{})
		var outLines atomic.Int64
		go func() {
			tick := time.NewTicker(15 * time.Second)
			defer tick.Stop()
			last := int64(0)
			for {
				select {
				case <-tick.C:
					if n := outLines.Load(); n == last {
						job.logf(heartbeatMsg(int(time.Since(started).Seconds())))
					} else {
						last = n
					}
				case <-hbStop:
					return
				}
			}
		}()
		go func() {
			sc := bufio.NewScanner(pr)
			sc.Buffer(make([]byte, 1<<20), 1<<20)
			for sc.Scan() {
				l := strings.TrimSpace(sc.Text())
				if l == "" {
					continue
				}
				outLines.Add(1)
				judge.observe(l)
				job.logf(l)
			}
			close(done)
		}()
		werr := cmd.Wait()
		close(hbStop)
		pw.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
		job.mu.Lock()
		job.cmd = nil
		job.mu.Unlock()
		for _, l := range recentLogTails(filepath.Dir(r.Tool), started, 25) {
			job.logf(l)
		}
		switch {
		case judge.ok(werr) && !judge.confirmed():
			job.mu.Lock()
			job.Unconfirmed = true
			job.mu.Unlock()
			job.set("done", "כלי הצריבה הסתיים בלי שגיאה, אבל לא הדפיס אישור הצלחה, ולכן אי אפשר לאשר שהצריבה הצליחה. נתק את הטלפון והדלק אותו. אם הוא לא עולה כרגיל, שלח לי את הלוג מהמסך.", true)
		case judge.ok(werr):
			job.set("done", "הצריבה הסתיימה בהצלחה. נתק את הטלפון והדלק אותו (ההדלקה הראשונה ארוכה).", true)
		default:
			job.set("failed", "הצריבה לא הסתיימה בהצלחה (ראה פירוט בלוג). אל תנתק בכוח. נסה שוב עם אותו כבל/יציאה, או הרץ כמנהל. הטלפון בדרך כלל ניתן לשחזור כי ה-preloader לא נגעו בו.", false)
		}
	}()
	return nil
}

func Cancel() {
	job.mu.Lock()
	defer job.mu.Unlock()
	if job.cmd != nil && job.cmd.Process != nil {
		job.cmd.Process.Kill()
	}
}
