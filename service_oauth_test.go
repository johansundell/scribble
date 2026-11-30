package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/types"
)

// OAuth login (#184) is on only with the web app's authenticator code and
// a SQLite database to keep the tokens in. It is the only API login
// (#223), so without it the server must not start.
func TestNewAPIOAuth(t *testing.T) {
	original := settings
	defer func() { settings = original }()

	webAuth, err := newWebAuth(types.WebSettings{TOTPSecret: "gezd gnbv gy3t qojq gezd gnbv gy3t qojq", SessionSecret: "0123456789abcdef0123456789abcdef", SessionTimeout: time.Hour}, "token")
	if err != nil {
		t.Fatal(err)
	}
	sqlite, err := store.NewSQLite(filepath.Join(t.TempDir(), "o.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlite.Close()

	settings.Storage = types.StorageSQLite
	if o, err := newAPIOAuth(nil, sqlite); err == nil || !strings.Contains(err.Error(), "WEB_TOTP_SECRET") {
		t.Errorf("web app off: %v, %v; want an error naming WEB_TOTP_SECRET", o, err)
	}
	if o, err := newAPIOAuth(webAuth, sqlite); err != nil || o == nil {
		t.Errorf("sqlite: %v, %v; want a server", o, err)
	}
	settings.Storage = types.StorageFileMaker
	if o, err := newAPIOAuth(webAuth, &deadlineStore{}); err == nil || !strings.Contains(err.Error(), "STORAGE=sqlite") {
		t.Errorf("filemaker: %v, %v; want an error naming STORAGE=sqlite", o, err)
	}
}
