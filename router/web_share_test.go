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

func notePath(n *notes.Note) string  { return fmt.Sprintf("/note/%d", n.ID) }
func sharePath(n *notes.Note) string { return fmt.Sprintf("/note/%d/share", n.ID) }

// shareToken is the note's token in e's store, "" when it isn't shared.
func (e *webEnv) shareToken(t *testing.T, n *notes.Note) string {
	t.Helper()
	sh, err := e.store.NoteShare(context.Background(), n.ID)
	if err != nil {
		t.Fatal(err)
	}
	return sh.Token
}

func TestWebShare_RequireSessionAndOrigin(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha")
	wantRedirect(t, e.do(get(sharePath(n))), fmt.Sprintf("/login?next=/note/%d/share", n.ID))
	wantRedirect(t, e.do(postForm(sharePath(n), url.Values{"action": {"share"}})), "/login")

	c := e.login(t)
	req := postForm(sharePath(n), url.Values{"action": {"share"}}, c)
	req.Header.Set("Origin", "https://evil.test")
	if w := e.do(req); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin share = %d, want 403", w.Code)
	}
	if tok := e.shareToken(t, n); tok != "" {
		t.Errorf("a refused post shared the note: %q", tok)
	}
}

// selectHTML is the <select> with id in body, from its id to its end.
func selectHTML(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, `id="`+id+`"`)
	if i < 0 {
		t.Fatalf("no select %q in %s", id, body)
	}
	return body[i : i+strings.Index(body[i:], "</select>")]
}

func TestWebShare_Pane(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha\nbody")

	// The note page links to the share pane, keeping the filter.
	wantBody(t, e.do(get(notePath(n)+"?project=work", c)), http.StatusOK,
		fmt.Sprintf(`href="/note/%d/share?project=work"`, n.ID), ">Share<")

	// Not shared yet: only the way to share it.
	w := e.do(get(sharePath(n)+"?project=work", c))
	wantBody(t, w, http.StatusOK,
		"<title>Share Alpha – Scribble</title>",
		fmt.Sprintf(`action="/note/%d/share?project=work"`, n.ID), `method="post"`,
		`name="action" value="share"`, ">Create public link</button>",
		`<select name="ttl"`, `value="1h"`, `value="1d"`, `value="7d"`, `value="30d"`, `value="never" selected`,
		fmt.Sprintf(`href="/note/%d?project=work"`, n.ID),
	)
	wantNot(t, w.Body.String(), "/s/", "<svg", `value="unshare"`)
	if tok := e.shareToken(t, n); tok != "" {
		t.Fatalf("GET share shared the note: %q", tok)
	}
	// The view link defaults to never expiring, the edit link to 1 day (#157).
	view, edit := selectHTML(t, w.Body.String(), "share-ttl"), selectHTML(t, w.Body.String(), "edit-ttl")
	if !strings.Contains(view, `value="never" selected`) || strings.Count(view, "selected") != 1 {
		t.Errorf("view link's expiry choice: %s", view)
	}
	if !strings.Contains(edit, `value="1d" selected`) || strings.Count(edit, "selected") != 1 {
		t.Errorf("edit link's expiry choice: %s", edit)
	}

	// Sharing goes back to the pane, which now shows the link.
	wantRedirect(t, e.do(postForm(sharePath(n)+"?project=work", url.Values{"action": {"share"}}, c)), sharePath(n)+"?project=work")
	tok := e.shareToken(t, n)
	if len(tok) != 32 {
		t.Fatalf("token %q is not 128 bits of hex", tok)
	}
	link := "http://example.com/s/" + tok
	w = e.do(get(sharePath(n), c))
	wantBody(t, w, http.StatusOK,
		`value="`+link+`"`, "data-copy", ">Copy link</button>",
		`<svg`, `class="qr"`, `name="action" value="unshare"`, ">Stop sharing</button>",
		"/assets/js/share.js", "Never expires",
	)
	// The QR code is drawn here, never fetched from anywhere.
	svg := w.Body.String()[strings.Index(w.Body.String(), "<svg"):]
	svg = svg[:strings.Index(svg, "</svg>")]
	wantNot(t, svg, "http", "<image", "<script")

	// Sharing again keeps the link.
	e.do(postForm(sharePath(n), url.Values{"action": {"share"}}, c))
	if again := e.shareToken(t, n); again != tok {
		t.Errorf("sharing again changed the token: %q, want %q", again, tok)
	}

	// Behind a TLS proxy the link is https.
	req := get(sharePath(n), c)
	req.Header.Set("X-Forwarded-Proto", "https")
	wantBody(t, e.do(req), http.StatusOK, `value="https://example.com/s/`+tok+`"`)

	// Revoking clears the token and the old link stops working.
	wantRedirect(t, e.do(postForm(sharePath(n), url.Values{"action": {"unshare"}}, c)), sharePath(n))
	if got := e.shareToken(t, n); got != "" {
		t.Errorf("token %q left after revoking", got)
	}
	if w := e.do(get("/s/" + tok)); w.Code != http.StatusNotFound {
		t.Errorf("revoked link = %d, want 404", w.Code)
	}
}

