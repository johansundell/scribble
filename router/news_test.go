package router_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/news"
)

// newNewsEnv is newWebEnv with NEWS_FILE and NEWS_NAME set (#347).
func newNewsEnv(t *testing.T, path, name string) *webEnv {
	t.Helper()
	e := newWebEnv(t)
	e.r = newWebRouter(t, e.store, e.auth, e.log, nil, handlers.WithNews(news.NewBoard(path, name), e.log))
	return e
}

func (e *webEnv) putNews(body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("PUT", "/news", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer secret-token")
	return e.do(req)
}

// News posted on one instance shows on another one with the same file, until
// either removes it.
func TestNews_TwoInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scribble", "news")
	johan, isabel := newNewsEnv(t, path, "Johan"), newNewsEnv(t, path, "")
	c := isabel.login(t)
	if w := isabel.apiDo("GET", "/news"); w.Code != http.StatusNoContent {
		t.Errorf("GET /news with none = %d %q, want 204", w.Code, w.Body)
	}
	wantNot(t, isabel.do(get("/", c)).Body.String(), "app-news")

	w := johan.putNews(`{"text":" Pizza <b>on</b> Friday ","name":"Eve","time":"2001-01-01T00:00:00Z"}`)
	wantBody(t, w, http.StatusOK)
	var it news.Item
	if err := json.Unmarshal(isabel.apiDo("GET", "/news").Body.Bytes(), &it); err != nil {
		t.Fatal(err)
	}
	// The server sets the name and the time.
	if it.Text != "Pizza <b>on</b> Friday" || it.Name != "Johan" || it.Time.Year() == 2001 {
		t.Errorf("GET /news = %+v", it)
	}
	row := `<p class="app-news">Pizza &lt;b&gt;on&lt;/b&gt; Friday <span class="app-news-by">· Johan, <time datetime="` +
		it.Time.Format("2006-01-02T15:04:05Z") + `">` + it.Time.Format("2 Jan") + `</time></span></p>`
	n := isabel.note(t, "# Alpha")
	for _, page := range []string{"/", notePath(n), editPath(n), "/new", "/shared", "/deleted"} {
		wantBody(t, isabel.do(get(page, c)), http.StatusOK, row, "/assets/js/news.js")
	}

	// Without NEWS_NAME there is only the date.
	wantBody(t, isabel.putNews(`{"text":"Sushi"}`), http.StatusOK)
	wantBody(t, johan.do(get("/", johan.login(t))), http.StatusOK, `<p class="app-news">Sushi <span class="app-news-by">· <time`)

	if w := isabel.apiDo("DELETE", "/news"); w.Code != http.StatusNoContent {
		t.Errorf("DELETE /news = %d, want 204", w.Code)
	}
	if w := johan.apiDo("GET", "/news"); w.Code != http.StatusNoContent {
		t.Errorf("GET /news after DELETE = %d, want 204", w.Code)
	}
}

