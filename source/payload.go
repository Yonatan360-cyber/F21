package main

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"
)

// Large files (firmware archives) can be appended to the EXE as an overlay by
// cmd/pack. They are not loaded into memory: they are read straight from the
// EXE file on disk when needed.
type payEntry struct {
	Name string `json:"name"`
	Off  int64  `json:"off"`
	Size int64  `json:"size"`
}

var (
	payOnce sync.Once
	payPath string
	payEnts = map[string]payEntry{}
)

func loadPayload() {
	payOnce.Do(func() {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		readPayloadIndex(exe)
	})
}

func readPayloadIndex(exe string) {
	f, err := os.Open(exe)
	if err != nil {
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.Size() < 16 {
		return
	}
	tail := make([]byte, 16)
	if _, err := f.ReadAt(tail, st.Size()-16); err != nil || string(tail[8:]) != "F21PAYLD" {
		return
	}
	n := int64(binary.LittleEndian.Uint64(tail[:8]))
	if n <= 0 || n > st.Size()-16 {
		return
	}
	idx := make([]byte, n)
	if _, err := f.ReadAt(idx, st.Size()-16-n); err != nil {
		return
	}
	var ents []payEntry
	if json.Unmarshal(idx, &ents) != nil {
		return
	}
	payPath = exe
	for _, e := range ents {
		payEnts[e.Name] = e
	}
}

func hasPayload(name string) bool {
	loadPayload()
	_, ok := payEnts[name]
	return ok
}

type payFile struct {
	*io.SectionReader
	f *os.File
	e payEntry
}

func (p *payFile) Close() error               { return p.f.Close() }
func (p *payFile) Stat() (fs.FileInfo, error) { return p, nil }
func (p *payFile) Name() string               { return p.e.Name }
func (p *payFile) Size() int64                { return p.e.Size }
func (p *payFile) Mode() fs.FileMode          { return 0o444 }
func (p *payFile) ModTime() time.Time         { return time.Time{} }
func (p *payFile) IsDir() bool                { return false }
func (p *payFile) Sys() any                   { return nil }

func openPayload(name string) (fs.File, error) {
	loadPayload()
	e, ok := payEnts[name]
	if !ok {
		return nil, fs.ErrNotExist
	}
	f, err := os.Open(payPath)
	if err != nil {
		return nil, err
	}
	return &payFile{SectionReader: io.NewSectionReader(f, e.Off, e.Size), f: f, e: e}, nil
}
