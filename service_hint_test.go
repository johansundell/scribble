package main

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/types"
)

// With WEB_LOGIN_HINT and WEB_SETUP_HINT unset, the login and setup pages
// show the built-in hints (#220).
func TestLoginAndSetupPagesShowTheDefaultHints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := types.WebSettings{
		TOTPSecret:     "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
		SessionSecret:  "0123456789abcdef0123456789abcdef",
		SessionTimeout: time.Hour,
		LoginHint:      defaultLoginHint,
		SetupHint:      defaultSetupHint,
	}
	a, err := newWebAuth(w, "token")
	if err != nil {
		t.Fatalf("newWebAuth: %v", err)
	}
	h, err := handlers.NewHandler(nil, false, embeddedTemplates, nameOfService, "v1", webHandlerOptions(w, a)...)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	for _, tc := range []struct {
		page string
		run  func(*gin.Context) error
		want string
	}{
		{"/login", h.LoginPage, defaultLoginHint},
		{handlers.SetupPath, h.TOTPSetup, defaultSetupHint},
	} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, tc.page, nil)
		if err := tc.run(c); err != nil {
			t.Fatalf("%s: %v", tc.page, err)
		}
		if body := rec.Body.String(); !strings.Contains(body, html.EscapeString(tc.want)) {
			t.Errorf("%s does not show the default hint %q:\n%s", tc.page, tc.want, body)
		}
	}
}
