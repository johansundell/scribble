//go:build windows

package main

import (
	"bytes"
	"os"
	"testing"
)

// TestTrayPNGDecodesToAVisibleIconOfAtMost256px checks the image itself on
// every platform; this checks Windows uses it (#183).
func TestTrayIconIsTrayPNGOnWindows(t *testing.T) {
	icon := trayIcon()
	if icon.Name() != "tray.png" {
		t.Errorf("tray icon name = %q, want %q", icon.Name(), "tray.png")
	}
	want, err := os.ReadFile("tray.png")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(icon.Content(), want) {
		t.Error("tray icon is not tray.png")
	}
}
