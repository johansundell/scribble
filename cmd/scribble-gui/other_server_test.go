package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/johansundell/scribble/client"
)

const savedForB = "SCRIBBLE_URL=https://b.example/\nSCRIBBLE_TOKEN=b-access\nSCRIBBLE_REFRESH_TOKEN=b-refresh\nSCRIBBLE_HOTKEY=none\n"

// startWith starts as main does, with file as the .env file and env in the
// environment. It returns the login to use and loadEnv's error.
func startWith(t *testing.T, file string, env map[string]string) (client.Tokens, error) {
	t.Helper()
	for _, k := range []string{envURL, envToken, envRefresh, envExpiry, envRefreshExpiry, "SCRIBBLE_HOTKEY"} {
		t.Setenv(k, "") // restored after the test
		os.Unsetenv(k)
	}
	for k, v := range env {
		os.Setenv(k, v)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	overridden := envOverrides()
	err := loadEnv(dir)
	return savedLogin(overridden), err
}

func TestSetupMessageNamesBothServers(t *testing.T) {
	tok, err := startWith(t, savedForB, map[string]string{envURL: "https://a.example/"})
	const want = "Not logged in to https://a.example, the address in SCRIBBLE_URL. The saved login is for https://b.example. Choose Settings… to log in, which replaces it, or unset SCRIBBLE_URL and start again."
	if got := setupMessage(err, tok); got != want {
		t.Errorf("the setup screen says\n%s\nwant\n%s", got, want)
	}
	if got := os.Getenv("SCRIBBLE_HOTKEY"); got != "none" {
		t.Errorf("SCRIBBLE_HOTKEY = %q, want the file's other settings loaded", got)
	}

	// Without a login in the file there is no other server to name.
	tok, err = startWith(t, "SCRIBBLE_URL=https://b.example\n", map[string]string{envURL: "https://a.example"})
	if got := setupMessage(err, tok); !strings.HasPrefix(got, "Not logged in. ") {
		t.Errorf("with no saved login the setup screen says %q", got)
	}
}

func TestLoginToStartWith(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		env        map[string]string
		want       client.Tokens
	}{
		{"address from the file", savedForB, nil, client.Tokens{Access: "b-access", Refresh: "b-refresh"}},
		{"same address but for the trailing /", savedForB, map[string]string{envURL: "https://b.example"},
			client.Tokens{Access: "b-access", Refresh: "b-refresh"}},
		{"no address in the file, default server", "SCRIBBLE_TOKEN=t\n", map[string]string{envURL: client.DefaultURL}, client.Tokens{Access: "t"}},
		{"token and address in the environment", savedForB, map[string]string{envURL: "https://a.example", envToken: "env-token"},
			client.Tokens{Access: "env-token"}},
		{"token in the environment, address from the file", savedForB, map[string]string{envToken: "env-token"}, client.Tokens{Access: "env-token"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok, err := startWith(t, tc.file, tc.env)
			if msg := setupMessage(err, tok); msg != "" {
				t.Errorf("the setup screen says %q, want the notes", msg)
			}
			if tok != tc.want {
				t.Errorf("login = %+v, want %+v", tok, tc.want)
			}
		})
	}
}

// The saved login is not sent to another server named in SCRIBBLE_URL (#299).
func TestSavedLoginIsNotSentToAnotherServer(t *testing.T) {
	for name, file := range map[string]string{
		"access token in use":  savedForB,
		"expired access token": savedForB + "SCRIBBLE_TOKEN_EXPIRY=2020-01-01T00:00:00Z\n",
		"file with no address": "SCRIBBLE_TOKEN=b-access\nSCRIBBLE_REFRESH_TOKEN=b-refresh\n",
	} {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var sent strings.Builder
			a := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				mu.Lock()
				defer mu.Unlock()
				sent.WriteString(r.Header.Get("Authorization") + "\n" + string(body) + "\n")
				w.WriteHeader(http.StatusUnauthorized)
			}))
			t.Cleanup(a.Close)

			tok, _ := startWith(t, file, map[string]string{envURL: a.URL})
			c, _ := newClient(client.ServerURL(), "dev", tok, func() (string, error) { return "", os.ErrNotExist })
			_, _ = c.List(context.Background(), "") // refused
			mu.Lock()
			defer mu.Unlock()
			if got := sent.String(); strings.Contains(got, "b-access") || strings.Contains(got, "b-refresh") {
				t.Errorf("the other server was sent the saved login:\n%s", got)
			}
		})
	}
}
