package router_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
)

// The phone checks from #65, in Chrome's phone emulation. They need a
// WebDriver server: SCRIBBLE_WEBDRIVER is its URL (CI starts chromedriver),
// and SCRIBBLE_WEBDRIVER_HOST the name the browser reaches this machine by
// (default 127.0.0.1; host.docker.internal for a browser in Docker). Without
// SCRIBBLE_WEBDRIVER they are skipped.

// phoneNote has the parts that could widen a phone's page, and a task.
var phoneNote = "# A note with wide parts\n#work, see [[Beta]].\n\n- [ ] A task\n\n" +
	"https://example.com/a/very/long/address/that/has/no/spaces/at/all/and/goes/on/and/on/" + strings.Repeat("x", 80) + "\n\n" +
	strings.Repeat("Unbreakable", 12) + "\n\n" +
	"| Column one | Column two | Column three | Column four | Column five | Column six |\n" +
	"|---|---|---|---|---|---|\n" +
	"| some long cell text | some long cell text | some long cell text | some long cell text | some long cell text | some long cell text |\n\n" +
	"```\nfunc aVeryLongLineOfCode() { return strings.Repeat(\"this line is much wider than a phone\", 3) }\n```\n\n" +
	strings.Repeat("A line of text to make the note longer than the screen.\n\n", 40)

func TestWebPhoneBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, n := newPhoneServer(t)
	for _, dev := range []struct {
		name          string
		width, height int
		ratio         float64
	}{
		{"Galaxy S22", 360, 780, 3},
		{"Pixel 10 Pro", 412, 915, 2.625},
		{"Galaxy S22 landscape", 780, 360, 3},
		{"Pixel 10 Pro landscape", 915, 412, 2.625},
	} {
		for _, dark := range []bool{false, true} {
			name := dev.name + " light"
			if dark {
				name = dev.name + " dark"
			}
			t.Run(name, func(t *testing.T) {
				d := newTouchDriver(t, wd, dev.width, dev.height, dev.ratio, dark)
				if got := d.exec(`return matchMedia("(prefers-color-scheme: dark)").matches`); string(got) != fmt.Sprint(dark) {
					t.Fatalf("prefers dark = %s, want %v", got, dark)
				}
				checkPhone(t, d, srv, n)
			})
		}
	}

	// The keyboard leaves a phone in landscape with a strip of screen. The
	// line being typed shows in it, with a few more.
	t.Run("landscape phone with keyboard", func(t *testing.T) {
		d := newTouchDriver(t, wd, 780, 180, 3, false)
		d.login(srv)
		d.open(fmt.Sprintf("%s/note/%d/edit", srv, n.ID))
		d.waitEditor("live")
		d.exec(`document.querySelector(".cm-content").focus()`)
		for range 12 {
			d.keys("\uE015") // Down
		}
		d.waitFor(`var c = document.querySelector(".cm-cursor-primary").getBoundingClientRect();
			return c.top >= Math.max(0, document.querySelector(".note-bar").getBoundingClientRect().bottom) &&
				c.bottom <= document.querySelector(".editor-actions").getBoundingClientRect().top`)
		var room float64
		d.execInto(&room, `return document.querySelector(".editor-actions").getBoundingClientRect().top -
			Math.max(0, document.querySelector(".note-bar").getBoundingClientRect().bottom)`)
		if room < 100 {
			t.Errorf("%v px for the text between the bars, want at least 100", room)
		}
	})

	// A tablet keeps both panes (#381), also when the keyboard makes the
	// screen shorter, with tap targets as large as a phone's.
	for _, dev := range []struct {
		name          string
		width, height int
	}{
		{"tablet portrait", 800, 1280},
		{"tablet landscape", 1280, 800},
		{"tablet portrait with keyboard", 800, 850},
		{"tablet landscape with keyboard", 1280, 400},
	} {
		t.Run(dev.name, func(t *testing.T) {
			d := newTouchDriver(t, wd, dev.width, dev.height, 2, false)
			d.login(srv)
			d.open(fmt.Sprintf("%s/note/%d", srv, n.ID))
			d.checkTwoPanes()
			if !d.visible(`.note-body input[type="checkbox"]`) || !d.visible(".code-copy") {
				t.Error("note: no checkbox or Copy button to check")
			}
			d.checkPage("note")
			d.open(fmt.Sprintf("%s/note/%d/edit", srv, n.ID))
			d.waitEditor("live")
			if !d.visible(".live-task") {
				t.Error("editor: no checkbox to check")
			}
			d.checkPage("editor")
		})
	}

	// With a mouse, from 700 px up, both panes show, as before, also in a
	// short window, and the boxes stay small.
	for _, height := range []int{768, 400} {
		t.Run(fmt.Sprintf("wide, %d high", height), func(t *testing.T) {
			d := newDriver(t, wd, 900, height, 1, false)
			d.login(srv)
			d.open(fmt.Sprintf("%s/note/%d", srv, n.ID))
			d.checkTwoPanes()
			if w, h := d.size(`.note-body input[type="checkbox"]`); w != 28 || h != 28 {
				t.Errorf("the checkbox is %v×%v px with a mouse, want 28×28", w, h)
			}
			if w, h := d.size(".code-copy"); h >= 44 {
				t.Errorf(".code-copy is %v×%v px with a mouse", w, h)
			}
		})
	}
}

