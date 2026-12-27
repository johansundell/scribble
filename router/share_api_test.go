package router_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/notes"
)

// apiDo sends an authenticated API request to e's router.
func (e *webEnv) apiDo(method, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	return e.do(req)
}

// decodeShare checks w's status and reads its share link.
func decodeShare(t *testing.T, w *httptest.ResponseRecorder, status int) notes.Share {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d, want %d (body %q)", w.Code, status, w.Body.String())
	}
	var sh notes.Share
	if err := json.Unmarshal(w.Body.Bytes(), &sh); err != nil {
		t.Fatalf("bad JSON %q: %v", w.Body.String(), err)
	}
	return sh
}

func apiSharePath(n *notes.Note) string { return fmt.Sprintf("/notes/%d/share", n.ID) }

// apiShare POSTs to path with the JSON share request {"ttl": ttl}.
func (e *webEnv) apiShare(path, ttl string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(fmt.Sprintf(`{"ttl":%q}`, ttl)))
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Content-Type", "application/json")
	return e.do(req)
}

// wantExpiry fails unless got is about d from now (nil for d == 0: never).
func wantExpiry(t *testing.T, what string, got *time.Time, d time.Duration) {
	t.Helper()
	if d == 0 {
		if got != nil {
			t.Errorf("%s expires %v, want never", what, got)
		}
		return
	}
	if got == nil || time.Until(*got).Round(time.Minute) != d {
		t.Errorf("%s expires %v, want in %v", what, got, d)
	}
}

// The API takes the web app's expiry choices (#157), for both links.
func TestShareAPI_TTL(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha")
	view, edit := apiSharePath(n), apiSharePath(n)+"/edit"
	ttls := map[string]time.Duration{"1h": time.Hour, "1d": 24 * time.Hour, "7d": 7 * 24 * time.Hour, "30d": 30 * 24 * time.Hour, "never": 0}
	for ttl, d := range ttls {
		sh := decodeShare(t, e.apiShare(view, ttl), http.StatusOK)
		wantExpiry(t, "view link "+ttl, sh.ExpiresAt, d)
		sh = decodeShare(t, e.apiShare(edit, ttl), http.StatusOK)
		wantExpiry(t, "edit link "+ttl, sh.EditExpiresAt, d)
	}

	// No body is a link that never expires, as before the ttl.
	e.apiShare(view, "1h")
	sh := decodeShare(t, e.apiDo("POST", view), http.StatusOK)
	wantExpiry(t, "view link with no body", sh.ExpiresAt, 0)
	e.apiShare(edit, "1h")
	sh = decodeShare(t, e.apiDo("POST", edit), http.StatusOK)
	wantExpiry(t, "edit link with no body", sh.EditExpiresAt, 0)

	for _, p := range []string{view, edit} {
		if w := e.apiShare(p, "2y"); w.Code != http.StatusBadRequest {
			t.Errorf("POST %s with ttl 2y = %d, want 400", p, w.Code)
		}
		req := httptest.NewRequest("POST", p, strings.NewReader(`{"ttl":`))
		req.Header.Set("Authorization", "Bearer secret-token")
		if w := e.do(req); w.Code != http.StatusBadRequest {
			t.Errorf("POST %s with bad JSON = %d, want 400", p, w.Code)
		}
	}
}

