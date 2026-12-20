package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func waitFor(t *testing.T, id string, want string) LibState {
	t.Helper()
	for i := 0; i < 200; i++ {
		st := getState(findItem(id))
		if st.Status == want {
			return st
		}
		if st.Status == "error" && want != "error" {
			t.Fatalf("%s error: %s", id, st.Err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s never reached %s", id, want)
	return LibState{}
}

func zipBytes(files map[string]string) []byte {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for n, c := range files {
		w, _ := zw.Create(n)
		w.Write([]byte(c))
	}
	zw.Close()
	return b.Bytes()
}

func TestLibraryDownloadVerifyExtract(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	sample, _ := os.ReadFile("scatter_test.go")
	_ = sample
	pkg := zipBytes(map[string]string{"fw/MT6761_Android_scatter.txt": strings.ReplaceAll(sampleScatter(), "\n", "\r\n"), "fw/boot.img": "x", "fw/flash_tool.exe": "x"})
	sum := sha256.Sum256(pkg)
	img := bytes.Repeat([]byte("I"), 3000)
	isum := sha256.Sum256(img)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad":
			w.Write([]byte("corrupted"))
		case "/pkg.zip":
			http.ServeContent(w, r, "pkg.zip", time.Time{}, bytes.NewReader(pkg))
		case "/img.img":
			http.ServeContent(w, r, "img.img", time.Time{}, bytes.NewReader(img))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	catalog = append(catalog,
		Item{ID: "t_zip", Kind: "rom", File: "pkg.zip", URLs: []string{srv.URL + "/bad", srv.URL + "/pkg.zip"}, SHA256: hex.EncodeToString(sum[:])},
		Item{ID: "t_img", Kind: "image", Partition: "super", File: "img.img", URLs: []string{srv.URL + "/img.img"}, SHA256: hex.EncodeToString(isum[:])},
		Item{ID: "t_badhash", Kind: "rom", File: "pkg.zip", URLs: []string{srv.URL + "/bad"}, SHA256: strings.Repeat("0", 64)},
	)
	// 1: first URL has wrong hash -> falls back to second, extracts, discovers scatter
	if err := StartDownload("t_zip"); err != nil {
		t.Fatal(err)
	}
	st := waitFor(t, "t_zip", "ready")
	if st.Scatter == "" || !strings.HasSuffix(st.Scatter, "scatter.txt") {
		t.Fatalf("scatter not discovered: %+v", st)
	}
	sc, err := ParseScatter(st.Scatter)
	if err != nil || sc.Platform != "MT6761" {
		t.Fatalf("parse extracted scatter: %v", err)
	}
	// 2: image kind keeps the file and reports its path
	if err := StartDownload("t_img"); err != nil {
		t.Fatal(err)
	}
	ist := waitFor(t, "t_img", "ready")
	if filepath.Base(ist.Image) != "img.img" {
		t.Fatalf("image path %q", ist.Image)
	}
	// 3: wrong hash everywhere -> error, nothing left behind
	StartDownload("t_badhash")
	bst := waitFor(t, "t_badhash", "error")
	if !strings.Contains(bst.Err, "SHA-256") {
		t.Fatalf("expected hash error, got %q", bst.Err)
	}
	if _, err := os.Stat(filepath.Join(itemDir(findItem("t_badhash")), ".ready")); err == nil {
		t.Fatal("bad item must not be ready")
	}
}

func TestOverrideImageIntoWorkDir(t *testing.T) {
	p := mk(t, "MT6761")
	sc, _ := ParseScatter(p)
	ov := filepath.Join(t.TempDir(), "mysuper.img")
	os.WriteFile(ov, []byte("SUPER-OVERRIDE"), 0o644)
	out, work, err := sc.BuildWorkDir(map[string]bool{"super": true}, map[string]string{"super": ov})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(work, "super.img"))
	if string(b) != "SUPER-OVERRIDE" {
		t.Fatalf("override not used: %q", b)
	}
	re, _ := ParseScatter(out)
	for _, q := range re.Parts {
		if q.Download != (q.Name == "super") {
			t.Fatalf("%s download=%v", q.Name, q.Download)
		}
	}
	orig, _ := os.ReadFile(filepath.Join(sc.Dir, "super.img"))
	if string(orig) != "x" {
		t.Fatal("original must be untouched")
	}
}

func TestZipSlipBlocked(t *testing.T) {
	z := filepath.Join(t.TempDir(), "evil.zip")
	os.WriteFile(z, zipBytes(map[string]string{"../../evil.txt": "x"}), 0o644)
	if err := extractZipTo(z, t.TempDir(), func(int, int) {}); err == nil {
		t.Fatal("zip-slip must be blocked")
	}
}

func TestEmbeddedInstall(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	pkg := zipBytes(map[string]string{"SPFlashTool/flash_tool.exe": "x", "SPFlashTool/MTK_AllInOne_DA.bin": "da"})
	sum := sha256.Sum256(pkg)
	old := openBundle
	openBundle = func(name string) (fs.File, error) {
		if name == "emb.zip" {
			return fstest.MapFS{"emb.zip": {Data: pkg}}.Open("emb.zip")
		}
		return nil, os.ErrNotExist
	}
	defer func() { openBundle = old }()
	catalog = append(catalog, Item{ID: "t_emb", Kind: "tool", File: "emb.zip", SHA256: hex.EncodeToString(sum[:])})
	autoInstallEmbedded()
	st := waitFor(t, "t_emb", "ready")
	if !strings.HasSuffix(st.Tool, "flash_tool.exe") {
		t.Fatalf("tool not found: %+v", st)
	}
	var found bool
	for _, e := range listLibrary() {
		if e.ID == "t_emb" && e.Embedded {
			found = true
		}
	}
	if !found {
		t.Fatal("embedded flag missing")
	}
}
