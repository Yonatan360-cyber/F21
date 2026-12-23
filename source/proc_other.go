//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"runtime"
)

func hideWindow(c *exec.Cmd) {}

func openURL(url string) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	exec.Command(name, url).Start()
}

func openApp(url string) { openURL(url) }

func browseDialog(kind string) string { return "" }
func phoneState(vid string) string    { return "unknown" }

func runElevated(path string) error {
	return errors.New("התקנת דרייבר נתמכת רק ב-Windows")
}
func freeSpace(path string) int64 { return -1 }
func driverState() string         { return "unknown" }
