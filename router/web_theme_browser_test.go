package router_test

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

// The Settings (#338) and Log out (#340) buttons have their text from 700 px
// up. On a phone they are only the icon, still named and large enough to tap.
func TestWebHeaderButtonsBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, _ := newBrowserServer(t, "# Alpha\nSome text.")
	for _, dev := range []struct {
		width, height int
		ratio         float64
		text          bool
	}{
		{320, 568, 2, false},
		{375, 667, 2, false},
		{699, 768, 1, false},
		{700, 768, 1, true},
		{1024, 768, 1, true},
	} {
		t.Run(fmt.Sprintf("%d px", dev.width), func(t *testing.T) {
			d := newDriver(t, wd, dev.width, dev.height, dev.ratio, false)
			check := func(page, button, label, name string) {
				t.Helper()
				d.checkPage(page)
				if got := d.visible(label); got != dev.text {
					t.Errorf("%s: the text of %s shows = %v, want %v", page, name, got, dev.text)
				}
				var b struct {
					Width, Height float64
					Name, Title   string
					Overflow      bool
					Wrapped       []string
				}
				d.execInto(&b, `var el = document.querySelector(`+jsString(button)+`), r = el.getBoundingClientRect();
					var header = document.querySelector(".app-header");
					return {width: r.width, height: r.height, name: el.getAttribute("aria-label"), title: el.title,
						overflow: header.scrollWidth > header.clientWidth,
						wrapped: Array.from(header.querySelectorAll("button")).filter(function (b) {
							var text = document.createRange();
							text.selectNodeContents(b);
							return text.getBoundingClientRect().height > 1.5 * parseFloat(getComputedStyle(b).lineHeight);
						}).map(function (b) { return b.textContent; })}`)
				if b.Width < 44 || b.Height < 44 {
					t.Errorf("%s: %s is %v×%v px, want at least 44×44", page, name, b.Width, b.Height)
				}
				if b.Name != name || b.Title != name {
					t.Errorf("%s: the button is named %q with tooltip %q, want %s", page, b.Name, b.Title, name)
				}
				if b.Overflow {
					t.Errorf("%s: the header overflows", page)
				}
				if len(b.Wrapped) > 0 {
					t.Errorf("%s: header buttons on more than one line: %q", page, b.Wrapped)
				}
			}
			d.open(srv + "/login")
			check("login", "[data-settings-open]", ".settings-label", "Settings")
			d.login(srv)
			check("home", "[data-settings-open]", ".settings-label", "Settings")
			check("home", ".logout-form button", ".logout-label", "Log out")
		})
	}
}

// Log out asks first (#340), once, whether or not a note is open. Cancel stays
// on the page and logged in.
func TestWebLogoutAsksBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	for _, page := range []string{"home", "note", "editor"} {
		t.Run(page, func(t *testing.T) {
			srv, ns := newBrowserServer(t, "# Alpha\nSome text.")
			path := map[string]string{
				"home":   "/",
				"note":   fmt.Sprintf("/note/%d", ns[0].ID),
				"editor": fmt.Sprintf("/note/%d/edit", ns[0].ID),
			}[page]
			d := newDriver(t, wd, 375, 667, 2, false)
			d.login(srv)
			d.open(srv + path)
			d.mark()

			d.click(".logout-form button")
			if got, want := d.alertText(), "Log out? You need an authenticator code to log in again."; got != want {
				t.Errorf("Log out asks %q, want %q", got, want)
			}
			d.call("POST", "/alert/dismiss", map[string]any{}, nil)
			d.waitPath(path)
			d.wantSamePage("Cancel")
			d.open(srv + path)
			d.waitPath(path)

			d.click(".logout-form button")
			d.alertText()
			d.call("POST", "/alert/accept", map[string]any{}, nil)
			d.waitPath("/login")
			d.open(srv + "/")
			d.waitPath("/login?next=/")
		})
	}
}

// The Settings dialog (#270, #338) in a real browser.
func TestWebThemeBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, ns := newBrowserServer(t, "# Alpha\nSome text.")

	t.Run("login page on a phone", func(t *testing.T) {
		d := newDriver(t, wd, 375, 667, 2, false)
		d.open(srv + "/login")
		d.click("[data-settings-open]")
		if !d.visible("#settings") {
			t.Fatal("⚙️ doesn't open the dialog")
		}
		d.checkPage("settings dialog")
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
		if d.visible("#settings") {
			t.Error("t opened the dialog")
		}
		// The dialog by keys alone: Enter opens it, Tab and Space pick, Esc
		// closes.
		d.exec(`document.querySelector("[data-settings-open]").focus()`)
		d.keys("\ue007")
		d.exec(`document.querySelector("[data-theme-choice=dark]").focus()`)
		d.keys("\ue004", "\ue004", " ") // past Scribble, to Rose
		d.wantPicked("light", "rose")
		if !d.visible("#settings") {
			t.Error("picking a style closed the dialog")
		}
		d.keys("\ue00c")
		if d.visible("#settings") {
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

		d.click("[data-settings-open]")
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
		if !d.visible("#settings") {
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
		marked: Array.from(document.querySelectorAll("#settings :is([data-theme-choice], [data-style-choice])[aria-pressed=true]"))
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
