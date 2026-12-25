package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// heartbeatMsg is shown while the flash tool is silent, so the screen never looks frozen.
func heartbeatMsg(sec int) string {
	m := fmt.Sprintf("⏳ הכלי רץ כבר %d שניות ומחכה לטלפון או עובד.", sec)
	if sec >= 30 {
		m += " אם הטלפון עדיין לא זוהה: נתק את הכבל, ודא שהטלפון כבוי, והחזק את כפתור החזרה בזמן שאתה מחבר את הכבל."
	}
	return m
}

// recentLogTails returns the last n lines of every small text log under dir that was
// modified since `since`. Shown for diagnosis only; never used to decide success.
func recentLogTails(dir string, since time.Time, n int) []string {
	var out []string
	count := 0
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if strings.Count(strings.TrimPrefix(p, dir), string(os.PathSeparator)) > 2 {
				return filepath.SkipDir
			}
			return nil
		}
		low := strings.ToLower(e.Name())
		if !strings.HasSuffix(low, ".log") && !strings.HasSuffix(low, ".txt") {
			return nil
		}
		fi, ierr := e.Info()
		if ierr != nil || fi.ModTime().Before(since) || fi.Size() > 2<<20 || count >= 6 {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		count++
		lines := strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n")
		var kept []string
		for _, l := range lines {
			if strings.TrimSpace(l) != "" {
				kept = append(kept, strings.TrimSpace(l))
			}
		}
		if len(kept) > n {
			kept = kept[len(kept)-n:]
		}
		out = append(out, "── לוג של הכלי: "+e.Name()+" ──")
		out = append(out, kept...)
		return nil
	})
	return out
}