func TestWebShare_NotFound(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	wantBody(t, e.do(get("/note/999/share", c)), http.StatusNotFound, "Note not found")
	wantBody(t, e.do(postForm("/note/999/share", url.Values{"action": {"share"}}, c)), http.StatusNotFound, "Note not found")
	n := e.note(t, "# Alpha")
	if w := e.do(postForm(sharePath(n), url.Values{"action": {"bogus"}}, c)); w.Code != http.StatusBadRequest {
		t.Errorf("unknown action = %d, want 400", w.Code)
	}
}

func TestWebShare_PublicPage(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	e.note(t, "# Other")
	n := e.note(t, "# Shared Note\nsee [[Other]] and [[Private Plans]] and [site](https://example.org)\n\n#work\n\n<script>alert(1)</script>")
	e.do(postForm(sharePath(n), url.Values{"action": {"share"}}, c))
	tok := e.shareToken(t, n)

	// No cookie: anyone with the link can read it.
	w := e.do(get("/s/" + tok))
	body := w.Body.String()
	wantBody(t, w, http.StatusOK,
		"<title>Shared Note – Scribble</title>",
		"<h1>Shared Note</h1>", `<a href="https://example.org">site</a>`,
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		"Updated 2",
		// [[links]] and #project tags go through the login screen, and a link
		// to a note that doesn't exist looks like any other.
		`<a href="/login?next=/title/Other">Other</a>`,
		`<a href="/login?next=/title/Private%2520Plans">Private Plans</a>`,
		`<a href="/login?next=/%3Fproject%3Dwork">#work</a>`,
	)
	wantNot(t, body, "<script>alert", `class="missing"`, "note-list", "/new", "Log out", "Edit", "Delete", "Search", "app.js", "manifest")
	// The token must not leak to sites the note links to.
	if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy = %q, want no-referrer", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	// With no token gin drops the slash, as /shared starts the same (#324).
	if w := e.do(get("/s/")); w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != "/s" {
		t.Errorf("GET /s/ = %d to %q, want 301 to /s", w.Code, w.Header().Get("Location"))
	}
	for _, bad := range []string{"/s/nope", "/s/" + strings.ToUpper(tok), "/s"} {
		if w := e.do(get(bad)); w.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", bad, w.Code)
		}
	}

	// A deleted note's link is dead too.
	if err := e.store.DeleteNote(context.Background(), n.ID); err != nil {
		t.Fatal(err)
	}
	if w := e.do(get("/s/" + tok)); w.Code != http.StatusNotFound {
		t.Errorf("deleted note's link = %d, want 404", w.Code)
	}
}