// The edit link (#195) can be made and revoked over the API (#157).
func TestShareAPI_EditLink(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha\nbody")
	path := apiSharePath(n) + "/edit"

	if w := e.do(httptest.NewRequest("POST", path, nil)); w.Code != http.StatusUnauthorized {
		t.Fatalf("no token = %d, want 401", w.Code)
	}

	// Sharing answers with both links; sharing again keeps the edit token.
	view := decodeShare(t, e.apiDo("POST", apiSharePath(n)), http.StatusOK)
	sh := decodeShare(t, e.apiShare(path, "1d"), http.StatusOK)
	stored, err := e.store.NoteEditShare(context.Background(), n.ID)
	if err != nil {
		t.Fatal(err)
	}
	tok := stored.Token
	if tok == "" || sh.EditURL != "http://example.com/e/"+tok || sh.URL != view.URL {
		t.Fatalf("share edit answered %+v, want edit token %q and view link %q", sh, tok, view.URL)
	}
	if again := decodeShare(t, e.apiShare(path, "7d"), http.StatusOK); again.EditURL != sh.EditURL {
		t.Fatalf("sharing again changed the edit link: %q to %q", sh.EditURL, again.EditURL)
	}
	if w := e.do(get("/e/" + tok)); w.Code != http.StatusOK {
		t.Fatalf("edit link = %d", w.Code)
	}

	// Revoking stops the edit link and leaves the view link.
	if w := e.apiDo("DELETE", path); w.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d, want 204 (%q)", w.Code, w.Body.String())
	}
	if w := e.do(get("/e/" + tok)); w.Code != http.StatusNotFound {
		t.Fatalf("revoked edit link = %d, want 404", w.Code)
	}
	if got := decodeShare(t, e.apiDo("GET", apiSharePath(n)), http.StatusOK); got.EditURL != "" || got.URL != view.URL {
		t.Fatalf("after revoking the edit link GET answers %+v", got)
	}

	for _, m := range []string{"POST", "DELETE"} {
		if w := e.apiDo(m, "/notes/999/share/edit"); w.Code != http.StatusNotFound {
			t.Errorf("%s of a missing note = %d, want 404", m, w.Code)
		}
	}

	// Without the web app the edit link is refused like the view link.
	off := &webEnv{r: newWebRouter(t, e.store, nil, &testLogger{}, nil), store: e.store}
	if w := off.apiDo("POST", path); w.Code != http.StatusNotImplemented {
		t.Fatalf("share edit with the web app off = %d, want 501", w.Code)
	}
}

