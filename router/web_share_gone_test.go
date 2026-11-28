package router_test

import (
	"context"
	"net/http"
	"testing"
	"time"
)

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
		if got := w.Header().Get("X-Robots-Tag"); got != "noindex" {
			t.Errorf("GET %s: X-Robots-Tag = %q, want noindex", path, got)
		}
		if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("GET %s: Referrer-Policy = %q, want no-referrer", path, got)
		}
	}

	t.Run("expired", func(t *testing.T) {
		n := e.note(t, "# Secret Title\nsecret body")
		view, err := e.store.ShareNote(ctx, n.ID, &past)
		if err != nil {
			t.Fatal(err)
		}
		edit, err := e.store.ShareNoteEdit(ctx, n.ID, &past)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pages(view, edit) {
			check(t, p, http.StatusGone, expired, notThere)
		}
	})

	t.Run("revoked", func(t *testing.T) {
		n := e.note(t, "# Secret Title 2\nsecret body")
		view, _ := e.store.ShareNote(ctx, n.ID, nil)
		edit, _ := e.store.ShareNoteEdit(ctx, n.ID, nil)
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
		view, _ := e.store.ShareNote(ctx, n.ID, nil)
		edit, _ := e.store.ShareNoteEdit(ctx, n.ID, nil)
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