func TestWebShare_Expiry(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha\nbody")
	ctx := context.Background()

	for ttl, want := range map[string]time.Duration{
		"1h": time.Hour, "1d": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour,
	} {
		before := time.Now()
		wantRedirect(t, e.do(postForm(sharePath(n), url.Values{"action": {"share"}, "ttl": {ttl}}, c)), sharePath(n))
		sh, err := e.store.NoteShare(ctx, n.ID)
		if err != nil || sh.ExpiresAt == nil {
			t.Fatalf("ttl %s: %+v %v, want an expiry", ttl, sh, err)
		}
		if got := sh.ExpiresAt.Sub(before); got < want || got > want+time.Minute {
			t.Errorf("ttl %s expires in %v, want %v", ttl, got, want)
		}
		// The pane and the public page say when.
		utc := sh.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC")
		wantBody(t, e.do(get(sharePath(n), c)), http.StatusOK,
			`Expires on <time datetime="`+sh.ExpiresAt.UTC().Format(time.RFC3339)+`">`+utc+"</time>")
		wantBody(t, e.do(get("/s/"+sh.Token)), http.StatusOK, "Expires on "+utc)
	}

	// Never: no expiry, and the public page says nothing about one.
	e.do(postForm(sharePath(n), url.Values{"action": {"share"}, "ttl": {"never"}}, c))
	sh, _ := e.store.NoteShare(ctx, n.ID)
	if sh.Token == "" || sh.ExpiresAt != nil {
		t.Fatalf("never: %+v, want a permanent link", sh)
	}
	wantNot(t, e.do(get("/s/"+sh.Token)).Body.String(), "Expires")

	if w := e.do(postForm(sharePath(n), url.Values{"action": {"share"}, "ttl": {"2y"}}, c)); w.Code != http.StatusBadRequest {
		t.Errorf("unknown ttl = %d, want 400", w.Code)
	}

	// An expired link is gone (#210), and the pane offers a new one.
	past := time.Now().Add(-time.Minute)
	tok, err := e.store.ShareNote(ctx, n.ID, &past, "")
	if err != nil {
		t.Fatal(err)
	}
	if w := e.do(get("/s/" + tok)); w.Code != http.StatusGone {
		t.Errorf("expired link = %d, want 410", w.Code)
	}
	wantBody(t, e.do(get(sharePath(n), c)), http.StatusOK, ">Create public link</button>")
}

// A share link that no longer works shows a page saying so (#210): 410 when
// it expired, 404 when it was revoked, its note deleted or it never existed.
// The page tells the visitor to ask for a new link and shows nothing of the
// note.
func TestWebShare_GonePage(t *testing.T) {
	const (
		heading  = "Link not available"
		expired  = "This link has expired. Ask the person who shared it with you for a new link."
		notThere = "This link is not available. It may have been removed, or the address may be wrong. Ask the person who shared it with you for a new link."
	)
	e := newWebEnv(t)
	ctx := context.Background()
	past := time.Now().Add(-time.Minute)

	// pages are the routes a visitor opens in the browser for a link.
	pages := func(view, edit string) []string {
		return []string{"/s/" + view, "/e/" + edit, "/e/" + edit + "/edit", "/e/" + edit + "/history"}
	}
	check := func(t *testing.T, path string, status int, text string, other string) {
		t.Helper()
		w := e.do(get(path))
		wantBody(t, w, status, "<title>"+heading+" – Scribble</title>", "<h1>"+heading+"</h1>", text, "Shared from")
		wantNot(t, w.Body.String(), other, "Secret Title", "secret body", "login")
		wantPublicHeaders(t, w)
	}
	// share gives n a view and an edit link that never expire.
	share := func(t *testing.T, id int64) (view, edit string) {
		t.Helper()
		view, err := e.store.ShareNote(ctx, id, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		if edit, err = e.store.ShareNoteEdit(ctx, id, nil, ""); err != nil {
			t.Fatal(err)
		}
		return view, edit
	}

	t.Run("expired", func(t *testing.T) {
		n := e.note(t, "# Secret Title\nsecret body")
		view, err := e.store.ShareNote(ctx, n.ID, &past, "")
		if err != nil {
			t.Fatal(err)
		}
		edit, err := e.store.ShareNoteEdit(ctx, n.ID, &past, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pages(view, edit) {
			check(t, p, http.StatusGone, expired, notThere)
		}
	})

	t.Run("revoked", func(t *testing.T) {
		n := e.note(t, "# Secret Title 2\nsecret body")
		view, edit := share(t, n.ID)
		if err := e.store.UnshareNote(ctx, n.ID); err != nil {
			t.Fatal(err)
		}
		if err := e.store.UnshareNoteEdit(ctx, n.ID); err != nil {
			t.Fatal(err)
		}
		for _, p := range pages(view, edit) {
			check(t, p, http.StatusNotFound, notThere, expired)
		}
	})

	t.Run("deleted note", func(t *testing.T) {
		n := e.note(t, "# Secret Title 3\nsecret body")
		view, edit := share(t, n.ID)
		if err := e.store.DeleteNote(ctx, n.ID); err != nil {
			t.Fatal(err)
		}
		for _, p := range pages(view, edit) {
			check(t, p, http.StatusNotFound, notThere, expired)
		}
	})

	t.Run("unknown", func(t *testing.T) {
		for _, p := range pages("nope", "nope") {
			check(t, p, http.StatusNotFound, notThere, expired)
		}
	})
}
