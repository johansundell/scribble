package router_test

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

// The Appearance dialog (#270) in a real browser.
func TestWebThemeBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, ns := newBrowserServer(t, "# Alpha\nSome text.")

	t.Run("login page on a phone", func(t *testing.T) {
		d := newDriver(t, wd, 375, 667, 2, false)
		d.open(srv + "/login")
		d.click("[data-appearance-open]")
		if !d.visible("#appearance") {
			t.Fatal("🎨 doesn't open the dialog")
		}
		d.checkPage("appearance dialog")
		d.wantPicked("system", "scribble")
		if d.nunito() != 0 {
			t.Error("the dialog's previews fetch the rounded font")
		}
		// The code field is in the style's font too.
		d.click("[data-style-choice=paper]")
		var font bool
		d.execInto(&font, `return getComputedStyle(document.getElementById("code")).fontFamily === getComputedStyle(document.body).fontFamily`)
		if !font {
			t.Error("the code field is not in the style's font")
		}
		// Each preview shows its own style, not the page's.
		var colours []string
		d.execInto(&colours, `return Array.from(document.querySelectorAll(".style-preview"))
			.map(function (p) { return getComputedStyle(p).backgroundColor + getComputedStyle(p.lastChild).backgroundColor; })`)
		slices.Sort(colours)
		if n := len(slices.Compact(colours)); n != len(styleNames) {
			t.Errorf("%d different previews, want %d", n, len(styleNames))
		}
	})

	t.Run("keyboard", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		// t and Alt+T cycle the theme, without the dialog.
		for i, want := range []string{"light", "dark", "system", "light"} {
			d.exec(`document.body.dispatchEvent(new KeyboardEvent("keydown", {key: "t", code: "KeyT", altKey: arguments[0], bubbles: true}))`, i%2 == 1)
			d.wantPicked(want, "scribble")
		}
		if d.visible("#appearance") {
			t.Error("t opened the dialog")
		}
		// The dialog by keys alone: Enter opens it, Tab and Space pick, Esc
		// closes.
		d.exec(`document.querySelector("[data-appearance-open]").focus()`)
		d.keys("\ue007")
		d.exec(`document.querySelector("[data-theme-choice=dark]").focus()`)
		d.keys("\ue004", "\ue004", " ") // past Scribble, to Rose
		d.wantPicked("light", "rose")
		if !d.visible("#appearance") {
			t.Error("picking a style closed the dialog")
		}
		d.keys("\ue00c")
		if d.visible("#appearance") {
			t.Error("Esc doesn't close the dialog")
		}
	})

	t.Run("pick and keep", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		page := fmt.Sprintf("%s/note/%d", srv, ns[0].ID)
		d.open(page)
		plain := d.background()

		// Another tab, which follows.
		var first string
		var other struct{ Handle string }
		d.call("GET", "/window", nil, &first)
		d.call("POST", "/window/new", map[string]any{"type": "tab"}, &other)
		d.window(other.Handle)
		d.open(srv + "/")
		d.window(first)

		d.click("[data-appearance-open]")
		d.click("[data-style-choice=mint]")
		d.wantPicked("system", "mint")
		light := d.background()
		if light == plain {
			t.Error("Mint has Scribble's background")
		}
		var placeholder bool
		d.execInto(&placeholder, `return getComputedStyle(document.querySelector(".search-field"), "::placeholder").color ===
			getComputedStyle(document.querySelector(".app-tagline")).color`)
		if !placeholder {
			t.Error("the search box's placeholder is not in the style's muted colour")
		}
		d.click("[data-theme-choice=dark]")
		d.wantPicked("dark", "mint")
		if d.background() == light {
			t.Error("dark Mint has light Mint's background")
		}
		if !d.visible("#appearance") {
			t.Error("the dialog closed after a pick")
		}
		d.waitFor(`return performance.getEntriesByType("resource").some(function (e) { return e.name.includes("/nunito/"); })`)
		dark := d.background()

		d.window(other.Handle)
		d.waitFor(`return document.documentElement.dataset.style === "mint" && document.documentElement.dataset.theme === "dark"`)
		d.wantPicked("dark", "mint")
		d.window(first)

		// Kept on a reload, and on the help page.
		for _, u := range []string{page, srv + "/help"} {
			d.open(u)
			if got := d.background(); got != dark {
				t.Errorf("%s: background %s, want Mint's %s", u, got, dark)
			}
			d.wantBars()
		}
		// The link-gone page keeps the default look.
		d.open(srv + "/s/nope")
		if got := d.background(); got != plain {
			t.Errorf("share page: background %s, want %s", got, plain)
		}
		if d.nunito() != 0 {
			t.Error("the share page fetches the rounded font")
		}

		// A link made now is in Mint for good (#323): not in the style picked
		// later, nor in the pinned dark theme.
		d.open(page + "/share")
		d.click("button[value=share]")
		d.waitFor(`return !!document.getElementById("share-url")`)
		var link string
		d.execInto(&link, `return document.getElementById("share-url").value`)
		d.exec(`localStorage.setItem("style", "terminal")`)
		d.open(link)
		if got := d.background(); got != light {
			t.Errorf("shared from Mint: background %s, want %s", got, light)
		}

		// An unknown style is Scribble.
		d.exec(`localStorage.setItem("style", "no such style"); localStorage.removeItem("theme")`)
		d.open(page)
		d.wantPicked("system", "scribble")
		var bare bool
		if d.execInto(&bare, `return !("style" in document.documentElement.dataset)`); !bare {
			t.Error("an unknown style is set on the page")
		}
		if got := d.background(); got != plain {
			t.Errorf("unknown style: background %s, want %s", got, plain)
		}
	})
}

// wantPicked checks the look on <html>, the dialog's marks and the bars.
func (d *webDriver) wantPicked(theme, style string) {
	d.t.Helper()
	var got struct {
		Theme  string
		Marked []string
	}
	d.execInto(&got, `return {
		theme: document.documentElement.dataset.theme || "system",
		marked: Array.from(document.querySelectorAll("#appearance :is([data-theme-choice], [data-style-choice])[aria-pressed=true]"))
			.map(function (b) { return b.dataset.themeChoice || b.dataset.styleChoice; }),
	}`)
	if got.Theme != theme || !slices.Equal(got.Marked, []string{theme, style}) {
		d.t.Errorf("look %+v, want %s and %s", got, theme, style)
	}
	d.wantBars()
}

// wantBars checks that theme-color is the header's colour.
func (d *webDriver) wantBars() {
	d.t.Helper()
	var ok bool
	d.execInto(&ok, `var header = getComputedStyle(document.querySelector(".app-header")).backgroundColor;
		return Array.from(document.querySelectorAll("meta[name=theme-color]")).every(function (m) { return m.content === header; })`)
	if !ok {
		d.t.Error("theme-color is not the header's colour")
	}
}

func (d *webDriver) background() string {
	d.t.Helper()
	var c string
	d.execInto(&c, `return getComputedStyle(document.body).backgroundColor`)
	return c
}

// nunito is how many files of the rounded font the page fetched. It gives
// the browser a moment to ask for them.
func (d *webDriver) nunito() int {
	d.t.Helper()
	time.Sleep(300 * time.Millisecond)
	var n int
	d.execInto(&n, `return performance.getEntriesByType("resource").filter(function (e) { return e.name.includes("/nunito/"); }).length`)
	return n
}

func (d *webDriver) window(handle string) {
	d.t.Helper()
	d.call("POST", "/window", map[string]any{"handle": handle}, nil)
}
