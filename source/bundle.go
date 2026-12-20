package main

import (
	"embed"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Small tools (SP Flash Tool, MediaTek driver) are embedded at build time by
// fetch_assets.ps1, which verifies their SHA-256 first.
//
//go:embed all:bundle
var bundleFS embed.FS

var openBundle = func(name string) (fs.File, error) {
	if f, err := bundleFS.Open("bundle/" + name); err == nil {
		return f, nil
	}
	return openPayload(name)
}

func hasEmbedded(name string) bool {
	f, err := openBundle(name)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func copyEmbedded(name, dst string) error {
	f, err := openBundle(name)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, f); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// autoInstallEmbedded unpacks embedded tools on startup so they are ready offline.
func autoInstallEmbedded() {
	for i := range catalog {
		it := &catalog[i]
		if (it.Kind == "tool" || it.Kind == "driver") && hasEmbedded(it.File) && getState(it).Status != "ready" {
			StartDownload(it.ID)
		}
	}
}
