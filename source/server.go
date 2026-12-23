package main

import (
	"embed"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

//go:embed ui/index.html
var uiFS embed.FS

var lastPing atomic.Int64

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		b, _ := uiFS.ReadFile("ui/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			go RunScan()
		}
		writeJSON(w, scan.snapshot())
	})
	mux.HandleFunc("/api/browse", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"path": browseDialog(r.URL.Query().Get("kind"))})
	})
	mux.HandleFunc("/api/load", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Path, Tool, Level string }
		json.NewDecoder(r.Body).Decode(&b)
		if job.busy() {
			writeJSON(w, map[string]string{"error": "פעולה כבר רצה"})
			return
		}
		Load(b.Path, b.Tool, b.Level)
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/job", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, job.snapshot()) })
	mux.HandleFunc("/api/flash", func(w http.ResponseWriter, r *http.Request) {
		var f FlashReq
		json.NewDecoder(r.Body).Decode(&f)
		if err := StartFlash(f); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/phone", func(w http.ResponseWriter, r *http.Request) {
		vid := r.URL.Query().Get("vid")
		if vid != "1782" {
			vid = "0E8D"
		}
		writeJSON(w, map[string]string{"state": phoneState(vid), "driver": driverState()})
	})
	mux.HandleFunc("/api/lib", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, listLibrary()) })
	mux.HandleFunc("/api/lib/get", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ ID string }
		json.NewDecoder(r.Body).Decode(&b)
		if err := StartDownload(b.ID); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/lib/import", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ ID string }
		json.NewDecoder(r.Body).Decode(&b)
		if err := ImportDownloaded(b.ID); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/lib/driver", func(w http.ResponseWriter, r *http.Request) {
		if err := InstallDriver(); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/lib/folder", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ ID string }
		json.NewDecoder(r.Body).Decode(&b)
		if it := findItem(b.ID); it != nil {
			openURL(itemDir(it))
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/nokia", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"models": nokiaModels, "links": nokiaLinks})
	})
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, r *http.Request) {
		u := r.URL.Query().Get("url")
		if allowedURL(u) {
			openURL(u)
			writeJSON(w, map[string]bool{"ok": true})
			return
		}
		writeJSON(w, map[string]bool{"ok": false})
	})
	mux.HandleFunc("/api/links", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, links) })
	mux.HandleFunc("/api/cancel", func(w http.ResponseWriter, r *http.Request) {
		Cancel()
		writeJSON(w, map[string]bool{"ok": true})
	})
	return mux
}