// TestPhoneLayoutCondition checks that the scripts use app.css's condition
// for the phone layout (#381).
func TestPhoneLayoutCondition(t *testing.T) {
	const phone = "(width < 700px) or ((width < 1000px) and (height < 500px) and (pointer: coarse))"
	for file, want := range map[string]string{
		"css/app.css": "@media " + phone + " {",
		"js/app.js":   `var PHONE = window.matchMedia("` + phone + `");`,
		"js/live.js":  `var PHONE = window.matchMedia("` + phone + `");`,
	} {
		b, err := os.ReadFile(filepath.Join("..", "assets", filepath.FromSlash(file)))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s has no %s", file, want)
		}
	}
}

// checkTwoPanes checks that the open note's page has the wide layout.
func (d *webDriver) checkTwoPanes() {
	d.t.Helper()
	for _, sel := range []string{".note-list", ".note-view", ".note-actions .wide-only"} {
		if !d.visible(sel) {
			d.t.Errorf("%s is hidden", sel)
		}
	}
	for _, sel := range []string{".back-link", ".more-menu", `[data-filtered="note-new"]`} {
		if d.visible(sel) {
			d.t.Errorf("%s shows", sel)
		}
	}
}

// size returns the size of the first element sel finds.
func (d *webDriver) size(sel string) (width, height float64) {
	d.t.Helper()
	var s struct{ Width, Height float64 }
	d.execInto(&s, `var r = document.querySelector(`+jsString(sel)+`).getBoundingClientRect();
		return {width: r.width, height: r.height}`)
	return s.Width, s.Height
}

