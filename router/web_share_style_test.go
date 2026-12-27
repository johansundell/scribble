package router_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// wantStyle checks that the page at path is in style, "" for the default,
// and has none of the visitor's own look.
func (e *webEnv) wantStyle(t *testing.T, path, style string) {
	t.Helper()
	w := e.do(get(path))
	body := w.Body.String()
	if style == "" {
		wantBody(t, w, http.StatusOK, `<html lang="en">`)
		wantNot(t, body, "styles.css", "data-style")
	} else {
		wantBody(t, w, http.StatusOK, `<html lang="en" data-style="`+style+`">`)
		// styles.css must come after app.css, to win over it.
		if app, styles := strings.Index(body, "/assets/css/app.css"), strings.Index(body, "/assets/css/styles.css"); app < 0 || styles < app {
			t.Errorf("%s: styles.css is missing or before app.css", path)
		}
	}
	wantNot(t, body, "theme.js", "localStorage", "data-theme")
}

// A share link's pages are in the style of whoever made it (#323).
func TestWebShareStyle(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Alpha\nbody")

	// theme.js fills in both forms' style.
	if got := strings.Count(e.do(get(sharePath(n), c)).Body.String(), `<input type="hidden" name="style" data-current-style />`); got != 2 {
		t.Errorf("%d style fields in the share pane, want 2", got)
	}

	share := func(action, style string) {
		t.Helper()
		wantRedirect(t, e.do(postForm(sharePath(n), url.Values{"action": {action}, "style": {style}}, c)), sharePath(n))
	}
	share("share", "rose")
	share("share-edit", "paper")
	view, edit := "/s/"+e.shareToken(t, n), "/e/"+e.editToken(t, n)
	if _, err := e.store.UpdateNote(context.Background(), n.ID, "# Alpha\nchanged", 0); err != nil {
		t.Fatal(err)
	}
	e.wantStyle(t, view, "rose")
	for _, p := range []string{edit, edit + "/edit", edit + "/history"} {
		e.wantStyle(t, p, "paper")
	}
	// The editor stays in the style when a save is refused.
	w := e.do(postForm(edit+"/edit", url.Values{"body": {"# Alpha\nmine"}, "revision": {"1"}, "action": {"save"}}))
	wantBody(t, w, http.StatusPreconditionFailed, `data-style="paper"`)

	// Sharing again keeps a live link's style; a new link takes the new one.
	share("share", "ocean")
	e.wantStyle(t, view, "rose")
	share("unshare", "")
	share("share", "ocean")
	e.wantStyle(t, "/s/"+e.shareToken(t, n), "ocean")

	// The default style, and no style (no JavaScript), are the default look.
	for _, style := range []string{"scribble", ""} {
		share("unshare", "")
		share("share", style)
		e.wantStyle(t, "/s/"+e.shareToken(t, n), "")
	}

	// An unknown style makes no link.
	share("unshare", "")
	for _, action := range []string{"share", "share-edit"} {
		if w := e.do(postForm(sharePath(n), url.Values{"action": {action}, "style": {"plaid"}}, c)); w.Code != http.StatusBadRequest {
			t.Errorf("%s in an unknown style = %d, want 400", action, w.Code)
		}
	}
	if tok := e.shareToken(t, n); tok != "" {
		t.Errorf("an unknown style made link %q", tok)
	}
}

// The API takes a new link's style too (#323), for both links.
func TestShareAPI_Style(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha")
	post := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer secret-token")
		return e.do(req)
	}
	view, edit := apiSharePath(n), apiSharePath(n)+"/edit"
	for _, p := range []string{view, edit} {
		if w := post(p, `{"style":"plaid"}`); w.Code != http.StatusBadRequest {
			t.Errorf("POST %s in an unknown style = %d, want 400", p, w.Code)
		}
	}
	decodeShare(t, post(view, `{"ttl":"1d","style":"rose"}`), http.StatusOK)
	decodeShare(t, post(edit, `{"style":"paper"}`), http.StatusOK)
	e.wantStyle(t, "/s/"+e.shareToken(t, n), "rose")
	e.wantStyle(t, "/e/"+e.editToken(t, n), "paper")
}
