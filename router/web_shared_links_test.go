package router_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/notes"
)

// link gives n a view or edit link and returns its token.
func (e *webEnv) link(t *testing.T, n *notes.Note, edit bool, expires *time.Time) string {
	t.Helper()
	share := e.store.ShareNote
	if edit {
		share = e.store.ShareNoteEdit
	}
	tok, err := share(context.Background(), n.ID, expires, "")
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// sharedRows are the rows of the Shared links page in body.
func sharedRows(body string) []string {
	var rows []string
	for _, part := range strings.Split(body, `<li class="shared-row">`)[1:] {
		row, _, _ := strings.Cut(part, "</li>")
		rows = append(rows, row)
	}
	return rows
}

func stopForm(n *notes.Note, action string) url.Values {
	return url.Values{"id": {fmt.Sprint(n.ID)}, "action": {action}}
}

func TestWebSharedLinks_RequireSessionAndOrigin(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha")
	tok := e.link(t, n, false, nil)
	w := e.do(get("/shared"))
	wantRedirect(t, w, "/login?next=/shared")
	wantNot(t, w.Body.String(), tok)
	wantRedirect(t, e.do(postForm("/shared", stopForm(n, "unshare"))), "/login")

	c := e.login(t)
	req := postForm("/shared", stopForm(n, "unshare"), c)
	req.Header.Set("Origin", "https://evil.test")
	if w := e.do(req); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin stop = %d, want 403", w.Code)
	}
	if e.shareToken(t, n) != tok {
		t.Error("a refused post stopped the link")
	}
	// The login goes on to the page.
	wantRedirect(t, e.do(get("/login?next=/shared", c)), "/shared")
}

func TestWebSharedLinks_Page(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	const empty = "No notes are shared. To share one, open it and choose Share."

	// The way there is at the top of the list, shared notes or not.
	wantBody(t, e.do(get("/?project=work", c)), http.StatusOK, `href="/shared?project=work"`, ">Shared links</a>")
	w := e.do(get("/shared", c))
	wantBody(t, w, http.StatusOK, "<title>Shared links – Scribble</title>", empty, "has-note")

	later, past := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)
	zebra, apple := e.note(t, "# Zebra"), e.note(t, "# <apple> #work\n#work")
	gone := e.note(t, "# Gone")
	zebraView, zebraEdit := e.link(t, zebra, false, nil), e.link(t, zebra, true, &later)
	appleView := e.link(t, apple, false, nil)
	goneView := e.link(t, gone, false, &past)

	// Every link is listed whatever the filter, which the list keeps.
	for _, filter := range []string{"", "?project=work", "?q=nothing"} {
		w := e.do(get("/shared"+filter, c))
		body := w.Body.String()
		wantBody(t, w, http.StatusOK, "/assets/js/share.js", "/assets/js/note.js")
		wantNot(t, body, empty, goneView, "<svg")
		rows := sharedRows(body)
		if len(rows) != 3 {
			t.Fatalf("%q: %d rows, want 3", filter, len(rows))
		}
		for i, want := range [][]string{
			{fmt.Sprintf(`href="/note/%d%s"`, zebra.ID, filter), ">Zebra</a>", "✏️</span> Edit", "http://example.com/e/" + zebraEdit,
				`value="unshare-edit"`, `Expires on <time datetime="` + later.UTC().Format(time.RFC3339)},
			{fmt.Sprintf(`href="/note/%d%s"`, apple.ID, filter), "&lt;apple&gt;", "🔗</span> View", "http://example.com/s/" + appleView,
				`value="unshare"`, "Never expires"},
			{">Zebra</a>", "🔗</span> View", "http://example.com/s/" + zebraView, `value="unshare"`, "Never expires",
				">Copy link</button>", " hidden>", ">Stop sharing</button>",
				`data-confirm="Stop sharing &#39;Zebra&#39;? The link will stop working."`,
				`action="/shared` + filter + `"`},
		} {
			for _, s := range want {
				if !strings.Contains(rows[i], s) {
					t.Errorf("%q: row %d lacks %q: %s", filter, i, s, rows[i])
				}
			}
		}
	}
}

func TestWebSharedLinks_Stop(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha")
	view, edit := e.link(t, n, false, nil), e.link(t, n, true, nil)
	back := fmt.Sprintf("/shared?project=work&stopped=%d", n.ID)
	const notice = "Stopped sharing &#39;Alpha&#39;."
	status := func(path string, want int) {
		t.Helper()
		if w := e.do(get(path)); w.Code != want {
			t.Errorf("GET %s = %d, want %d", path, w.Code, want)
		}
	}
	stop := func(action string) {
		t.Helper()
		wantRedirect(t, e.do(postForm("/shared?project=work", stopForm(n, action), c)), back)
		wantBody(t, e.do(get(back, c)), http.StatusOK, notice)
	}

	// Only that link stops.
	stop("unshare")
	status("/s/"+view, http.StatusNotFound)
	status("/e/"+edit, http.StatusOK)
	if rows := sharedRows(e.do(get("/shared", c)).Body.String()); len(rows) != 1 || !strings.Contains(rows[0], edit) {
		t.Errorf("rows after stopping the view link: %q", rows)
	}
	stop("unshare-edit")
	status("/e/"+edit, http.StatusNotFound)

	// Already stopped, expired, or gone with its note: the same.
	stop("unshare")
	past := time.Now().Add(-time.Hour)
	e.link(t, n, false, &past)
	stop("unshare")
	if err := e.store.DeleteNote(context.Background(), n.ID); err != nil {
		t.Fatal(err)
	}
	stop("unshare-edit")

	// A notice for no note says nothing, and the page itself has none.
	for _, path := range []string{"/shared", "/shared?stopped=999", "/shared?stopped=x"} {
		w := e.do(get(path, c))
		wantBody(t, w, http.StatusOK, "No notes are shared.")
		wantNot(t, w.Body.String(), "Stopped sharing")
	}
	for _, form := range []url.Values{{"id": {"1"}, "action": {"share"}}, {"id": {"x"}, "action": {"unshare"}}, {}} {
		if w := e.do(postForm("/shared", form, c)); w.Code != http.StatusBadRequest {
			t.Errorf("POST %v = %d, want 400", form, w.Code)
		}
	}
}

// The Share pane says Stop sharing, as the page does.
func TestWebShare_StopWording(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha")
	wantNot(t, e.do(get(sharePath(n), c)).Body.String(), "evoke")
	e.link(t, n, false, nil)
	e.link(t, n, true, nil)
	w := e.do(get(sharePath(n), c))
	wantBody(t, w, http.StatusOK, ">Stop sharing</button>", ">Stop sharing edit link</button>")
	wantNot(t, w.Body.String(), "evoke")
}
