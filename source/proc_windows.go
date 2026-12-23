//go:build windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func openURL(url string) {
	c := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	hideWindow(c)
	c.Start()
}

// openApp opens the UI in its own standalone window (no tabs, no address bar)
// using Edge or Chrome app mode, and falls back to the default browser.
func openApp(url string) {
	for _, b := range []string{"msedge", "chrome"} {
		c := exec.Command("cmd", "/c", "start", "", b, "--app="+url, "--window-size=1180,860")
		hideWindow(c)
		if err := c.Run(); err == nil {
			return
		}
	}
	openURL(url)
}

func browseDialog(kind string) string {
	filter := "All files|*.*"
	switch kind {
	case "scatter":
		filter = "Scatter (*scatter*.txt)|*scatter*.txt|All files|*.*"
	case "tool":
		filter = "flash_tool.exe|flash_tool.exe|Programs (*.exe)|*.exe"
	case "zip":
		filter = "ZIP (*.zip)|*.zip"
	case "da":
		filter = "DA (*.bin)|*.bin|All files|*.*"
	}
	ps := "Add-Type -AssemblyName System.Windows.Forms; $f=New-Object System.Windows.Forms.OpenFileDialog; $f.Filter='" + filter + "'; $f.Title='F21 Pro Flasher'; if($f.ShowDialog() -eq 'OK'){[Console]::OutputEncoding=[Text.Encoding]::UTF8; [Console]::Out.Write($f.FileName)}"
	c := exec.Command("powershell", "-NoProfile", "-STA", "-WindowStyle", "Hidden", "-Command", ps)
	hideWindow(c)
	out, err := c.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// phoneState: "ready" (MediaTek device present, driver OK), "nodriver", "none", "unknown".
func phoneState(vid string) string {
	ps := `$d=Get-PnpDevice -PresentOnly -ErrorAction SilentlyContinue | Where-Object { $_.InstanceId -like '*VID_` + vid + `*' }; if(-not $d){'none'} elseif(($d | Where-Object {$_.Status -ne 'OK'})){'nodriver'} else {'ready'}`
	c := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	hideWindow(c)
	out, err := c.Output()
	if err != nil {
		return "unknown"
	}
	s := strings.TrimSpace(string(out))
	switch s {
	case "ready", "nodriver", "none":
		return s
	}
	return "unknown"
}

func runElevated(path string) error {
	ps := "Start-Process -FilePath '" + strings.ReplaceAll(path, "'", "''") + "' -Verb RunAs"
	c := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	hideWindow(c)
	return c.Run()
}

var procGetDiskFreeSpaceEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

// freeSpace returns the bytes available to the current user on path's volume, or -1.
func freeSpace(path string) int64 {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return -1
	}
	var avail, total, free uint64
	r, _, _ := procGetDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&avail)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free)))
	if r == 0 {
		return -1
	}
	return int64(avail)
}

// driverState: "yes" (a MediaTek driver package is installed), "no", or "unknown".
func driverState() string {
	c := exec.Command("pnputil", "/enum-drivers")
	hideWindow(c)
	out, err := c.Output()
	if err != nil || len(out) == 0 {
		return "unknown"
	}
	if hasMtkDriver(string(out)) {
		return "yes"
	}
	return "no"
}
