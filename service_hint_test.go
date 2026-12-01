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

// The setup page's scan step links to the authenticator apps' store pages
// (#231). router/web_public_demo_test.go checks the links in detail.
func TestSetupPageLinksToAuthenticatorApps(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := types.WebSettings{
		TOTPSecret:     "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ",
		SessionSecret:  "0123456789abcdef0123456789abcdef",
		SessionTimeout: time.Hour,
	}
	a, err := newWebAuth(w, "token")
	if err != nil {
		t.Fatalf("newWebAuth: %v", err)
	}
	h, err := handlers.NewHandler(nil, false, embeddedTemplates, nameOfService, "v1", webHandlerOptions(w, a)...)
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, handlers.SetupPath+"?token=token", nil)
	if err := h.TOTPSetup(c); err != nil {
		t.Fatalf("%s: %v", handlers.SetupPath, err)
	}
	body := rec.Body.String()
	for _, u := range []string{
		"https://play.google.com/store/apps/details?id=com.google.android.apps.authenticator2",
		"https://apps.apple.com/app/google-authenticator/id388497605",
		"https://play.google.com/store/apps/details?id=com.azure.authenticator",
		"https://apps.apple.com/app/microsoft-authenticator/id983156458",
	} {
		if !strings.Contains(body, `href="`+html.EscapeString(u)+`"`) {
			t.Errorf("the setup page lacks a link to %s:\n%s", u, body)
		}
	}
}
