package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/johansundell/scribble/client"
)

// recorder is a server that refuses every request and keeps what it was sent.
type recorder struct {
	URL string

	mu   sync.Mutex
	sent strings.Builder
}

func newRecorder(t *testing.T) *recorder {
	t.Helper()
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		rec.mu.Lock()
		defer rec.mu.Unlock()
		rec.sent.WriteString(r.Header.Get("Authorization") + "\n" + string(body) + "\n")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	rec.URL = srv.URL
	return rec
}

func (r *recorder) got() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sent.String()
}

const savedForB = "SCRIBBLE_URL=https://b.example/\nSCRIBBLE_TOKEN=b-access\nSCRIBBLE_REFRESH_TOKEN=b-refresh\n"

// The saved login is not sent to another server named in SCRIBBLE_URL, and
// the error names both (#299).
func TestSavedLoginIsNotSentToAnotherServer(t *testing.T) {
	for name, tc := range map[string]struct{ file, savedFor string }{
		"access token in use":  {savedForB, "https://b.example"},
		"expired access token": {savedForB + "SCRIBBLE_TOKEN_EXPIRY=2020-01-01T00:00:00Z\n", "https://b.example"},
		"file with no address": {"token=b-access\nrefresh_token=b-refresh\n", client.DefaultURL},
	} {
		t.Run(name, func(t *testing.T) {
			clearEnv(t)
			writeFile(t, dotfile(t), tc.file)
			a := newRecorder(t)
			t.Setenv("SCRIBBLE_URL", a.URL+"/")

			err := runWith(&bytes.Buffer{}, []string{"ls"})
			want := "not logged in to " + a.URL + ": ~/.scribble holds the login to " + tc.savedFor +
				". Unset SCRIBBLE_URL to use that one, or run sn login to replace it"
			if err == nil || err.Error() != want {
				t.Errorf("ls: %v\nwant %s", err, want)
			}
			var out bytes.Buffer
			_ = runWith(&out, []string{"version"}) // the server refuses this too
			if want := "token: (not logged in; the config file holds the login to " + tc.savedFor + ")\n"; !strings.Contains(out.String(), want) {
				t.Errorf("version printed\n%s\nwant it to contain %q", out.String(), want)
			}
			if got := a.got(); strings.Contains(got, "b-access") || strings.Contains(got, "b-refresh") {
				t.Errorf("the other server was sent the saved login:\n%s", got)
			}
		})
	}
}

// A refresh token without an access token is no login, but is kept from
// another server too.
func TestRefreshTokenAloneIsNotUsedForAnotherServer(t *testing.T) {
	path := writeFile(t, dotfile(t), "url=https://b.example\nrefresh_token=b-refresh\n")
	cfg, err := resolveConfig(envOf(map[string]string{"SCRIBBLE_URL": "https://a.example"}), []string{path})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Refresh != "" {
		t.Errorf("Refresh = %q, want none", cfg.Refresh)
	}
}

func TestSavedLoginIsUsedForItsOwnServer(t *testing.T) {
	for _, tc := range []struct{ name, file, env string }{
		{"same address", "url=https://b.example\n", "https://b.example"},
		{"trailing / in the environment", "url=https://b.example\n", "https://b.example/"},
		{"trailing / in the file", "url=https://b.example/\n", "https://b.example"},
		{"no address in the file, default server", "", client.DefaultURL},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeFile(t, dotfile(t), tc.file+"token=t\nrefresh_token=r\n")
			cfg, err := resolveConfig(envOf(map[string]string{"SCRIBBLE_URL": tc.env}), []string{path})
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Token != "t" || cfg.Refresh != "r" {
				t.Errorf("cfg = %+v, want the saved login", cfg)
			}
		})
	}
}

// http:// and https:// are different servers, as sn cannot tell.
func TestSavedLoginIsNotUsedForAnotherScheme(t *testing.T) {
	path := writeFile(t, dotfile(t), savedForB)
	cfg, err := resolveConfig(envOf(map[string]string{"SCRIBBLE_URL": "http://b.example"}), []string{path})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "" || cfg.Refresh != "" {
		t.Errorf("cfg = %+v, want no tokens", cfg)
	}
}

// SCRIBBLE_TOKEN is sent to the server in SCRIBBLE_URL, or else the file's.
func TestEnvTokenIsSentWhicheverServerTheFileIsFor(t *testing.T) {
	for name, inEnv := range map[string]bool{"address in the environment": true, "address in the file": false} {
		t.Run(name, func(t *testing.T) {
			clearEnv(t)
			a := newRecorder(t)
			file := savedForB
			if inEnv {
				t.Setenv("SCRIBBLE_URL", a.URL)
			} else {
				file = "url=" + a.URL + "\ntoken=b-access\nrefresh_token=b-refresh\n"
			}
			writeFile(t, dotfile(t), file)
			t.Setenv("SCRIBBLE_TOKEN", "env-token")

			_ = runWith(&bytes.Buffer{}, []string{"ls"}) // refused
			if got := a.got(); !strings.Contains(got, "Bearer env-token") || strings.Contains(got, "b-") {
				t.Errorf("the server was sent\n%s\nwant the token from the environment only", got)
			}
		})
	}
}

// sn logout clears the file whichever server it is for, and says which.
func TestLogoutNamesTheServer(t *testing.T) {
	clearEnv(t)
	path := writeFile(t, dotfile(t), savedForB)
	t.Setenv("SCRIBBLE_URL", "https://a.example")
	var out bytes.Buffer
	if err := runWith(&out, []string{"logout"}); err != nil {
		t.Fatal(err)
	}
	if want := "Logged out of https://b.example; removed the tokens from ~/.scribble\n"; out.String() != want {
		t.Errorf("printed %q, want %q", out.String(), want)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "SCRIBBLE_URL=https://b.example/\n" {
		t.Errorf("file = %q, %v; want only the address left", b, err)
	}
}
