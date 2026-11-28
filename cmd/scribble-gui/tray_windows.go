//go:build windows

package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

// trayPNG is a 64px app icon, rendered from assets/img/icon.svg by make icons.
// On Windows, Fyne's SetSystemTrayIcon runs image.Decode on the resource and
// then ico.Encode, so the tray needs a format the decoder reads properly: our
// icon.ico holds 32bpp BMP entries that decode to a blank image. It must also
// be at most 256px, since the ICO encoder stores width and height as uint8, so
// it cannot take the 512px Icon.png (#183).
//
//go:embed tray.png
var trayPNG []byte

// trayIcon is the system tray icon: the 64px PNG app icon.
func trayIcon() fyne.Resource {
	return fyne.NewStaticResource("tray.png", trayPNG)
}
