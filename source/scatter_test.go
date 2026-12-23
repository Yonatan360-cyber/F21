package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `############################################################################################################
#  General Setting
############################################################################################################
- general: MTK_PLATFORM_CFG
  info:
    - config_version: V1.1.2
      platform: %PLAT%
      project: F21PRO
      storage: EMMC
      boot_channel: MSDC_0
      block_size: 0x20000
############################################################################################################
#  Layout Setting
############################################################################################################
- partition_index: SYS0
  partition_name: preloader
  file_name: preloader.bin
  is_download: true
  type: SV5_BL_BIN
  linear_start_addr: 0x0
  partition_size: 0x40000
  region: EMMC_BOOT1
- partition_index: SYS1
  partition_name: pgpt
  file_name: pgpt.img
  is_download: true
  partition_size: 0x80000
  region: EMMC_USER
- partition_index: SYS2
  partition_name: nvram
  file_name: nvram.img
  is_download: true
  partition_size: 0x500000
  region: EMMC_USER
- partition_index: SYS3
  partition_name: boot
  file_name: boot.img
  is_download: true
  partition_size: 0x2000000
  region: EMMC_USER
- partition_index: SYS4
  partition_name: super
  file_name: super.img
  is_download: true
  partition_size: 0xC0000000
  region: EMMC_USER
- partition_index: SYS5
  partition_name: userdata
  file_name: userdata.img
  is_download: false
  partition_size: 0xC00000000
  region: EMMC_USER
`

func mk(t *testing.T, plat string) string {
	d := t.TempDir()
	body := strings.ReplaceAll(sample, "%PLAT%", plat)
	body = strings.ReplaceAll(body, "\n", "\r\n")
	p := filepath.Join(d, "MT6761_Android_scatter.txt")
	os.WriteFile(p, []byte(body), 0o644)
	for _, f := range []string{"preloader.bin", "pgpt.img", "nvram.img", "boot.img", "super.img"} {
		os.WriteFile(filepath.Join(d, f), []byte("x"), 0o644)
	}
	return p
}

func TestParseAndProtect(t *testing.T) {
	sc, err := ParseScatter(mk(t, "MT6761"))
	if err != nil {
		t.Fatal(err)
	}
	if sc.Platform != "MT6761" || len(sc.Parts) != 6 {
		t.Fatalf("bad parse %+v", sc)
	}
	checked := map[string]bool{}
	for _, p := range sc.Parts {
		checked[p.Name] = p.Checked
	}
	if checked["preloader"] || checked["nvram"] || checked["pgpt"] || !checked["boot"] || !checked["super"] || checked["userdata"] {
		t.Fatalf("bad default selection %v", checked)
	}
	if sc.UserdataClass() != "64" {
		t.Fatalf("class %s", sc.UserdataClass())
	}
	errs, _ := sc.Validate()
	if len(errs) != 0 {
		t.Fatal(errs)
	}
}

func TestRejectsOtherChips(t *testing.T) {
	for _, plat := range []string{"MT8766", "MT6765"} {
		sc, _ := ParseScatter(mk(t, plat))
		errs, _ := sc.Validate()
		if len(errs) == 0 {
			t.Fatalf("%s must be blocked", plat)
		}
	}
}

func TestWorkDirContainsOnlySelected(t *testing.T) {
	sc, _ := ParseScatter(mk(t, "MT6761"))
	out, work, err := sc.BuildWorkDir(map[string]bool{"boot": true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// only boot.img is physically present
	ents, _ := os.ReadDir(work)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	for _, n := range names {
		if n != "boot.img" && n != "preloader.bin" && n != filepath.Base(out) {
			t.Fatalf("unexpected file in work dir: %s (%v)", n, names)
		}
	}
	re, err := ParseScatter(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range re.Parts {
		want := p.Name == "boot"
		if p.Download != want {
			t.Fatalf("%s download=%v", p.Name, p.Download)
		}
		if p.Name == "preloader" {
			// like the GUI: the row keeps its file (the tool reads it) but is never downloaded
			if p.Download || p.File != "preloader.bin" {
				t.Fatalf("preloader must keep its file and stay unchecked: %+v", p)
			}
			if _, err := os.Stat(filepath.Join(work, "preloader.bin")); err != nil {
				t.Fatal("preloader.bin must be present in the work dir")
			}
			continue
		}
		if !want && !strings.EqualFold(p.File, "NONE") {
			t.Fatalf("%s still has file %s", p.Name, p.File)
		}
	}
	b, _ := os.ReadFile(out)
	if !strings.Contains(string(b), "\r\n") || strings.Contains(string(b), "\r\r") {
		t.Fatal("line endings damaged")
	}
	// original package untouched
	if _, err := os.Stat(filepath.Join(sc.Dir, "preloader.bin")); err != nil {
		t.Fatal("original files must stay")
	}
	os.RemoveAll(work)
	if _, err := os.Stat(filepath.Join(sc.Dir, "super.img")); err != nil {
		t.Fatal("removing work dir must not delete originals")
	}
}

func TestClassify(t *testing.T) {
	cases := map[string]string{
		"/x/Qin_F21_Pro_Kosher_ROM/MT6761_Android_scatter.txt": KindKosher,
		"/x/F21Pro_GApps_3.0.2/MT6761_Android_scatter.txt":     KindOpen,
		"/x/Qin_F21_Pro_stock_1.1.1/scatter.txt":               KindStock,
		"/x/something/scatter.txt":                             KindUnknown,
		"/x/כשר_F21/scatter.txt":                               KindKosher,
	}
	for p, want := range cases {
		if got := Classify(p, ""); got != want {
			t.Errorf("%s: got %s want %s", p, got, want)
		}
	}
	if LevelMismatch("locked", KindOpen) == "" || LevelMismatch("open", KindKosher) == "" {
		t.Fatal("mismatch must warn")
	}
	if LevelMismatch("medium", KindKosher) != "" || LevelMismatch("open", KindOpen) != "" {
		t.Fatal("false warning")
	}
}

func TestFlashGuards(t *testing.T) {
	p := mk(t, "MT6761")
	tool := filepath.Join(filepath.Dir(p), "flash_tool.exe")
	os.WriteFile(tool, []byte("#!/bin/sh\necho \"Download OK\"\nexit 0\n"), 0o755)
	base := FlashReq{Scatter: p, Tool: tool, Variant: "64", Selected: []string{"boot"}, Ack: true}

	r := base
	r.Selected = []string{"preloader"}
	if StartFlash(r) == nil {
		t.Fatal("preloader must be blocked")
	}
	r = base
	r.Selected = []string{"nvram"}
	if StartFlash(r) == nil {
		t.Fatal("nvram must be blocked without unlock")
	}
	r = base
	r.Selected = []string{"nvram", "preloader"}
	r.Unlock = true
	if StartFlash(r) == nil {
		t.Fatal("preloader must be blocked even with unlock")
	}
	r = base
	r.Variant = "32"
	if StartFlash(r) == nil {
		t.Fatal("variant mismatch must be blocked")
	}
	r = base
	r.Ack = false
	if StartFlash(r) == nil {
		t.Fatal("ack required")
	}
	r = base
	r.Level = "locked"
	r.Dry = true
	if StartFlash(r) != nil {
		t.Fatal("unknown kind must not block")
	}
	r = base
	r.Dry = true
	if err := StartFlash(r); err != nil {
		t.Fatal(err)
	}
}

func sampleScatter() string { return strings.ReplaceAll(sample, "%PLAT%", "MT6761") }