// GET leaves out a link whose expiry has passed: it no longer works.
func TestShareAPI_ExpiredLinks(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha")
	past := time.Now().Add(-time.Minute)
	if _, err := e.store.ShareNote(context.Background(), n.ID, &past, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.store.ShareNoteEdit(context.Background(), n.ID, &past, ""); err != nil {
		t.Fatal(err)
	}
	if got := decodeShare(t, e.apiDo("GET", apiSharePath(n)), http.StatusOK); got != (notes.Share{}) {
		t.Fatalf("GET answers expired links: %+v", got)
	}
}

func TestShareAPI(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# Alpha\nbody")
	path := apiSharePath(n)

	// The token is required.
	if w := e.do(httptest.NewRequest("GET", path, nil)); w.Code != http.StatusUnauthorized {
		t.Fatalf("no token = %d, want 401", w.Code)
	}

	// Private: an empty answer, not a 404, which means no such note.
	if sh := decodeShare(t, e.apiDo("GET", path), http.StatusOK); sh.Token != "" || sh.URL != "" {
		t.Fatalf("private note answers %+v", sh)
	}

	// Sharing makes a link that never expires; sharing again keeps it.
	sh := decodeShare(t, e.apiDo("POST", path), http.StatusOK)
	if len(sh.Token) != 32 || sh.URL != "http://example.com/s/"+sh.Token || sh.ExpiresAt != nil {
		t.Fatalf("share answered %+v", sh)
	}
	if tok := e.shareToken(t, n); tok != sh.Token {
		t.Fatalf("store holds %q, answer %q", tok, sh.Token)
	}
	if again := decodeShare(t, e.apiDo("POST", path), http.StatusOK); again.Token != sh.Token {
		t.Fatalf("sharing again changed the token: %q to %q", sh.Token, again.Token)
	}
	if got := decodeShare(t, e.apiDo("GET", path), http.StatusOK); got != sh {
		t.Fatalf("GET answers %+v, want %+v", got, sh)
	}
	if w := e.do(get("/s/" + sh.Token)); w.Code != http.StatusOK {
		t.Fatalf("share link = %d", w.Code)
	}

	// GET reports an expiry set in the web app's share pane.
	exp := time.Now().Add(time.Hour)
	if _, err := e.store.ShareNote(context.Background(), n.ID, &exp, ""); err != nil {
		t.Fatal(err)
	}
	if got := decodeShare(t, e.apiDo("GET", path), http.StatusOK); got.ExpiresAt == nil || got.ExpiresAt.Sub(exp).Abs() > time.Second {
		t.Fatalf("GET answers expiry %v, want %v", got.ExpiresAt, exp)
	}

	// GET reports the edit link (#195) beside the view link.
	if got := decodeShare(t, e.apiDo("GET", path), http.StatusOK); got.EditURL != "" || got.EditExpiresAt != nil {
		t.Fatalf("no edit link, yet GET answers %+v", got)
	}
	editExp := time.Now().Add(2 * time.Hour)
	editTok, err := e.store.ShareNoteEdit(context.Background(), n.ID, &editExp, "")
	if err != nil {
		t.Fatal(err)
	}
	got := decodeShare(t, e.apiDo("GET", path), http.StatusOK)
	if got.EditURL != "http://example.com/e/"+editTok || got.EditExpiresAt == nil || got.EditExpiresAt.Sub(editExp).Abs() > time.Second || got.Token != sh.Token {
		t.Fatalf("GET answers %+v, want edit link %q", got, editTok)
	}
	if again := decodeShare(t, e.apiDo("POST", path), http.StatusOK); again.EditURL != got.EditURL {
		t.Fatalf("POST answers %+v, want the edit link too", again)
	}

	// Revoking: the link stops working and the note reads as private.
	if w := e.apiDo("DELETE", path); w.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d, want 204 (%q)", w.Code, w.Body.String())
	}
	if w := e.do(get("/s/" + sh.Token)); w.Code != http.StatusNotFound {
		t.Fatalf("revoked link = %d, want 404", w.Code)
	}
	if got := decodeShare(t, e.apiDo("GET", path), http.StatusOK); got.Token != "" || got.EditURL == "" {
		t.Fatalf("revoked view link answers %+v, want only the edit link", got)
	}

	for _, m := range []string{"GET", "POST", "DELETE"} {
		if w := e.apiDo(m, "/notes/999/share"); w.Code != http.StatusNotFound {
			t.Errorf("%s of a missing note = %d, want 404", m, w.Code)
		}
	}
}

// Without the web app a share link answers 404, so the API makes none and
// shows none, even one made while it was on. Revoking still works.
func TestShareAPI_WebOff(t *testing.T) {
	on := newWebEnv(t)
	n := on.note(t, "# Alpha")
	if _, err := on.store.ShareNote(context.Background(), n.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	editTok, err := on.store.ShareNoteEdit(context.Background(), n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	off := &webEnv{r: newWebRouter(t, on.store, nil, &testLogger{}, nil), store: on.store}
	path := apiSharePath(n)

	if w := off.apiDo("POST", path); w.Code != http.StatusNotImplemented || !strings.Contains(w.Body.String(), "Not Implemented") {
		t.Fatalf("share with the web app off = %d %q, want 501", w.Code, w.Body.String())
	}
	for _, p := range []string{"/e/" + editTok, "/e/" + editTok + "/edit", "/e/" + editTok + "/history"} {
		if w := off.do(get(p)); w.Code != http.StatusNotFound {
			t.Errorf("GET %s with the web app off = %d, want 404", p, w.Code)
		}
	}
	if sh := decodeShare(t, off.apiDo("GET", path), http.StatusOK); sh.Token != "" || sh.URL != "" || sh.EditURL != "" {
		t.Fatalf("GET shows a link the web app is not serving: %+v", sh)
	}
	if w := off.apiDo("DELETE", path); w.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d, want 204", w.Code)
	}
	if tok := on.shareToken(t, n); tok != "" {
		t.Fatalf("revoke left token %q", tok)
	}
	if w := off.apiDo("GET", "/notes/999/share"); w.Code != http.StatusNotFound {
		t.Errorf("GET of a missing note = %d, want 404", w.Code)
	}
}
