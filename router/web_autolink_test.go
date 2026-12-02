package router_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"
)

func TestWebAutoLink(t *testing.T) {
	e := newWebEnv(t)
	a := e.note(t, "# Alpha\nSee Beta.")
	e.note(t, "# Beta")
	path := fmt.Sprintf("/note/%d/autolink", a.ID)
	base := url.Values{"base_revision": {strconv.FormatInt(a.Revision, 10)}}

	// Session and origin, like every web form.
	wantRedirect(t, e.do(postForm(path, base)), "/login")
	c := e.login(t)
	req := postForm(path, base, c)
	req.Header.Set("Origin", "https://evil.test")
	if w := e.do(req); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin auto-link = %d, want 403", w.Code)
	}
	// A GET changes nothing.
	e.do(get(path, c))
	if n := e.get(t, a.ID); n.Revision != a.Revision {
		t.Fatalf("a refused request auto-linked the note: %+v", n)
	}

	// The note offers Auto-link beside the others and under ⋯, keeping the
	// filter and posting its revision.
	w := e.do(get(fmt.Sprintf("/note/%d?project=work", a.ID), c))
	wantBody(t, w, http.StatusOK,
		fmt.Sprintf(`action="/note/%d/autolink?project=work"`, a.ID),
		fmt.Sprintf(`name="base_revision" value="%d"`, a.Revision),
		">Auto-link<", `data-filtered="autolink"`, `data-filtered="autolink-more"`)
	wantNot(t, w.Body.String(), "Linked ", "No mentions to link")

	// A stale revision links nothing and says why.
	stale := url.Values{"base_revision": {strconv.FormatInt(a.Revision+1, 10)}}
	w = e.do(postForm(path, stale, c))
	wantBody(t, w, http.StatusConflict, "note has changed since this page was loaded", "See Beta.")
	if n := e.get(t, a.ID); n.Revision != a.Revision {
		t.Fatalf("a stale auto-link saved: %+v", n)
	}

	// Links, then redirects to the note with the count, keeping the filter.
	wantRedirect(t, e.do(postForm(path+"?project=work", base, c)),
		fmt.Sprintf("/note/%d?linked=1&project=work", a.ID))
	n := e.get(t, a.ID)
	if n.Body != "# Alpha\nSee [[Beta]]." {
		t.Fatalf("auto-linked body %q", n.Body)
	}
	wantBody(t, e.do(get(fmt.Sprintf("/note/%d?linked=1", a.ID), c)), http.StatusOK, "Linked 1 mention(s).")

	// History says Auto-linked.
	wantBody(t, e.do(get(fmt.Sprintf("/note/%d/history", a.ID), c)), http.StatusOK, "Auto-linked")

	// Nothing left to link: no new revision.
	again := url.Values{"base_revision": {strconv.FormatInt(n.Revision, 10)}}
	wantRedirect(t, e.do(postForm(path, again, c)), fmt.Sprintf("/note/%d?linked=0", a.ID))
	if got := e.get(t, a.ID); got.Revision != n.Revision {
		t.Errorf("no mentions wrote revision %d, want %d", got.Revision, n.Revision)
	}
	wantBody(t, e.do(get(fmt.Sprintf("/note/%d?linked=0", a.ID), c)), http.StatusOK, "No mentions to link.")

	// A missing note.
	wantBody(t, e.do(postForm("/note/999/autolink", base, c)), http.StatusNotFound, "Note not found")
}
