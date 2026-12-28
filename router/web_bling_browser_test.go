package router_test

import (
	"os"
	"strings"
	"testing"
)

// TestWebBlingBrowser checks Bling (#334) in Chrome: the burst when a task is
// ticked, and that it stays away where it must. It needs a WebDriver server,
// as TestWebPhoneBrowser does.
func TestWebBlingBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, ns := newBrowserServer(t, "# List\n- [ ] one\n- [ ] two\n- [ ] three")
	page := srv + notePath(ns[0])

	// watch counts the bursts and pops the page shows from now on.
	watch := func(d *webDriver) {
		d.t.Helper()
		d.exec(`window.bursts = window.pops = 0;
			document.addEventListener("animationstart", function (e) { if (e.animationName === "bling-pop") pops++; });
			new MutationObserver(function (ms) {
				ms.forEach(function (m) { m.addedNodes.forEach(function (n) { if (n.className === "bling") bursts++; }); });
			}).observe(document.body, {childList: true})`)
	}
	// want waits until the last burst is over, then checks how many there were.
	want := func(d *webDriver, step string, bursts int) {
		d.t.Helper()
		if bursts > 0 {
			d.waitFor(`return pops > 0`)
		}
		// Two frames, so that a pop which should not be there has started.
		d.exec(`window.settled = false; requestAnimationFrame(function () { requestAnimationFrame(function () { settled = true; }); })`)
		d.waitFor(`return settled && !document.querySelector(".bling, .bling-pop")`)
		var got struct{ Bursts, Pops int }
		d.execInto(&got, `var g = {bursts: bursts, pops: pops}; bursts = pops = 0; return g`)
		if got.Bursts != bursts || got.Pops != bursts {
			d.t.Errorf("%s: %d bursts and %d pops, want %d of each", step, got.Bursts, got.Pops, bursts)
		}
	}
	atRevision := func(d *webDriver, rev string) {
		d.t.Helper()
		d.waitFor(`return document.querySelector("[data-tasks]").dataset.revision === "` + rev + `"`)
	}
	box := func(task string) string { return `.note-body [data-task="` + task + `"]` }
	wantPressed := func(d *webDriver, choice string) {
		d.t.Helper()
		d.waitFor(`return Array.from(document.querySelectorAll("[data-bling-choice][aria-pressed=true]"))
			.map(function (b) { return b.dataset.blingChoice; }).join() === "` + choice + `"`)
	}

	// wantCentred ticks the first box that matches sel and checks that the
	// burst starts in the middle of the box as it is drawn, which is smaller
	// than the area to click.
	wantCentred := func(d *webDriver, sel string) {
		d.t.Helper()
		var off struct{ X, Y float64 }
		d.execInto(&off, `var box = document.querySelector(`+jsString(sel)+`), r = box.getBoundingClientRect();
			var drawn = parseFloat(getComputedStyle(box, "::before").width);
			box.click();
			var at = document.querySelector(".bling").getBoundingClientRect();
			return {x: at.left - r.left - drawn / 2, y: at.top - r.top - r.height / 2}`)
		if max(off.X, -off.X, off.Y, -off.Y) > 1 {
			d.t.Errorf("%s: the burst starts %+v px from the middle of the box", sel, off)
		}
	}

	var link string
	t.Run("note", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		d.open(page)
		watch(d)

		// On until it is turned off.
		wantPressed(d, "on")
		d.click(box("0"))
		atRevision(d, "2")
		want(d, "nothing picked", 1)
		d.click(box("0"))
		atRevision(d, "3")

		// Another tab, which follows.
		var first string
		var other struct{ Handle string }
		d.call("GET", "/window", nil, &first)
		d.call("POST", "/window/new", map[string]any{"type": "tab"}, &other)
		d.window(other.Handle)
		d.open(srv + "/")
		d.window(first)
		d.click("[data-appearance-open]")
		d.click("[data-bling-choice=off]")
		wantPressed(d, "off")
		if d.visible(".bling-note") {
			t.Error("the dialog speaks of reduced motion, which is not on")
		}
		d.click("#appearance form button")
		d.window(other.Handle)
		wantPressed(d, "off")
		d.window(first)

		// Kept on a reload.
		d.open(page)
		wantPressed(d, "off")
		watch(d)
		d.click(box("0"))
		atRevision(d, "4")
		want(d, "turned off", 0)
		d.click(box("0"))
		atRevision(d, "5")

		// On again. The burst starts before the save is answered, and nothing
		// in it can be clicked or read out.
		d.click("[data-appearance-open]")
		d.click("[data-bling-choice=on]")
		wantPressed(d, "on")
		d.click("#appearance form button")
		var burst struct {
			Revision, Hidden, Pointer string
			Particles                 int
		}
		d.execInto(&burst, `var box = document.querySelector('[data-task="0"]');
			box.click();
			var b = document.querySelector(".bling");
			return {
				revision: document.querySelector("[data-tasks]").dataset.revision,
				hidden: b.getAttribute("aria-hidden"),
				pointer: getComputedStyle(b).pointerEvents,
				particles: b.children.length,
			}`)
		if burst.Revision != "5" || burst.Hidden != "true" || burst.Pointer != "none" || burst.Particles == 0 {
			t.Errorf("burst %+v", burst)
		}
		atRevision(d, "6")
		want(d, "a tick", 1)
		d.click(box("0"))
		atRevision(d, "7")
		want(d, "an untick", 0)

		// The space bar.
		d.exec(`document.querySelector('[data-task="0"]').focus()`)
		d.keys(" ")
		atRevision(d, "8")
		want(d, "the space bar", 1)

		// Two in a row: a burst each, and both are saved.
		wantCentred(d, box("1"))
		d.exec(`document.querySelector('[data-task="2"]').click()`)
		atRevision(d, "10")
		want(d, "two in a row", 2)

		// A failed save still changes the box back and says why.
		d.click(box("0"))
		atRevision(d, "11")
		d.exec(`window.fetch = function () { return Promise.reject(new TypeError("offline")); }`)
		d.click(box("0"))
		d.wantText(".task-error", "can't be reached")
		d.waitFor(`return !document.querySelector('[data-task="0"]').checked`)
		want(d, "a failed save", 1)

		d.open(page + "/share")
		d.click(`button[value="share-edit"]`)
		d.waitFor(`return !!document.getElementById("edit-url")`)
		d.execInto(&link, `return document.getElementById("edit-url").value`)
		link = srv + link[strings.Index(link, "/e/"):]
	})
	if link == "" {
		t.Fatal("no edit link")
	}

	t.Run("live editor on a phone", func(t *testing.T) {
		d := newDriver(t, wd, 375, 667, 2, false)
		d.login(srv)
		d.exec(`localStorage.setItem("bling", "on")`)
		d.open(page + "/edit")
		d.waitEditor("live")
		watch(d)
		wantCentred(d, ".live-task")
		d.wantValue("# List\n- [x] one\n- [x] two\n- [x] three")
		want(d, "a click", 1)
		d.click(".live-task")
		d.wantValue("# List\n- [ ] one\n- [x] two\n- [x] three")
		want(d, "an unticking click", 0)

		// Typed between the brackets.
		d.exec(`var t = document.getElementById("note-text"); t.value = "# List\n- [] four"; t.dispatchEvent(new Event("input"))`)
		d.selectText("] four", 0)
		d.typeText("x")
		d.wantValue("# List\n- [x] four")
		d.waitFor(`return !!document.querySelector('.live-task[aria-checked="true"]')`)
		want(d, "typing x", 0)
	})

	t.Run("reduced motion", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		d.exec(`localStorage.setItem("bling", "on")`)
		d.call("POST", "/goog/cdp/execute", map[string]any{"cmd": "Emulation.setEmulatedMedia", "params": map[string]any{
			"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}},
		}}, nil)
		d.open(page)
		watch(d)
		d.click(box("0"))
		atRevision(d, "12")
		want(d, "reduced motion", 0)
		d.click("[data-appearance-open]")
		wantPressed(d, "on")
		if !d.visible(".bling-note") {
			t.Error("the dialog doesn't say why there is no burst")
		}

		// An edit link's page, off and on again.
		d.open(link)
		watch(d)
		d.click(box("0"))
		atRevision(d, "13")
		d.click(box("0"))
		atRevision(d, "14")
		want(d, "reduced motion on an edit link", 0)
	})

	// Always on there (#336), whatever the browser has saved for the app.
	t.Run("edit link", func(t *testing.T) {
		d := newDriver(t, wd, 375, 667, 2, true)
		d.login(srv)
		d.exec(`localStorage.setItem("bling", "off")`)
		d.open(link)
		watch(d)
		d.click(box("0"))
		atRevision(d, "15")
		want(d, "an untick of the note", 0)
		d.click(box("0"))
		atRevision(d, "16")
		want(d, "a tick of the note", 1)

		d.open(link + "/edit")
		d.waitEditor("live")
		watch(d)
		d.click(".live-task")
		want(d, "an untick in the editor", 0)
		d.click(".live-task")
		d.wantValue("# List\n- [x] one\n- [x] two\n- [x] three")
		want(d, "a tick in the editor", 1)
	})
}
