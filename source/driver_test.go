package main

import "testing"

func TestHasMtkDriver(t *testing.T) {
	with := "Published Name:     oem42.inf\r\nOriginal Name:      cdc-acm.inf\r\nProvider Name:      MediaTek Inc.\r\nClass Name:         Ports (COM & LPT)\r\n"
	without := "Published Name:     oem1.inf\r\nOriginal Name:      netwtw.inf\r\nProvider Name:      Intel Corporation\r\n"
	if !hasMtkDriver(with) {
		t.Error("MediaTek provider must be detected")
	}
	if !hasMtkDriver("Provider Name: MTK\nOriginal Name: usbvcom.inf") {
		t.Error("usbvcom must be detected")
	}
	if hasMtkDriver(without) {
		t.Error("false positive")
	}
	if hasMtkDriver("") {
		t.Error("empty output is not a driver")
	}
}
