package router_test

import (
	"os"
	"strings"
	"testing"
)

// TestWebTickBrowser ticks tasks in Chrome (#329): in a row and by keyboard,
// on an outdated page, with the save failing and with the login ended. It
// needs a WebDriver server, as TestWebPhoneBrowser does.
func TestWebTickBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	long := strings.Repeat("A line of text.\n\n", 60)
	srv, ns := newBrowserServer(t, "# List\n"+long+"- [ ] one **bold**\n  - [ ] two\n- [x] three", "# Other\n- [ ] four")
	note, other := ns[0], ns[1]

	box := func(task string) string { return `.note-body [data-task="` + task + `"]` }
	checked := func(d *webDriver, task string, want bool) {
		t.Helper()
		var got bool
		d.execInto(&got, `return document.querySelector(`+jsString(box(task))+`).checked`)
		if got != want {
			t.Errorf("task %s is ticked: %v, want %v", task, got, want)
		}
	}
	atRevision := func(d *webDriver, rev string) {
		t.Helper()
		d.waitFor(`return document.querySelector("[data-tasks]").dataset.revision === "` + rev + `"`)
	}
	// source is the note's Markdown, as its editor gets it.
	source := func(d *webDriver, path string) string {
		t.Helper()
		var got string
		d.execInto(&got, `var x = new XMLHttpRequest(); x.open("GET", `+jsString(path+"/edit")+`, false); x.send();
			return new DOMParser().parseFromString(x.responseText, "text/html").querySelector("textarea").value`)
		return got
	}
	// post sends form, a JavaScript object, behind the back of the page on show.
	post := func(d *webDriver, path, form string) {
		t.Helper()
		var status int
		d.execInto(&status, `var x = new XMLHttpRequest(); x.open("POST", `+jsString(path)+`, false);
			x.setRequestHeader("Content-Type", "application/x-www-form-urlencoded");
			x.send(new URLSearchParams(`+form+`).toString()); return x.status`)
		if status != 200 {
			t.Fatalf("POST %s = %d", path, status)
		}
	}

	var link string
	t.Run("note", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		// By way of the other note, so nav.js brings tasks.js or its event.
		d.open(srv + notePath(other))
		d.click(`.note-items a[href="` + notePath(note) + `"]`)
		d.waitPath(notePath(note))
		d.waitFor(`var b = document.querySelector('[data-task="2"]'); return !!b && !b.disabled`)

		var names []string
		d.execInto(&names, `return Array.from(document.querySelectorAll(".note-body [data-task]")).map(function (b) { return b.getAttribute("aria-label"); })`)
		if strings.Join(names, "|") != "one bold|two|three" {
			t.Errorf("names %q", names)
		}
		var cursor string
		d.execInto(&cursor, `return getComputedStyle(document.querySelector('[data-task="0"]')).cursor`)
		if cursor != "pointer" {
			t.Errorf("cursor %q over a box", cursor)
		}

		// Three in a row, faster than they are saved, without a reload or a scroll.
		var stayed struct{ Before, After float64 }
		d.execInto(&stayed, `window.samepage = true;
			var pane = document.querySelector(".note-view");
			pane.scrollTop = pane.scrollHeight;
			var before = pane.scrollTop;
			["0", "1", "2"].forEach(function (i) { document.querySelector('[data-task="' + i + '"]').click(); });
			return {before: before, after: pane.scrollTop}`)
		atRevision(d, "4")
		checked(d, "0", true)
		checked(d, "1", true)
		checked(d, "2", false)
		var after float64
		d.execInto(&after, `return window.samepage ? document.querySelector(".note-view").scrollTop : -1`)
		if stayed.Before == 0 || after != stayed.Before {
			t.Errorf("scrolled from %v to %v", stayed.Before, after)
		}
		d.wantText(".note-meta", "Revision 4")
		d.wantText(`[data-filtered="history"]`, "History (r4)")
		if got := source(d, notePath(note)); got != "# List\n"+long+"- [x] one **bold**\n  - [x] two\n- [ ] three" {
			t.Errorf("saved %q", got)
		}

		// The space bar, with the focus staying on the box.
		d.exec(`document.querySelector('[data-task="2"]').focus()`)
		var el map[string]string
		d.call("GET", "/element/active", nil, &el)
		for _, id := range el {
			d.call("POST", "/element/"+id+"/value", map[string]any{"text": " "}, nil)
		}
		atRevision(d, "5")
		checked(d, "2", true)
		var focused bool
		d.execInto(&focused, `return document.activeElement.dataset.task === "2"`)
		if !focused {
			t.Error("the box lost the focus")
		}

		// A failed save changes the box back and says why, in sight.
		d.exec(`window.realFetch = fetch; window.fetch = function () { return Promise.reject(new TypeError("offline")); }`)
		d.click(box("2"))
		d.waitFor(`return !document.querySelector(".task-error").hidden`)
		d.wantText(".task-error", "can't be reached")
		checked(d, "2", true)
		var inSight bool
		d.execInto(&inSight, `document.querySelector(".note-view").scrollTop = 0;
			var r = document.querySelector(".task-error").getBoundingClientRect(); return r.top >= 0 && r.bottom <= innerHeight`)
		if !inSight {
			t.Error("the message is out of sight")
		}
		// The next one that is saved takes the message away.
		d.exec(`window.fetch = window.realFetch`)
		d.click(box("2"))
		atRevision(d, "6")
		d.waitFor(`return document.querySelector(".task-error").hidden`)

		// Changed elsewhere: nothing is saved, and the latest version shows.
		post(d, notePath(note)+"/edit", `{body: "# List\n- [ ] new\n- [ ] one", revision: "6", action: "done"}`)
		d.click(box("0"))
		d.wantText(".task-error", "changed elsewhere")
		atRevision(d, "7")
		checked(d, "0", false)
		// And can be ticked.
		d.click(box("1"))
		atRevision(d, "8")
		if got := source(d, notePath(note)); got != "# List\n- [ ] new\n- [x] one" {
			t.Errorf("saved %q", got)
		}

		d.open(srv + notePath(note) + "/share")
		d.click(`button[value="share-edit"]`)
		d.waitFor(`return !!document.getElementById("edit-url")`)
		d.execInto(&link, `return document.getElementById("edit-url").value`)
		link = srv + link[strings.Index(link, "/e/"):]

		// One save fails between others: its message stays, and each box shows
		// what was saved. Task 0 fails to be ticked; task 1 goes off, on, off.
		d.open(srv + notePath(note))
		d.exec(`var real = fetch, n = 0;
			window.fetch = function (u, o) { return n++ === 0 ? Promise.reject(new TypeError("offline")) : real(u, o); };
			["0", "1", "1", "1"].forEach(function (i) { document.querySelector('[data-task="' + i + '"]').click(); });`)
		atRevision(d, "11")
		d.wantText(".task-error", "can't be reached")
		checked(d, "0", false)
		checked(d, "1", false)
		// The first tick of a box fails and the later ones are saved.
		d.exec(`var real = fetch, n = 0;
			window.fetch = function (u, o) { return n++ === 0 ? Promise.reject(new TypeError("offline")) : real(u, o); };
			for (var i = 0; i < 3; i++) document.querySelector('[data-task="1"]').click();`)
		atRevision(d, "12")
		checked(d, "1", true)

		// Another note was opened before the save failed: it says so there.
		d.exec(`window.fetch = (function (real) { return function (u, o) {
				if (!o || o.method !== "POST") return real(u, o);
				return new Promise(function (_, no) { window.failNow = function () { no(new TypeError("offline")); }; });
			}; })(window.fetch);`)
		d.click(box("0"))
		d.click(`.note-items a[href="` + notePath(other) + `"]`)
		d.waitPath(notePath(other))
		d.exec(`failNow()`)
		d.waitFor(`return !document.querySelector(".task-error").hidden`)
		d.wantText(".task-error", "in the note you left")

		// The login ended.
		d.open(srv + notePath(note))
		d.call("DELETE", "/cookie", nil, nil)
		d.click(box("0"))
		d.waitFor(`return !document.querySelector(".task-error").hidden`)
		d.wantText(".task-error", "session has ended")
		checked(d, "0", false)
	})
	if link == "" {
		t.Fatal("no edit link")
	}

	t.Run("edit link on a phone", func(t *testing.T) {
		d := newDriver(t, wd, 375, 667, 2, true)
		d.login(srv) // to stop the link below; the page itself needs no login
		d.open(link)
		d.checkPage("edit link")
		d.click(box("0"))
		atRevision(d, "13")
		checked(d, "0", true)

		// Stopped since: it says so.
		post(d, notePath(note)+"/share", `{action: "unshare-edit"}`)
		d.click(box("0"))
		d.waitFor(`return !document.querySelector(".task-error").hidden`)
		d.wantText(".task-error", "no longer works")
		checked(d, "0", true)
		d.checkPage("edit link with a message")
	})
}
