package router_test

import (
	"net/http"
	"testing"

	"github.com/johansundell/scribble/handlers"
)

// The footer links "Scribble" to the repo and carries the copyright (#206).
func TestWebFooter(t *testing.T) {
	const link = `<a class="footer-link" href="` + handlers.RepoURL + `" target="_blank" rel="noopener">Scribble</a>`
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# Shared")
	if _, err := e.store.ShareNote(t.Context(), n.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	share := "/s/" + e.shareToken(t, n)
	edit := "/e/" + e.shareEdit(t, n)

	// The app and the login page show the version.
	wantBody(t, e.do(get("/login")), http.StatusOK, link+" v9.8.7 · © Johan &amp; Isabel Sundell")
	wantBody(t, e.do(get("/", c)), http.StatusOK, link+" v9.8.7 · © Johan &amp; Isabel Sundell", "Export notes")

	// Share links don't tell strangers which release the server runs.
	for _, path := range []string{share, edit} {
		w := e.do(get(path))
		wantBody(t, w, http.StatusOK, "Shared from "+link+" · © Johan &amp; Isabel Sundell")
		wantNot(t, w.Body.String(), "v9.8.7")
	}

	// Neither do the help page and a share link that no longer works.
	for _, page := range []struct {
		path   string
		status int
		footer string
	}{
		{"/help", http.StatusOK, link + " · © Johan &amp; Isabel Sundell"},
		{"/s/gone", http.StatusNotFound, "Shared from " + link + " · © Johan &amp; Isabel Sundell"},
	} {
		w := e.do(get(page.path))
		wantBody(t, w, page.status, page.footer)
		wantNot(t, w.Body.String(), "v9.8.7")
	}
}
