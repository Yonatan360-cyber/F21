package main

import (
	"archive/zip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	rardecode "f21flasher/rar"
)

//go:embed assets/7za.exe
var sevenZipExe []byte

func safeJoin(dest, name string) (string, error) {
	target := filepath.Join(dest, filepath.FromSlash(strings.ReplaceAll(name, "\\", "/")))
	rel, err := filepath.Rel(dest, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("ארכיב לא תקין (נתיב חשוד)")
	}
	return target, nil
}

func writeStream(target string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		return fmt.Errorf("כתיבה נכשלה (%v). ייתכן שאין מספיק מקום פנוי בדיסק", err)
	}
	return out.Close()
}

func extractZipTo(path, dest string, progress func(done, total int)) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()
	for i, f := range zr.File {
		target, err := safeJoin(dest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0o755)
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeStream(target, rc)
		rc.Close()
		if err != nil {
			return err
		}
		progress(i+1, len(zr.File))
	}
	return nil
}

func extractRarTo(path, dest string, progress func(done, total int)) error {
	rr, err := rardecode.OpenReader(path)
	if err != nil {
		return fmt.Errorf("קובץ RAR לא נפתח: %v", err)
	}
	defer rr.Close()
	n := 0
	for {
		h, err := rr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("RAR: %v", err)
		}
		target, err := safeJoin(dest, h.Name)
		if err != nil {
			return err
		}
		if h.IsDir {
			os.MkdirAll(target, 0o755)
			continue
		}
		if err := writeStream(target, rr); err != nil {
			return err
		}
		n++
		progress(n, 0)
	}
	return nil
}

func sevenZipPath() (string, error) {
	if runtime.GOOS == "windows" {
		p := filepath.Join(libRoot(), "7za.exe")
		if st, err := os.Stat(p); err != nil || st.Size() != int64(len(sevenZipExe)) {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return "", err
			}
			if err := os.WriteFile(p, sevenZipExe, 0o755); err != nil {
				return "", err
			}
		}
		return p, nil
	}
	for _, n := range []string{"7z", "7za", "7zr"} {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	return "", errors.New("7z לא זמין במערכת הזו")
}

func extract7zTo(path, dest string) error {
	exe, err := sevenZipPath()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "x", "-y", "-bso0", "-bsp0", "-o"+dest, path)
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("פריסת 7z נכשלה: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ExtractArchive unpacks zip / rar / 7z into dest.
func ExtractArchive(path, dest, name string, progress func(done, total int)) error {
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".zip":
		return extractZipTo(path, dest, progress)
	case ".rar":
		return extractRarTo(path, dest, progress)
	case ".7z":
		return extract7zTo(path, dest)
	}
	return errors.New("סוג ארכיב לא נתמך")
}

func isArchive(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".zip", ".rar", ".7z":
		return true
	}
	return false
}

func fileSHA256(path string, progress func(n int64)) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 1<<20)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			if progress != nil {
				progress(int64(n))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
