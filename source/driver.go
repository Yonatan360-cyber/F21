package main

import "strings"

// hasMtkDriver reports whether `pnputil /enum-drivers` output lists a
// MediaTek (VCOM / preloader) driver package.
func hasMtkDriver(pnputilOut string) bool {
	low := strings.ToLower(pnputilOut)
	return strings.Contains(low, "mediatek") || strings.Contains(low, "usbvcom") || strings.Contains(low, "mtkusb")
}
