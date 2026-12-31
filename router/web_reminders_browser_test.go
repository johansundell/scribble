package router_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/handlers"
)

// cdp sends the browser a DevTools command.
func (d *webDriver) cdp(cmd string, params map[string]any) {
	d.t.Helper()
	d.call("POST", "/goog/cdp/execute", map[string]any{"cmd": cmd, "params": params}, nil)
}

// clockAt makes pages opened from now on see the local time at, which stands
// still, in Stockholm. at is in the future, as the server has the real time.
func (d *webDriver) clockAt(at string) {
	d.t.Helper()
	d.cdp("Emulation.setTimezoneOverride", map[string]any{"timezoneId": "Europe/Stockholm"})
	d.cdp("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `(function () {
		var Real = window.RealDate || Date;
		window.RealDate = Real;
		var now = new Real(` + jsString(at) + `).getTime();
		window.Date = class extends Real {
			constructor(...args) { if (args.length) { super(...args); } else { super(now); } }
			static now() { return now; }
		};
	})()`})
}

// fakePush stands in for the browser's push service, which a test can't
// reach, on the open page.
func (d *webDriver) fakePush() {
	d.t.Helper()
	d.exec(`PushManager.prototype.subscribe = function (options) {
		if (!options.userVisibleOnly || options.applicationServerKey !== "push-key") return Promise.reject(new Error("options"));
		return Promise.resolve({endpoint: "https://push.test/browser", toJSON: function () { return {keys: {
			p256dh: "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
			auth: "BTBZMqHH6r4Tts7J_aSIgg"}}; }});
	};`)
}

func (d *webDriver) permission(state string) {
	d.t.Helper()
	d.call("POST", "/permissions", map[string]any{"descriptor": map[string]any{"name": "notifications"}, "state": state}, nil)
}

func newRemindersDriver(t *testing.T) (d *webDriver, srv, note string) {
	t.Helper()
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, ns := newBrowserServerWith(t, []handlers.Option{handlers.WithReminders("push-key")}, "# Water the plants\ntext", "# Beta")
	d = newDriver(t, wd, 412, 915, 2.625, false)
	d.login(srv)
	if string(d.exec(`return isSecureContext`)) != "true" {
		t.Skip("service workers need the browser to reach the test on localhost")
	}
	return d, srv, notePath(ns[0])
}

func TestWebRemindersBrowser(t *testing.T) {
	d, srv, note := newRemindersDriver(t)
	d.clockAt("2040-06-01T16:00:00+02:00")

	// From the note's More menu to the pane, which first offers notifications.
	d.open(srv + note)
	d.click(".more-menu summary")
	d.checkPage("note menu")
	d.click(`[data-filtered="remind-more"]`)
	d.waitPath(note + "/remind")
	d.checkPage("pane without notifications")
	if d.visible(".remind-form") {
		t.Error("a reminder can be set with no device on")
	}

	d.permission("denied")
	d.fakePush()
	d.click("[data-notify-on]")
	d.waitFor(`return document.querySelector(".remind [data-notify-status]").textContent.startsWith("Notifications are blocked.")`)

	d.permission("granted")
	d.click("[data-notify-on]")
	d.waitFor(`return !!document.querySelector(".remind-form")`)
	if d.visible("[data-notify-on]") {
		t.Error("still offers notifications after they were turned on")
	}
	d.checkPage("pane")

	// The quick choices and the picker, in the phone's local time.
	due := func(want string) {
		t.Helper()
		d.waitFor(`return !!document.querySelector('.remind-row time[datetime="` + want + `"]')`)
	}
	d.click(`[data-remind="hour"]`)
	due("2040-06-01T15:00:00Z")
	d.click(`[data-remind="evening"]`)
	due("2040-06-01T16:00:00Z")
	d.click(`[data-remind="morning"]`)
	due("2040-06-02T06:00:00Z")
	d.exec(`document.getElementById("remind-at").value = "2040-07-01T09:30"`)
	d.click(".remind-form button[type=submit]")
	due("2040-07-01T07:30:00Z")
	d.checkPage("pane with reminders")
	var shown string
	d.execInto(&shown, `return document.querySelector(".remind-row time").textContent`)
	if strings.Contains(shown, "UTC") || !(strings.Contains(shown, "17:00") || strings.Contains(shown, "5:00")) {
		t.Errorf("the first reminder shows %q, want the local 17:00", shown)
	}

	// A time in the past is refused before it is sent.
	d.exec(`var p = document.getElementById("remind-at"); p.value = "2040-06-01T15:59"; p.dispatchEvent(new Event("input"))`)
	if string(d.exec(`return document.querySelector(".remind-form").checkValidity()`)) != "false" {
		t.Error("the form takes a time in the past")
	}

	d.open(srv + "/")
	d.checkPage("list")
	if !d.visible(".remind-badge") {
		t.Error("no ⏰ in the list")
	}
	d.open(srv + note + "/remind")
	for i := 3; i >= 0; i-- {
		d.click(".remind-row button")
		d.waitFor(`return document.querySelectorAll(".remind-row").length === ` + string(rune('0'+i)))
	}

	// Close to 18:00, "this evening" is gone.
	for at, want := range map[string]bool{"2040-06-01T17:29:00+02:00": true, "2040-06-01T17:30:00+02:00": false} {
		d.clockAt(at)
		d.open(srv + note + "/remind")
		if got := d.visible(`[data-remind="evening"]`); got != want {
			t.Errorf("at %s, this evening shows = %v, want %v", at, got, want)
		}
	}

	// The switch in Settings.
	d.click("[data-settings-open]")
	d.checkPage("settings")
	d.click(`[data-notify-choice="off"]`)
	d.waitFor(`return !!document.querySelector("[data-notify-on]")`)
	d.open(srv + "/")
	d.fakePush()
	d.click("[data-settings-open]")
	d.click(`[data-notify-choice="on"]`)
	d.waitFor(`return document.querySelector('[data-notify-choice="on"]').getAttribute("aria-pressed") === "true"`)
}

// A repeating reminder and its Done box, in the pane and on the note.
func TestWebRemindersRepeatBrowser(t *testing.T) {
	d, srv, note := newRemindersDriver(t)
	d.clockAt("2040-06-01T16:00:00+02:00") // a Friday
	d.permission("granted")
	d.open(srv + note + "/remind")
	d.fakePush()
	d.click("[data-notify-on]")
	d.waitFor(`return !!document.querySelector(".remind-form")`)

	// Repeat applies to the quick choices and to the picker.
	set := func(repeat, send, label, due string) {
		t.Helper()
		d.exec(`document.getElementById("remind-repeat").value = ` + jsString(repeat) + `;
			document.getElementById("remind-at").value = "2040-07-01T09:30"`)
		d.click(send)
		d.waitFor(`return Array.from(document.querySelectorAll(".remind-row")).some(function (row) {
			return row.textContent.includes(` + jsString(label) + `) && row.querySelector('time[datetime="` + due + `"]');
		})`)
	}
	set("day", `[data-remind="morning"]`, "Every day", "2040-06-02T06:00:00Z")
	set("month", ".remind-form button[type=submit]", "Every month", "2040-07-01T07:30:00Z")
	d.checkPage("pane with repeating reminders")
	var next string
	d.execInto(&next, `return document.querySelector(".remind-row time").textContent`)
	if !strings.Contains(next, "Sat") || !strings.Contains(next, "08:00") || strings.Contains(next, "UTC") {
		t.Errorf("next shows %q, want Saturday at the local 08:00", next)
	}

	// On the note, each can be ticked, and unticked again.
	d.open(srv + note)
	d.checkPage("note with repeating reminders")
	state := func(want string) {
		t.Helper()
		d.waitPath(note)
		d.waitFor(`return document.readyState === "complete" && Array.from(document.querySelectorAll(".note-view .remind-done input[type=checkbox]"), function (b) {
			return b.checked + " " + b.closest(".repeating").textContent.includes("Last done");
		}).join() === ` + jsString(want))
	}
	state("false false,false false")
	d.click(".remind-done input[type=checkbox]")
	state("true true,false false")
	d.checkPage("note with a reminder that is done")
	// On a page from before the reminder came round, the box clears.
	d.clockAt("2040-06-02T08:00:00+02:00")
	d.open(srv + note)
	state("false true,false false")
	d.clockAt("2040-06-01T16:00:00+02:00")
	d.open(srv + note) // saved, not only shown
	state("true true,false false")
	d.click(".remind-done input[type=checkbox]")
	state("false false,false false")
}

// testWorker is sw.js, and also tells the page the title of each notification
// once Chrome has shown it.
const testWorker = `importScripts("/assets/js/sw.js");
var show = ServiceWorkerRegistration.prototype.showNotification;
ServiceWorkerRegistration.prototype.showNotification = function (title, options) {
	return show.call(this, title, options).then(function () {
		new BroadcastChannel("shown").postMessage(title);
	});
};`

// sw.js shows what the server pushes, and a tap opens the note.
func TestWebRemindersServiceWorkerBrowser(t *testing.T) {
	d, srv, note := newRemindersDriver(t)
	d.permission("granted")
	d.exec(`window.shown = [];
		window.channel = new BroadcastChannel("shown");
		channel.onmessage = function (e) { shown.push(e.data); };
		navigator.serviceWorker.register("/test-sw.js").then(function () { return navigator.serviceWorker.ready; }).then(function () { window.ready = true; })`)
	defer func() {
		if t.Failed() {
			t.Logf("shown: %s, then listed: %s", d.exec(`return window.shown`), d.exec(`return window.listed || null`))
		}
	}()
	d.waitFor(`return window.ready === true`)
	d.cdp("ServiceWorker.enable", map[string]any{})

	push := func(id int, title string, due time.Time) {
		t.Helper()
		data, _ := json.Marshal(map[string]any{"id": id, "title": title, "path": note, "due": due})
		// The browser is new, so its first service worker has ID 0.
		d.cdp("ServiceWorker.deliverPushMessage", map[string]any{"origin": srv, "registrationId": "0", "data": string(data)})
	}
	push(1, "On time", time.Now())
	push(2, "Late", time.Now().Add(-6*time.Minute))
	push(2, "Late", time.Now().Add(-6*time.Minute)) // sent twice, shown once
	// getNotifications makes Chrome forget a notification that it has stored
	// but not yet shown (#365), so list them only once all three pushes are
	// handled. The two "Late" ones share a tag, so two are listed.
	d.waitFor(`return window.shown.length === 3`)
	d.exec(`navigator.serviceWorker.ready.then(function (r) { return r.getNotifications(); }).then(function (ns) {
		window.listed = ns.map(function (n) { return {title: n.title, body: n.body, path: n.data.path, renotify: n.renotify}; });
	})`)
	d.waitFor(`return !!window.listed`)
	var got []struct {
		Title, Body, Path string
		Renotify          bool
	}
	d.execInto(&got, `return window.listed.sort(function (a, b) { return a.title < b.title ? -1 : 1; })`)
	if len(got) != 2 {
		t.Fatalf("%d notifications, want 2", len(got))
	}
	if got[0].Title != "Late" || !strings.HasPrefix(got[0].Body, "Was due ") || got[0].Path != note {
		t.Errorf("late reminder = %+v", got[0])
	}
	if got[1].Title != "On time" || got[1].Body != "" {
		t.Errorf("reminder on time = %+v", got[1])
	}

	// The next one of a repeating reminder alerts too, in the same place.
	if !got[0].Renotify || !got[1].Renotify {
		t.Errorf("a new notification with the same tag is silent: %+v", got)
	}

	// DevTools can't tap a notification, so the worker's code gets the event
	// from a stand-in.
	d.exec(`fetch("/assets/js/sw.js").then(function (r) { return r.text(); }).then(function (code) {
		var on = {};
		var worker = {
			addEventListener: function (type, f) { on[type] = f; },
			clients: {openWindow: function (path) { window.opened = path; }},
		};
		new Function("self", code)(worker);
		on.notificationclick({waitUntil: function () {}, notification: {close: function () { window.closed1 = true; }, data: {path: ` + jsString(note) + `}}});
	})`)
	d.waitFor(`return window.opened === ` + jsString(note) + ` && window.closed1`)
}