func checkPhone(t *testing.T, d *webDriver, srv string, n *notes.Note) {
	// Login.
	d.open(srv + "/login")
	d.checkPage("login")
	d.login(srv)

	// The list, alone.
	list := srv + "/?project=work"
	d.open(list)
	d.checkPage("list")
	if !d.visible(".note-list") || d.visible(".note-view") {
		t.Error("list: want only the list")
	}

	// A note, alone, with its ⋯ menu and the back link.
	d.click(fmt.Sprintf(`.note-list a[href^="/note/%d"]`, n.ID))
	d.waitPath(fmt.Sprintf("/note/%d?project=work", n.ID))
	d.checkPage("note")
	if d.visible(".note-list") || !d.visible(".note-body") {
		t.Error("note: want only the note")
	}
	if d.visible(".more-items") {
		t.Error("note: the ⋯ menu is open")
	}
	// New is one tap away, without going back to the list (#125).
	if !d.visible(`[data-filtered="note-new"]`) {
		t.Error("note: no New in the note bar")
	}
	d.click(".more-menu summary")
	if !d.visible(`[data-filtered="rename-more"]`) || !d.visible(`[data-filtered="delete-more"]`) {
		t.Error("note: ⋯ doesn't show Rename and Delete")
	}
	d.checkPage("note menu")
	d.click(".back-link")
	d.waitPath("/?project=work")

	// The editor: the action bar is on screen, the toolbar one row.
	d.open(fmt.Sprintf("%s/note/%d/edit", srv, n.ID))
	d.waitEditor("live")
	if !d.visible(".live-task") {
		t.Error("editor: no checkbox to check")
	}
	d.checkPage("editor")
	var bar struct{ Top, Bottom, Height, Width, Screen float64 }
	d.execInto(&bar, `var r = document.querySelector(".editor-actions").getBoundingClientRect();
		return {top: r.top, bottom: r.bottom, height: innerHeight, width: r.width, screen: document.documentElement.clientWidth}`)
	if bar.Width != bar.Screen {
		t.Errorf("editor: action bar is %v px wide on a %v px screen", bar.Width, bar.Screen)
	}
	if bar.Top < 0 || bar.Bottom > bar.Height {
		t.Errorf("editor: action bar at %v–%v, screen is %v high", bar.Top, bar.Bottom, bar.Height)
	}
	var rows int
	d.execInto(&rows, `var tops = {};
		document.querySelectorAll(".md-button").forEach(function (b) { tops[Math.round(b.getBoundingClientRect().top)] = 1; });
		return Object.keys(tops).length`)
	if rows != 1 {
		t.Errorf("editor: the toolbar has %d rows, want 1", rows)
	}
	var tabsAbove bool
	d.execInto(&tabsAbove, `return document.querySelector(".md-tabs").getBoundingClientRect().bottom <=
		document.querySelector(".md-toolbar").getBoundingClientRect().top`)
	if !tabsAbove {
		t.Error("editor: Write / Preview are not above the toolbar")
	}
	var fonts []string
	// Not the Image button's file input, which is never shown (#201).
	d.execInto(&fonts, `return Array.from(document.querySelectorAll("input:not([type=hidden]):not([hidden]), select, textarea"))
		.filter(function (el) { return parseFloat(getComputedStyle(el).fontSize) < 16; })
		.map(function (el) { return el.name || el.id; })`)
	if len(fonts) > 0 {
		t.Errorf("editor: fields under 16 px: %v", fonts)
	}

	// Rename.
	d.open(fmt.Sprintf("%s/note/%d/rename", srv, n.ID))
	d.checkPage("rename")
	if !d.visible(".back-link") {
		t.Error("rename: no back link")
	}

	// A share link's page, with its footer link to the repo (#206). Each
	// run shares the note again only if an earlier one hasn't.
	d.open(fmt.Sprintf("%s/note/%d/share", srv, n.ID))
	if d.visible(`button[value="share"]`) {
		d.click(`button[value="share"]`)
		d.waitFor(`return !!document.getElementById("share-url")`)
	}
	var link string
	d.execInto(&link, `return document.getElementById("share-url").value`)
	i := strings.Index(link, "/s/")
	if i < 0 {
		t.Fatalf("share link %q", link)
	}
	d.open(srv + link[i:])
	d.checkPage("share link")
	if !d.visible(".app-footer .footer-link") {
		t.Error("share link: no footer link")
	}
}

// newPhoneServer serves the web app over HTTP to the browser, with
// phoneNote and the note it links to. It returns the URL the browser uses.
func newPhoneServer(t *testing.T) (string, *notes.Note) {
	t.Helper()
	srv, ns := newBrowserServer(t, phoneNote, "# Beta\n#work")
	return srv, ns[0]
}

// newBrowserServer serves the web app over HTTP to the browser, with a note
// for each of bodies. It returns the URL the browser uses.
func newBrowserServer(t *testing.T, bodies ...string) (string, []*notes.Note) {
	t.Helper()
	return newBrowserServerWith(t, nil, bodies...)
}