func TestNews_NotOnPublicPages(t *testing.T) {
	e := newNewsEnv(t, filepath.Join(t.TempDir(), "news"), "")
	wantBody(t, e.putNews(`{"text":"Pizza"}`), http.StatusOK)
	ctx := context.Background()
	n := e.note(t, "# Alpha")
	view, err := e.store.ShareNote(ctx, n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	edit, err := e.store.ShareNoteEdit(ctx, n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	c := e.login(t)
	for _, page := range []string{"/login", "/totp-setup", "/totp-setup?token=secret-token", "/help", "/s/" + view, "/e/" + edit, "/e/" + edit + "/edit", "/e/" + edit + "/history", "/s/nope"} {
		wantNot(t, e.do(get(page)).Body.String(), "Pizza", "app-news")
		if page != "/login" { // sends someone logged in to the app
			wantNot(t, e.do(get(page, c)).Body.String(), "Pizza", "app-news")
		}
	}
}

func TestNews_Refused(t *testing.T) {
	e := newNewsEnv(t, filepath.Join(t.TempDir(), "news"), "")
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		if w := e.do(httptest.NewRequest(method, "/news", strings.NewReader(`{"text":"x"}`))); w.Code != http.StatusUnauthorized {
			t.Errorf("%s /news without a token = %d, want 401", method, w.Code)
		}
	}
	for _, body := range []string{`{"text":""}`, `{"text":" "}`, `{"text":"a\nb"}`, `{"text":"` + strings.Repeat("x", 201) + `"}`} {
		wantBody(t, e.putNews(body), http.StatusBadRequest, "one line of plain text, at most 200 characters")
	}
	if w := e.putNews(`{nope`); w.Code != http.StatusBadRequest {
		t.Errorf("bad JSON = %d, want 400", w.Code)
	}
}

// Without NEWS_FILE the endpoint says so, and no page has a row.
func TestNews_Off(t *testing.T) {
	e := newWebEnv(t)
	for _, w := range []*httptest.ResponseRecorder{e.apiDo("GET", "/news"), e.putNews(`{"text":"x"}`), e.apiDo("DELETE", "/news")} {
		wantBody(t, w, http.StatusNotImplemented, "news is not set up on this server")
	}
	wantNot(t, e.do(get("/", e.login(t))).Body.String(), "app-news")
}

// A file that can't be read never breaks a page: it is logged.
func TestNews_BrokenFile(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "news")
	if err := os.WriteFile(broken, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"broken": broken, "a folder": t.TempDir()} {
		t.Run(name, func(t *testing.T) {
			e := newNewsEnv(t, path, "")
			w := e.do(get("/", e.login(t)))
			wantBody(t, w, http.StatusOK, "Log out")
			wantNot(t, w.Body.String(), "app-news")
			if log := strings.Join(e.log.messages, "\n"); !strings.Contains(log, "read the news") {
				t.Errorf("the log lacks the error:\n%s", log)
			}
			if w := e.apiDo("GET", "/news"); w.Code != http.StatusInternalServerError {
				t.Errorf("GET /news = %d, want 500", w.Code)
			}
		})
	}
}

// The news in Chrome: long news wraps on a phone, the date is in the reader's
// words, and opening a note brings new news.
func TestNewsBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	board := news.NewBoard(filepath.Join(t.TempDir(), "news"), "Johan")
	srv, ns := newBrowserServerWith(t, []handlers.Option{handlers.WithNews(board, &testLogger{})}, "# Alpha", "# Beta")
	for _, size := range []struct {
		name string
		w, h int
	}{{"phone", 375, 667}, {"wide", 1024, 768}} {
		t.Run(size.name, func(t *testing.T) {
			if _, err := board.Post(strings.Repeat("Pizza on Friday ", 6) + strings.Repeat("x", 60)); err != nil {
				t.Fatal(err)
			}
			d := newDriver(t, wd, size.w, size.h, 1, false)
			d.login(srv)
			d.wantText(".app-news", "Pizza on Friday")
			d.checkPage("long news")
			if !d.visible(".app-news time[title]") {
				t.Error("the date is not in the reader's time zone")
			}

			if _, err := board.Post("Sushi"); err != nil {
				t.Fatal(err)
			}
			d.mark()
			d.click(listLink(ns[0]))
			d.waitNote(ns[0])
			d.wantSamePage("opening a note")
			d.wantText(".app-news", "Sushi")

			// Removed news leaves no row, and new news brings it back.
			if err := board.Clear(); err != nil {
				t.Fatal(err)
			}
			d.exec(`history.back()`)
			d.waitFor(`return !document.querySelector(".app-news")`)
			if _, err := board.Post("Tacos"); err != nil {
				t.Fatal(err)
			}
			d.exec(`history.forward()`)
			d.waitNote(ns[0])
			d.wantText(".app-news", "Tacos")
			if !d.visible(".app-news time[title]") {
				t.Error("the date of swapped-in news is not in the reader's time zone")
			}
		})
	}
}
