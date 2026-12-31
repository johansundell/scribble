package router_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/store"
)

const remindBadge = `class="remind-badge"`

// subscription is what reminders.js posts to turn notifications on, with the
// example keys of RFC 8291.
func subscription(endpoint string) url.Values {
	return url.Values{
		"action": {"on"}, "endpoint": {endpoint},
		"p256dh": {"BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"},
		"auth":   {"BTBZMqHH6r4Tts7J_aSIgg"},
	}
}

// newRemindersEnv is newWebEnv with reminders on.
func newRemindersEnv(t *testing.T) *webEnv {
	t.Helper()
	e := newWebEnv(t)
	e.r = newWebRouter(t, e.store, e.auth, e.log, nil, handlers.WithReminders("push-key"))
	return e
}

func (e *webEnv) devices(t *testing.T) []store.Device {
	t.Helper()
	ds, err := e.store.Devices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func (e *webEnv) noteReminders(t *testing.T, n *notes.Note) []store.Reminder {
	t.Helper()
	rs, err := e.store.NoteReminders(context.Background(), n.ID)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

// deviceCookie is the cookie w sets for the browser's notifications, or nil.
func deviceCookie(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == "scribble_device" {
			return c
		}
	}
	return nil
}

// turnOn turns notifications on for a browser with session c and returns
// its device cookie.
func (e *webEnv) turnOn(t *testing.T, endpoint string, cookies ...*http.Cookie) *http.Cookie {
	t.Helper()
	w := e.do(postForm("/push", subscription(endpoint), cookies...))
	dev := deviceCookie(w)
	if w.Code != http.StatusNoContent || dev == nil {
		t.Fatalf("turn on: %d %s, cookie %v", w.Code, w.Body.String(), dev)
	}
	return dev
}

func remindAt(at time.Time) url.Values {
	return url.Values{"action": {"add"}, "at": {at.UTC().Format(time.RFC3339)}}
}

func TestWebReminders_RequireSessionAndOrigin(t *testing.T) {
	e := newRemindersEnv(t)
	n := e.note(t, "# Alpha")
	path := notePath(n) + "/remind"
	wantRedirect(t, e.do(get(path)), "/login?next="+path)
	form := remindAt(time.Now().Add(time.Hour))
	wantRedirect(t, e.do(postForm(path, form)), "/login")
	wantRedirect(t, e.do(postForm("/push", subscription("https://push.test/a"))), "/login")

	c := e.login(t)
	for path, form := range map[string]url.Values{path: form, "/push": subscription("https://push.test/a")} {
		req := postForm(path, form, c)
		req.Header.Set("Origin", "https://evil.test")
		if w := e.do(req); w.Code != http.StatusForbidden {
			t.Errorf("cross-origin %s = %d, want 403", path, w.Code)
		}
	}
	if len(e.devices(t)) != 0 || len(e.noteReminders(t, n)) != 0 {
		t.Error("a refused post changed something")
	}
}

func TestWebReminders_SetAndRemove(t *testing.T) {
	e := newRemindersEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha #work\n#work")
	pane := notePath(n) + "/remind"
	w := e.do(get(notePath(n)+"?project=work", c))
	wantBody(t, w, http.StatusOK, `href="`+pane+`?project=work" data-filtered="remind"`, `href="`+pane+`?project=work" data-filtered="remind-more"`, "/assets/js/reminders.js")
	wantNot(t, w.Body.String(), remindBadge)

	// With no device on, notifications come first.
	w = e.do(get(pane, c))
	wantBody(t, w, http.StatusOK, "<h1>Remind me</h1>", "data-notify-on", `data-push-key="push-key"`)
	wantNot(t, w.Body.String(), `class="remind-form"`)
	wantBody(t, e.do(postForm(pane, remindAt(time.Now().Add(time.Hour)), c)), http.StatusConflict, "Turn on notifications first.")

	// Another device has them on: this one can set reminders, and is still
	// offered them.
	dev := e.turnOn(t, "https://push.test/a", c)
	wantBody(t, e.do(get(pane, c)), http.StatusOK, `class="remind-form"`, "data-notify-on", `data-remind="evening"`)
	w = e.do(get(pane, c, dev))
	wantBody(t, w, http.StatusOK, `class="remind-form"`)
	wantNot(t, w.Body.String(), "data-notify-on")

	for at, msg := range map[string]string{
		time.Now().Add(-time.Minute).UTC().Format(time.RFC3339): "That time has passed.",
		"":                 "Pick a date and time.",
		"2099-01-01T08:00": "Pick a date and time.", // no time zone
	} {
		wantBody(t, e.do(postForm(pane, url.Values{"action": {"add"}, "at": {at}}, c)), http.StatusBadRequest, msg)
	}
	if rs := e.noteReminders(t, n); len(rs) != 0 {
		t.Fatalf("refused reminders were kept: %+v", rs)
	}

	due := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	wantRedirect(t, e.do(postForm(pane+"?project=work", remindAt(due), c)), pane+"?project=work")
	wantRedirect(t, e.do(postForm(pane, remindAt(due.Add(time.Hour)), c)), pane)
	rs := e.noteReminders(t, n)
	if len(rs) != 2 || !rs[0].Due.Equal(due) {
		t.Fatalf("reminders = %+v", rs)
	}
	wantBody(t, e.do(get(pane, c)), http.StatusOK, `<time datetime="`+due.Format(time.RFC3339)+`"`, ">Remove</button>", "/assets/js/note.js")
	wantBody(t, e.do(get("/", c)), http.StatusOK, remindBadge)
	if got := e.get(t, n.ID); got.Revision != n.Revision || got.Seq != n.Seq {
		t.Error("a reminder changed the note")
	}

	for _, r := range rs {
		wantRedirect(t, e.do(postForm(pane, url.Values{"action": {"remove"}, "id": {fmt.Sprint(r.ID)}}, c)), pane)
	}
	wantNot(t, e.do(get("/", c)).Body.String(), remindBadge)

	for _, form := range []url.Values{{}, {"action": {"x"}}, {"action": {"remove"}, "id": {"x"}}} {
		if w := e.do(postForm(pane, form, c)); w.Code != http.StatusBadRequest {
			t.Errorf("POST %v = %d, want 400", form, w.Code)
		}
	}
	wantBody(t, e.do(get("/note/999/remind", c)), http.StatusNotFound, "Note not found")
}

func TestWebReminders_Devices(t *testing.T) {
	e := newRemindersEnv(t)
	c := e.login(t)
	for _, bad := range []url.Values{
		{"action": {"on"}}, {"action": {"x"}}, {},
		subscription("http://push.test/a"), subscription("https:///a"), subscription("x"),
		{"action": {"on"}, "endpoint": {"https://push.test/a"}, "p256dh": {"AAAA"}, "auth": {"BTBZMqHH6r4Tts7J_aSIgg"}},
	} {
		if w := e.do(postForm("/push", bad, c)); w.Code != http.StatusBadRequest {
			t.Errorf("%v = %d, want 400", bad, w.Code)
		}
	}

	dev := e.turnOn(t, "https://push.test/a", c)
	if !dev.HttpOnly || !dev.Secure || dev.SameSite != http.SameSiteLaxMode || strings.Contains(dev.Value, "push.test") {
		t.Errorf("device cookie = %+v", dev)
	}
	w := e.do(get("/", c, dev))
	wantBody(t, w, http.StatusOK, `data-push-endpoint="https://push.test/a"`)
	if deviceCookie(w) == nil {
		t.Error("the page doesn't renew the device cookie")
	}
	wantBody(t, e.do(get("/", c)), http.StatusOK, `data-push-endpoint=""`)

	// The browser's subscription changed: the new one replaces the old.
	dev = e.turnOn(t, "https://push.test/b", c, dev)
	if ds := e.devices(t); len(ds) != 1 || ds[0].Endpoint != "https://push.test/b" {
		t.Errorf("devices = %+v", ds)
	}

	w = e.do(postForm("/push", url.Values{"action": {"off"}}, c, dev))
	if gone := deviceCookie(w); w.Code != http.StatusNoContent || gone == nil || gone.MaxAge >= 0 || len(e.devices(t)) != 0 {
		t.Errorf("turn off: %d, cookie %v, devices %+v", w.Code, gone, e.devices(t))
	}
}

// Logging out turns notifications off on that device only, also when its
// session has expired.
func TestWebReminders_LogoutTurnsThemOff(t *testing.T) {
	e := newRemindersEnv(t)
	c := e.login(t)
	e.turnOn(t, "https://push.test/other", c)
	for _, cookies := range [][]*http.Cookie{{c}, nil} {
		dev := e.turnOn(t, "https://push.test/a", c)
		w := e.do(postForm("/logout", nil, append(cookies, dev)...))
		wantRedirect(t, w, "/login")
		if gone := deviceCookie(w); gone == nil || gone.MaxAge >= 0 {
			t.Errorf("device cookie after logout = %v", gone)
		}
		if ds := e.devices(t); len(ds) != 1 || ds[0].Endpoint != "https://push.test/other" {
			t.Errorf("devices after logout = %+v", ds)
		}
	}
}

func TestWebReminders_FailedShowsABanner(t *testing.T) {
	ctx := context.Background()
	e := newRemindersEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha")
	const banner = `class="reminder-alert"`
	fail := func() {
		t.Helper()
		if err := e.store.AddReminder(ctx, n.ID, time.Now()); err != nil {
			t.Fatal(err)
		}
		rs := e.noteReminders(t, n)
		if err := e.store.RetryReminder(ctx, rs[len(rs)-1].ID, time.Now().Add(time.Hour), "No device has notifications on."); err != nil {
			t.Fatal(err)
		}
	}
	wantNot(t, e.do(get("/", c)).Body.String(), banner)
	fail()
	for _, page := range []string{"/", notePath(n), "/new", "/deleted"} {
		wantBody(t, e.do(get(page, c)), http.StatusOK, banner, `1 reminder could not be sent. <a href="`+notePath(n)+`/remind">Turn on notifications.</a>`)
	}
	wantBody(t, e.do(get(notePath(n)+"/remind", c)), http.StatusOK, "Not sent yet. No device has notifications on.")
	fail()
	wantBody(t, e.do(get("/", c)), http.StatusOK, "2 reminders could not be sent.")
	wantNot(t, e.do(get("/login")).Body.String(), banner)
}

// Visitors on share links and edit links never see reminders.
func TestWebReminders_NotOnSharedPages(t *testing.T) {
	ctx := context.Background()
	e := newRemindersEnv(t)
	n := e.note(t, "# Alpha\ntext")
	if err := e.store.AddReminder(ctx, n.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	view, err := e.store.ShareNote(ctx, n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	edit, err := e.store.ShareNoteEdit(ctx, n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/s/" + view, "/e/" + edit, "/e/" + edit + "/edit", "/e/" + edit + "/history", "/help"} {
		w := e.do(get(path))
		wantBody(t, w, http.StatusOK)
		for _, s := range []string{"emind", "push-key", "⏰", "otification"} {
			wantNot(t, w.Body.String(), s)
		}
	}
}

// On a public demo, service.go gives the Handler no key.
func TestWebReminders_Off(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha")
	if err := e.store.AddReminder(context.Background(), n.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", notePath(n)} {
		body := e.do(get(path, c)).Body.String()
		for _, s := range []string{"Remind me", "reminders.js", "notify-choices", remindBadge} {
			wantNot(t, body, s)
		}
	}
	for _, req := range []*http.Request{
		get(notePath(n)+"/remind", c),
		postForm(notePath(n)+"/remind", remindAt(time.Now().Add(time.Hour)), c),
		postForm("/push", subscription("https://push.test/a"), c),
	} {
		if w := e.do(req); w.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", req.Method, req.URL, w.Code)
		}
	}
}

// The service worker's folder is /assets/js; the header lets it work for
// every page.
func TestWebReminders_ServiceWorkerScope(t *testing.T) {
	e := newRemindersEnv(t)
	w := e.do(get("/assets/js/sw.js"))
	if w.Code != http.StatusOK || w.Header().Get("Service-Worker-Allowed") != "/" || !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
		t.Errorf("sw.js: %d %v", w.Code, w.Header())
	}
	if h := e.do(get("/assets/js/app.js")).Header().Get("Service-Worker-Allowed"); h != "" {
		t.Errorf("app.js has Service-Worker-Allowed %q", h)
	}
}