// newBrowserServerWith is newBrowserServer with opts for the Handler.
func newBrowserServerWith(t *testing.T, opts []handlers.Option, bodies ...string) (string, []*notes.Note) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	a, err := auth.New(auth.Config{
		TOTPKey:    webKey,
		SetupToken: "secret-token",
		Secret:     []byte("0123456789abcdef0123456789abcdef"),
		SessionTTL: time.Hour,
		// Plain HTTP: a browser drops Secure cookies from a host such as
		// host.docker.internal.
		SecureCookie: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "phone.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	var ns []*notes.Note
	for _, body := range bodies {
		n, err := s.CreateNote(context.Background(), body)
		if err != nil {
			t.Fatal(err)
		}
		ns = append(ns, n)
	}
	r := newWebRouter(t, s, a, &testLogger{}, nil, opts...)
	// For TestWebRemindersServiceWorkerBrowser.
	r.GET("/test-sw.js", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/javascript", []byte(testWorker))
	})
	return serveToBrowser(t, r), ns
}

// serveToBrowser serves h and returns its URL as the browser reaches it:
// at SCRIBBLE_WEBDRIVER_HOST when the browser runs in a container.
func serveToBrowser(t *testing.T, h http.Handler) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	host := os.Getenv("SCRIBBLE_WEBDRIVER_HOST")
	if host == "" {
		return srv.URL
	}
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	return "http://" + net.JoinHostPort(host, port)
}

// webDriver is a WebDriver session, driven over its HTTP protocol.
type webDriver struct {
	t       *testing.T
	session string // base URL of the session
}

// newDriver starts a browser with a screen of width×height. Under 700 px it
// is a phone's touch screen, from there up a desktop's, with a mouse.
func newDriver(t *testing.T, base string, width, height int, ratio float64, dark bool) *webDriver {
	t.Helper()
	return startDriver(t, base, width, height, ratio, dark, width < 700)
}

// newTouchDriver is newDriver with a touch screen at any width.
func newTouchDriver(t *testing.T, base string, width, height int, ratio float64, dark bool) *webDriver {
	t.Helper()
	return startDriver(t, base, width, height, ratio, dark, true)
}

func startDriver(t *testing.T, base string, width, height int, ratio float64, dark, touch bool) *webDriver {
	t.Helper()
	args := []string{"--headless=new", "--no-sandbox"}
	if dark {
		args = append(args, "--force-dark-mode")
	}
	caps := map[string]any{"capabilities": map[string]any{"alwaysMatch": map[string]any{
		"browserName": "chrome",
		"goog:chromeOptions": map[string]any{
			"args": args,
			"mobileEmulation": map[string]any{"deviceMetrics": map[string]any{
				"width": width, "height": height, "pixelRatio": ratio, "touch": touch,
			}},
		},
	}}}
	var res struct {
		SessionID string `json:"sessionId"`
	}
	d := &webDriver{t: t, session: strings.TrimSuffix(base, "/") + "/session"}
	d.call("POST", "", caps, &res)
	d.session += "/" + res.SessionID
	t.Cleanup(func() { d.call("DELETE", "", nil, nil) })
	return d
}

// call sends a WebDriver command and decodes its value into out.
func (d *webDriver) call(method, path string, body, out any) {
	d.t.Helper()
	if err := d.try(method, path, body, out); err != nil {
		d.t.Fatal(err)
	}
}

// try is call, returning the error instead of failing the test.
func (d *webDriver) try(method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, d.session+path, r)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("WebDriver %s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	var v struct{ Value json.RawMessage }
	raw, _ := io.ReadAll(res.Body)
	if err := json.Unmarshal(raw, &v); err != nil || res.StatusCode != http.StatusOK {
		return fmt.Errorf("WebDriver %s %s: %d %s", method, path, res.StatusCode, raw)
	}
	if out != nil {
		if err := json.Unmarshal(v.Value, out); err != nil {
			return fmt.Errorf("WebDriver %s %s: %v in %s", method, path, err, v.Value)
		}
	}
	return nil
}

