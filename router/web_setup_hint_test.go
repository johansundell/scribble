package router_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/johansundell/scribble/handlers"
)

// newSetupHintEnv is newWebEnv with WEB_SETUP_HINT set to hint (#220).
func newSetupHintEnv(t *testing.T, hint string) *webEnv {
	t.Helper()
	e := newWebEnv(t)
	e.r = newWebRouter(t, e.store, e.auth, e.log, nil, handlers.WithSetupHint(hint))
	return e
}

func TestSetupHintIsShownUnderTheHeading(t *testing.T) {
	e := newSetupHintEnv(t, "Ask <b>the admin</b> for the token.")
	want := `<p class="login-hint" id="setup-hint">Ask &lt;b&gt;the admin&lt;/b&gt; for the token.</p>`

	// Before the token is entered, and after.
	for _, path := range []string{handlers.SetupPath, handlers.SetupPath + "?token=secret-token"} {
		w := e.do(get(path))
		body := w.Body.String()
		if w.Code != http.StatusOK || !strings.Contains(body, want) {
			t.Fatalf("GET %s = %d, want the escaped hint %s in:\n%s", path, w.Code, want, body)
		}
		if h1, hint := strings.Index(body, "</h1>"), strings.Index(body, want); hint < h1 {
			t.Errorf("GET %s: the hint comes before the heading", path)
		}
	}
}

func TestEmptySetupHintHidesIt(t *testing.T) {
	for _, e := range []*webEnv{newWebEnv(t), newSetupHintEnv(t, "")} {
		if body := e.do(get(handlers.SetupPath)).Body.String(); strings.Contains(body, "setup-hint") {
			t.Errorf("hint shown with an empty WEB_SETUP_HINT:\n%s", body)
		}
	}
}
