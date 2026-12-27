package router_test

import (
	"os"
	"strings"
	"testing"
)

// The Shared links page (#324) in Chrome: it fits a phone, Copy link copies,
// and Stop sharing asks first.
func TestWebSharedLinksBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	title := "A shared note with a very long title that cannot fit on one phone line " + strings.Repeat("x", 60)

	for _, size := range []struct {
		name string
		w, h int
	}{{"phone", 375, 667}, {"wide", 1024, 768}} {
		t.Run(size.name, func(t *testing.T) {
			srv, ns := newBrowserServer(t, "# "+title, "# Beta")
			d := newDriver(t, wd, size.w, size.h, 1, false)
			d.login(srv)
			for _, n := range ns {
				d.open(srv + notePath(n) + "/share")
				d.click(`button[value="share"]`)
				d.waitFor(`return !!document.getElementById("share-url")`)
			}

			d.open(srv + "/")
			d.checkPage("list")
			d.click(`[data-filtered="shared"]`)
			d.waitPath("/shared")
			d.checkPage("shared links")
			if got := d.visible(".note-list"); got != (size.name == "wide") {
				t.Errorf("note list visible = %v", got)
			}

			d.click(".shared-row [data-copy]")
			d.wantText(".shared-row [data-copied]", "Copied")

			// Cancel keeps the link; OK stops it.
			d.click(".shared-row button.danger")
			if got := d.alertText(); !strings.HasPrefix(got, "Stop sharing 'A shared note") {
				t.Errorf("Stop sharing asks %q", got)
			}
			d.call("POST", "/alert/dismiss", map[string]any{}, nil)
			d.waitFor(`return document.querySelectorAll(".shared-row").length === 2`)
			d.click(".shared-row button.danger")
			d.alertText()
			d.call("POST", "/alert/accept", map[string]any{}, nil)
			d.waitFor(`return document.querySelectorAll(".shared-row").length === 1`)
			d.wantText(".note-notice", "Stopped sharing 'A shared note")
			d.checkPage("shared links after a stop")
		})
	}
}
