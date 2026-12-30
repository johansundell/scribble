package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/types"
)

func TestStart_InvalidTimeoutReturnsError(t *testing.T) {
	settings := types.AppSettings{Port: ":8080", Timeout: 0}
	if err := settings.Validate(); err == nil {
		t.Fatal("expected validation to fail with an invalid timeout")
	}
}

func TestStart_DatabaseInitializationErrorReturnsError(t *testing.T) {
	originalConstructor := newSQLiteStore
	newSQLiteStore = func(string) (*store.SQLStore, error) {
		return nil, errors.New("database unavailable")
	}
	defer func() { newSQLiteStore = originalConstructor }()

	originalSettings := settings
	settings = types.AppSettings{Port: ":8080", Timeout: 15 * time.Second}
	defer func() { settings = originalSettings }()

	p := &program{}
	if err := p.run(make(chan error, 1)); err == nil {
		t.Fatal("expected run to return the database initialization error")
	}
}

func TestNewWebAuth(t *testing.T) {
	a, err := newWebAuth(types.WebSettings{}, "token")
	if err != nil || a != nil {
		t.Errorf("web off: got %v, %v; want nil, nil", a, err)
	}

	// Spaces and lower case, as some apps show a secret, are fine.
	a, err = newWebAuth(types.WebSettings{TOTPSecret: "gezd gnbv gy3t qojq gezd gnbv gy3t qojq", SessionSecret: "0123456789abcdef0123456789abcdef", SessionTimeout: time.Hour}, "token")
	if err != nil || a == nil {
		t.Fatalf("web on: got %v, %v", a, err)
	}
	if err := a.Login("127.0.0.1", auth.Code([]byte("12345678901234567890"), time.Now())); err != nil {
		t.Errorf("the configured secret's code doesn't log in: %v", err)
	}
	if err := a.Setup("127.0.0.1", "token"); err != nil {
		t.Errorf("SETUP_TOKEN doesn't open the setup page: %v", err)
	}
}

// PUBLIC_DEMO turns off the lock for everyone (#175): many wrong codes, each
// from its own address, never lock web login.
func TestNewWebAuth_PublicDemoNeverLocks(t *testing.T) {
	w := types.WebSettings{TOTPSecret: "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", SessionSecret: "0123456789abcdef0123456789abcdef", SessionTimeout: time.Hour}
	for _, demo := range []bool{false, true} {
		w.PublicDemo = demo
		a, err := newWebAuth(w, "token")
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < auth.DefaultAlertFailures; i++ {
			_ = a.Login(fmt.Sprintf("10.1.0.%d", i), "000000")
		}
		if a.Locked() == demo {
			t.Errorf("PUBLIC_DEMO=%v: Locked() = %v after %d wrong codes", demo, a.Locked(), auth.DefaultAlertFailures)
		}
	}
}

// A public demo has no news, and the log says so (#347).
func TestNewNews(t *testing.T) {
	var logged bytes.Buffer
	w := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(w)

	on := types.AppSettings{NewsFile: "/var/lib/scribble/news"}
	if newNews(types.AppSettings{}) != nil || newNews(on) == nil {
		t.Error("want news only with NEWS_FILE")
	}
	if logged.Len() != 0 {
		t.Errorf("logged %q", logged.String())
	}
	on.Web.PublicDemo = true
	if newNews(on) != nil {
		t.Error("a public demo has news")
	}
	if !strings.Contains(logged.String(), "NEWS_FILE is ignored") {
		t.Errorf("logged %q", logged.String())
	}
}

func TestEnsureSetupToken(t *testing.T) {
	orig := settings.SetupToken
	defer func() { settings.SetupToken = orig }()

	settings.SetupToken = ""
	ensureSetupToken()
	first := settings.SetupToken
	if first == "" {
		t.Fatal("expected a generated token, got empty string")
	}

	settings.SetupToken = ""
	ensureSetupToken()
	if settings.SetupToken == first {
		t.Errorf("expected a new random token on each call, got %q twice", first)
	}

	settings.SetupToken = "configured"
	ensureSetupToken()
	if settings.SetupToken != "configured" {
		t.Errorf("expected configured token to be kept, got %q", settings.SetupToken)
	}
}

func TestStart_UsesConfiguredSqlitePath(t *testing.T) {
	var capturedPath string
	originalConstructor := newSQLiteStore
	newSQLiteStore = func(path string) (*store.SQLStore, error) {
		capturedPath = path
		return nil, errors.New("stop here")
	}
	defer func() { newSQLiteStore = originalConstructor }()

	originalSettings := settings
	settings = types.AppSettings{Port: ":8080", Timeout: 15 * time.Second, SqlitePath: "/custom/data/my.db"}
	defer func() { settings = originalSettings }()

	p := &program{}
	_ = p.run(make(chan error, 1))

	if capturedPath != "/custom/data/my.db" {
		t.Errorf("expected sqlite path /custom/data/my.db, got %q", capturedPath)
	}
}