// open loads u. A browser in Docker may be refused for a moment while the
// new port is forwarded to it, so that is tried again.
func (d *webDriver) open(u string) {
	d.t.Helper()
	var err error
	for i := 0; i < 20; i++ {
		err = d.try("POST", "/url", map[string]any{"url": u}, nil)
		if err == nil || !strings.Contains(err.Error(), "ERR_CONNECTION_REFUSED") {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err != nil {
		d.t.Fatal(err)
	}
}

func (d *webDriver) exec(script string, args ...any) json.RawMessage {
	d.t.Helper()
	var out json.RawMessage
	if args == nil {
		args = []any{}
	}
	d.call("POST", "/execute/sync", map[string]any{"script": script, "args": args}, &out)
	return out
}

func (d *webDriver) execInto(out any, script string) {
	d.t.Helper()
	if err := json.Unmarshal(d.exec(script), out); err != nil {
		d.t.Fatalf("%s: %v", script, err)
	}
}

// click taps the element as a user would, so it must be on screen.
func (d *webDriver) click(sel string) {
	d.t.Helper()
	var el map[string]string
	d.call("POST", "/element", map[string]any{"using": "css selector", "value": sel}, &el)
	for _, id := range el {
		d.call("POST", "/element/"+id+"/click", map[string]any{}, nil)
	}
}

func (d *webDriver) visible(sel string) bool {
	d.t.Helper()
	var ok bool
	d.execInto(&ok, `var el = document.querySelector(`+jsString(sel)+`);
		return !!el && el.checkVisibility({visibilityProperty: true})`)
	return ok
}

// waitPath waits until the page is at want (path and query).
func (d *webDriver) waitPath(want string) {
	d.t.Helper()
	var got string
	for i := 0; i < 50; i++ {
		d.execInto(&got, `return location.pathname + location.search`)
		if got == want {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	d.t.Fatalf("at %q, want %q", got, want)
}

// browserLogins has the cookies of the first browser that logged in to each
// test server, by its URL.
var browserLogins sync.Map

// login logs the browser in to srv and leaves it on the home page. A server
// takes a code only once, and the next one is up to 30 s away (#303), so only
// the first browser on a server uses a code. The others get its session.
func (d *webDriver) login(srv string) {
	d.t.Helper()
	d.open(srv + "/login")
	if cookies, ok := browserLogins.Load(srv); ok {
		for _, c := range cookies.([]map[string]any) {
			d.call("POST", "/cookie", map[string]any{"cookie": c}, nil)
		}
		d.open(srv + "/")
		d.waitPath("/")
		return
	}
	d.exec(`document.getElementById("code").value = arguments[0]; document.querySelector(".login-form").requestSubmit()`, auth.Code(webKey, time.Now()))
	d.waitPath("/")
	var cookies []map[string]any
	d.call("GET", "/cookie", nil, &cookies)
	if len(cookies) == 0 {
		d.t.Fatal("no cookie after the login")
	}
	browserLogins.Store(srv, cookies)
}

// checkPage checks that the page doesn't scroll sideways and that every tap
// target on it is at least 44×44 px. Links in a note's text only need the
// height: they flow with the words.
func (d *webDriver) checkPage(page string) {
	d.t.Helper()
	var wide struct{ Scroll, Width float64 }
	d.execInto(&wide, `return {scroll: document.documentElement.scrollWidth, width: innerWidth}`)
	if wide.Scroll > wide.Width {
		d.t.Errorf("%s: scrolls sideways (%v px wide on a %v px screen)", page, wide.Scroll, wide.Width)
	}
	var small []string
	d.execInto(&small, `var small = [];
		document.querySelectorAll("a[href], button, input:not([type=hidden]), select, textarea, summary, [role=button], [role=checkbox]").forEach(function (el) {
			// checkVisibility also leaves out what a closed <details> holds.
			if (!el.checkVisibility({visibilityProperty: true})) return;
			// The live editor's textarea (#301), out of sight and out of reach.
			if (el.getAttribute("aria-hidden") === "true") return;
			var inText = el.tagName === "A" && el.closest(".note-body");
			Array.from(el.getClientRects()).forEach(function (r) {
				if (r.height < 44 || (!inText && r.width < 44)) {
					small.push(el.tagName + " " + JSON.stringify((el.textContent || el.name || "").trim().slice(0, 30)) +
						" " + Math.round(r.width) + "×" + Math.round(r.height));
				}
			});
		});
		return small`)
	for _, s := range small {
		d.t.Errorf("%s: tap target under 44 px: %s", page, s)
	}
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
