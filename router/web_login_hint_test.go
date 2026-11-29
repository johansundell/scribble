package router_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/johansundell/scribble/handlers"
)

// newLoginHintEnv is newWebEnv with WEB_LOGIN_HINT set to hint (#168).
func newLoginHintEnv(t *testing.T, hint string) *webEnv {
	t.Helper()
	e := newWebEnv(t)
	e.r = newWebRouter(t, e.store, e.auth, e.log, nil, handlers.WithLoginHint(hint))
	return e
}

func TestLoginHintIsShownUnderTheCodeField(t *testing.T) {
	e := newLoginHintEnv(t, "Demo: use the code on the welcome page. <b>Reset</b> nightly.")
	want := `<p class="login-hint" id="login-hint">Demo: use the code on the welcome page. &lt;b&gt;Reset&lt;/b&gt; nightly.</p>`

	w := e.do(get("/login"))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
		t.Fatalf("GET /login = %d, want the escaped hint %s in:\n%s", w.Code, want, w.Body.String())
	}
	body := w.Body.String()
	if field, hint := strings.Index(body, `id="code"`), strings.Index(body, want); hint < field {
		t.Error("the hint comes before the code field")
	}
	// Screen readers announce it with the field.
	if !strings.Contains(body, `aria-describedby="login-hint"`) {
		t.Error("the code field does not point at the hint")
	}
	// Still there after a wrong code.
	if w := e.do(postLogin("10.0.0.1", webWrongCode, "")); !strings.Contains(w.Body.String(), want) {
		t.Errorf("wrong code = %d, hint missing:\n%s", w.Code, w.Body.String())
	}
}

// An empty WEB_LOGIN_HINT hides the hint (#220); the default text comes
// from loadSettings, so a Handler without the option shows none.
func TestEmptyLoginHintHidesIt(t *testing.T) {
	for _, e := range []*webEnv{newWebEnv(t), newLoginHintEnv(t, "")} {
		if body := e.do(get("/login")).Body.String(); strings.Contains(body, "login-hint") || strings.Contains(body, "aria-describedby") {
			t.Errorf("hint shown with an empty WEB_LOGIN_HINT:\n%s", body)
		}
	}
}
