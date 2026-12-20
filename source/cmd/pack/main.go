// pack appends files to the end of an EXE as an overlay payload that
// F21Pro_Studio reads at runtime: files | index(JSON) | indexLen(8, LE) | "F21PAYLD".
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type entry struct {
	Name string `json:"name"`
	Off  int64  `json:"off"`
	Size int64  `json:"size"`
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: pack <exe> <file>...")
		os.Exit(2)
	}
	f, err := os.OpenFile(os.Args[1], os.O_RDWR, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	pos, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var ents []entry
	for _, p := range os.Args[2:] {
		in, err := os.Open(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		n, err := io.Copy(f, in)
		in.Close()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		ents = append(ents, entry{Name: filepath.Base(p), Off: pos, Size: n})
		pos += n
	}
	idx, _ := json.Marshal(ents)
	var ln [8]byte
	binary.LittleEndian.PutUint64(ln[:], uint64(len(idx)))
	for _, b := range [][]byte{idx, ln[:], []byte("F21PAYLD")} {
		if _, err := f.Write(b); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("packed %d files\n", len(ents))
}
