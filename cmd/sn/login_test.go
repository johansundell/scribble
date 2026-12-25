package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/oauth"
	"github.com/johansundell/scribble/router"
	"github.com/johansundell/scribble/store"
	"github.com/joho/godotenv"
)

var loginKey = []byte("abcdefghij0123456789")

// newOAuthServerURL starts a server with OAuth2 login (#184) and returns
// its address.
func newOAuthServerURL(t *testing.T, cfg oauth.Config) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "cli.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, err := auth.New(auth.Config{TOTPKey: loginKey, Secret: []byte(strings.Repeat("k", 32)), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	cfg.Auth, cfg.Tokens = a, s
	o, err := oauth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	h, err := handlers.NewHandler(s, false, fstest.MapFS{}, "test", "dev")
	if err != nil {
		t.Fatal(err)
	}
	r, err := router.NewRouter(router.Config{Handler: h, OAuth: o, LogSink: discardSink{}, Assets: fstest.MapFS{}})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv.URL
}

func loginCode() string { return auth.Code(loginKey, time.Now()) }

// withStdin makes text what sn reads from standard input.
func withStdin(t *testing.T, text string) {
	t.Helper()
	old := stdin
	stdin = strings.NewReader(text)
	t.Cleanup(func() { stdin = old })
}

// dotfile gives the test a home folder of its own, a new temporary one,
// and returns the path of ~/.scribble in it.
func dotfile(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	for _, k := range []string{"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(k, home)
	}
	return filepath.Join(home, ".scribble")
}

func readDotfile(t *testing.T, path string) map[string]string {
	t.Helper()
	env, err := godotenv.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func clearEnv(t *testing.T) {
	t.Setenv("SCRIBBLE_URL", "")
	t.Setenv("SCRIBBLE_TOKEN", "")
}

func TestLoginSavesTokens(t *testing.T) {
	clearEnv(t)
	srvURL := newOAuthServerURL(t, oauth.Config{})
	path := dotfile(t)
	withStdin(t, srvURL+"\n"+loginCode()+"\n")

	var out bytes.Buffer
	if err := runWith(&out, []string{"login"}); err != nil {
		t.Fatal(err)
	}
	env := readDotfile(t, path)
	if env["SCRIBBLE_URL"] != srvURL || env["SCRIBBLE_TOKEN"] == "" || env["SCRIBBLE_REFRESH_TOKEN"] == "" {
		t.Fatalf("~/.scribble = %v", env)
	}
	if exp, err := time.Parse(time.RFC3339, env["SCRIBBLE_TOKEN_EXPIRY"]); err != nil || time.Until(exp) < 23*time.Hour {
		t.Errorf("SCRIBBLE_TOKEN_EXPIRY = %q", env["SCRIBBLE_TOKEN_EXPIRY"])
	}
	if exp, err := time.Parse(time.RFC3339, env["SCRIBBLE_REFRESH_EXPIRY"]); err != nil || time.Until(exp) < 364*24*time.Hour {
		t.Errorf("SCRIBBLE_REFRESH_EXPIRY = %q", env["SCRIBBLE_REFRESH_EXPIRY"])
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v; want 0600", info.Mode().Perm(), err)
	}
	if !strings.Contains(out.String(), "Logged in") {
		t.Errorf("output %q", out.String())
	}
	if err := runWith(&bytes.Buffer{}, []string{"ls"}); err != nil {
		t.Fatalf("ls after login: %v", err)
	}
}

// An empty answer keeps the URL in the file, a token there without a
// refresh token is replaced, and the file's other lines stay. A file another tool made
// readable to others is made private.
func TestLoginKeepsURLAndReplacesOldToken(t *testing.T) {
	clearEnv(t)
	srvURL := newOAuthServerURL(t, oauth.Config{})
	path := dotfile(t)
	writeFile(t, path, "# mine\nurl="+srvURL+"\ntoken=static\nSCRIBBLE_HOTKEY=none\n")
	os.Chmod(path, 0o644)
	withStdin(t, "\n"+loginCode()+"\n")

	if err := runWith(&bytes.Buffer{}, []string{"login"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	text := string(raw)
	for _, gone := range []string{"\nurl=", "token=static"} {
		if strings.Contains(text, gone) {
			t.Errorf("file still has %q:\n%s", gone, text)
		}
	}
	for _, kept := range []string{"# mine\n", "SCRIBBLE_HOTKEY=none\n", `SCRIBBLE_URL="` + srvURL + `"`} {
		if !strings.Contains(text, kept) {
			t.Errorf("file lost %q:\n%s", kept, text)
		}
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, want 0600", info.Mode().Perm())
	}
}

// The URL can be given as an argument instead of answered.
func TestLoginURLArgument(t *testing.T) {
	clearEnv(t)
	srvURL := newOAuthServerURL(t, oauth.Config{})
	path := dotfile(t)
	withStdin(t, loginCode()+"\n")
	if err := runWith(&bytes.Buffer{}, []string{"login", srvURL}); err != nil {
		t.Fatal(err)
	}
	if got := readDotfile(t, path)["SCRIBBLE_URL"]; got != srvURL {
		t.Errorf("SCRIBBLE_URL = %q", got)
	}
}

func TestLoginWrongCode(t *testing.T) {
	clearEnv(t)
	srvURL := newOAuthServerURL(t, oauth.Config{})
	path := dotfile(t)
	wrong := "000000"
	if wrong == loginCode() {
		wrong = "111111"
	}
	withStdin(t, srvURL+"\n"+wrong+"\n")
	err := runWith(&bytes.Buffer{}, []string{"login"})
	if err == nil || !strings.Contains(err.Error(), "wrong") {
		t.Fatalf("err = %v, want a wrong code", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("a failed login wrote ~/.scribble")
	}
}

func TestLogoutRemovesTokens(t *testing.T) {
	clearEnv(t)
	srvURL := newOAuthServerURL(t, oauth.Config{})
	path := dotfile(t)
	withStdin(t, srvURL+"\n"+loginCode()+"\n")
	if err := runWith(&bytes.Buffer{}, []string{"login"}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := runWith(&out, []string{"logout"}); err != nil {
		t.Fatal(err)
	}
	env := readDotfile(t, path)
	if env["SCRIBBLE_URL"] != srvURL {
		t.Errorf("logout dropped the URL: %v", env)
	}
	for _, k := range []string{"SCRIBBLE_TOKEN", "SCRIBBLE_REFRESH_TOKEN", "SCRIBBLE_TOKEN_EXPIRY", "SCRIBBLE_REFRESH_EXPIRY"} {
		if _, ok := env[k]; ok {
			t.Errorf("logout kept %s", k)
		}
	}
	err := runWith(&bytes.Buffer{}, []string{"ls"})
	if err == nil || !strings.Contains(err.Error(), "sn login") {
		t.Errorf("ls after logout: %v, want a hint to log in", err)
	}
}

// An expired access token is renewed with the refresh token, and the new
// tokens are saved for the next run.
func TestRefreshedTokensAreSaved(t *testing.T) {
	clearEnv(t)
	srvURL := newOAuthServerURL(t, oauth.Config{})
	path := dotfile(t)
	withStdin(t, srvURL+"\n"+loginCode()+"\n")
	if err := runWith(&bytes.Buffer{}, []string{"login"}); err != nil {
		t.Fatal(err)
	}
	before := readDotfile(t, path)
	// Pretend the access token has expired.
	raw, _ := os.ReadFile(path)
	text := strings.Replace(string(raw), before["SCRIBBLE_TOKEN_EXPIRY"], time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), 1)
	writeFile(t, path, text)

	if err := runWith(&bytes.Buffer{}, []string{"ls"}); err != nil {
		t.Fatal(err)
	}
	after := readDotfile(t, path)
	if after["SCRIBBLE_TOKEN"] == before["SCRIBBLE_TOKEN"] || after["SCRIBBLE_REFRESH_TOKEN"] == before["SCRIBBLE_REFRESH_TOKEN"] {
		t.Fatal("refreshed tokens were not saved")
	}
	if err := runWith(&bytes.Buffer{}, []string{"ls"}); err != nil {
		t.Fatalf("ls with the saved tokens: %v", err)
	}
}

// expireSavedToken makes the access token saved at path look expired, so the
// next command renews the login.
func expireSavedToken(t *testing.T, path string) {
	t.Helper()
	setInDotfile(t, path, "SCRIBBLE_TOKEN_EXPIRY", time.Now().Add(-time.Hour).UTC().Format(time.RFC3339))
}

// startEdit runs sn edit on the note title, with an editor that adds "new" to
// it, and returns once the editor is open. The function it returns closes the
// editor and returns the error of sn edit.
func startEdit(t *testing.T, title string) (finish func() error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake editor is a shell script")
	}
	dir := t.TempDir()
	opened, closeIt := filepath.Join(dir, "opened"), filepath.Join(dir, "close")
	script := writeFile(t, filepath.Join(dir, "editor"), `echo new >> "$1"
touch "`+opened+`"
i=0
while [ ! -e "`+closeIt+`" ] && [ $i -lt 100 ]; do sleep 0.1; i=$((i+1)); done
`)
	t.Setenv("TMPDIR", dir)
	t.Setenv("VISUAL", "sh "+script)
	edited := make(chan error, 1)
	go func() { edited <- runWith(&bytes.Buffer{}, []string{"edit", title}) }()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(opened); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the editor did not open")
		}
	}
	return func() error {
		writeFile(t, closeIt, "")
		return <-edited
	}
}

// captureStderr sends os.Stderr to a file for the rest of the test. The
// function it returns reads what was written so far.
func captureStderr(t *testing.T) (written func() string) {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = f
	t.Cleanup(func() { os.Stderr = old; f.Close() })
	return func() string {
		b, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
}

// loginTo runs sn login for the server at url.
func loginTo(t *testing.T, url string) {
	t.Helper()
	withStdin(t, loginCode()+"\n")
	if err := runWith(&bytes.Buffer{}, []string{"login", url}); err != nil {
		t.Fatal(err)
	}
}

// shortTTL is an access token lifetime within the client's renewal margin,
// so sn renews the login before every request.
const shortTTL = 30 * time.Second

// sn edit saves although another sn command renewed the login while the
// editor was open (#268).
func TestEditSavesAfterAnotherCommandRenewedTheLogin(t *testing.T) {
	path := loggedIn(t)
	if err := runWith(&bytes.Buffer{}, []string{"new", "Ideas", "old"}); err != nil {
		t.Fatal(err)
	}
	finish := startEdit(t, "Ideas")
	expireSavedToken(t, path)
	lsErr := runWith(&bytes.Buffer{}, []string{"ls"})
	if err := finish(); err != nil {
		t.Errorf("edit: %v", err)
	}
	if lsErr != nil {
		t.Fatalf("ls: %v", lsErr)
	}
	var out bytes.Buffer
	if err := runWith(&out, []string{"show", "Ideas"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "new") {
		t.Errorf("note = %q, want the edit in it", out.String())
	}
}

// A login renewed while the config file was given another login, or none, is
// not saved over it, and the edit still reaches the server it is for (#296).
func TestRenewedLoginIsNotSavedOverAnother(t *testing.T) {
	cases := map[string]func(t *testing.T, path, url string, other client.Tokens){
		"login to another server": func(t *testing.T, _, _ string, _ client.Tokens) {
			loginTo(t, newOAuthServerURL(t, oauth.Config{}))
		},
		"new login to the same server": func(t *testing.T, path, url string, other client.Tokens) {
			if err := saveLogin(path, url, other); err != nil {
				t.Fatal(err)
			}
		},
		"logout": func(t *testing.T, _, _ string, _ client.Tokens) {
			if err := runWith(&bytes.Buffer{}, []string{"logout"}); err != nil {
				t.Fatal(err)
			}
		},
		"deleted file": func(t *testing.T, path, _ string, _ client.Tokens) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			clearEnv(t)
			path := dotfile(t)
			url := newOAuthServerURL(t, oauth.Config{AccessTTL: shortTTL})
			loginTo(t, url)
			// A second login to the same server, with the next code.
			c := client.New(url, "")
			c.ClientID = client.ClientCLI
			other, err := c.Login(t.Context(), auth.Code(loginKey, time.Now().Add(30*time.Second)))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.Create(t.Context(), "# Ideas\n\nold\n"); err != nil {
				t.Fatal(err)
			}

			stderr := captureStderr(t)
			finish := startEdit(t, "Ideas")
			change(t, path, url, other)
			want, wantErr := os.ReadFile(path)
			if err := finish(); err != nil {
				t.Errorf("edit: %v", err)
			}

			got, gotErr := os.ReadFile(path)
			if string(got) != string(want) || os.IsNotExist(gotErr) != os.IsNotExist(wantErr) {
				t.Errorf("file = %q, %v; want it left as %q, %v", got, gotErr, want, wantErr)
			}
			const line = "sn: did not save the renewed login: ~/.scribble now holds another login, or none\n"
			if got := stderr(); got != line {
				t.Errorf("stderr = %q, want %q", got, line)
			}
			n, err := c.ByTitle(t.Context(), "Ideas")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(n.Body, "new") {
				t.Errorf("note = %q, want the edit in it", n.Body)
			}
		})
	}
}

// After sn takes over a login another command renewed, it can renew that one
// in turn and save it (#296).
func TestLoginRenewedElsewhereIsRenewedAndSaved(t *testing.T) {
	clearEnv(t)
	path := dotfile(t)
	loginTo(t, newOAuthServerURL(t, oauth.Config{AccessTTL: shortTTL}))
	if err := runWith(&bytes.Buffer{}, []string{"new", "Ideas", "old"}); err != nil {
		t.Fatal(err)
	}
	stderr := captureStderr(t)
	finish := startEdit(t, "Ideas")
	lsErr := runWith(&bytes.Buffer{}, []string{"ls"})
	renewed := readDotfile(t, path)
	if err := finish(); err != nil {
		t.Errorf("edit: %v", err)
	}
	if lsErr != nil {
		t.Fatalf("ls: %v", lsErr)
	}
	if got := readDotfile(t, path); got[keyRefresh] == renewed[keyRefresh] {
		t.Error("the login renewed again was not saved")
	}
	if got := stderr(); got != "" {
		t.Errorf("stderr = %q, want none", got)
	}
	if err := runWith(&bytes.Buffer{}, []string{"ls"}); err != nil {
		t.Errorf("ls with the saved login: %v", err)
	}
}

// When saving a renewed login fails, the next renewal in the same command
// saves it (#296).
func TestFailedSaveIsMadeUpForByTheNext(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a folder that cannot be written to")
	}
	clearEnv(t)
	path := dotfile(t)
	loginTo(t, newOAuthServerURL(t, oauth.Config{AccessTTL: shortTTL}))
	if err := runWith(&bytes.Buffer{}, []string{"new", "Ideas", "old"}); err != nil {
		t.Fatal(err)
	}
	home := filepath.Dir(path)
	if err := os.Chmod(home, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(home, 0o700) })
	stderr := captureStderr(t)
	finish := startEdit(t, "Ideas") // renews to get the note
	if got := stderr(); !strings.Contains(got, "cannot save the renewed login") {
		t.Errorf("stderr = %q, want a failed save", got)
	}
	if err := os.Chmod(home, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := finish(); err != nil {
		t.Errorf("edit: %v", err)
	}
	if got := stderr(); strings.Contains(got, "another login") {
		t.Errorf("stderr = %q, want no word of another login", got)
	}
	if err := runWith(&bytes.Buffer{}, []string{"ls"}); err != nil {
		t.Errorf("ls with the saved login: %v", err)
	}
}

// Commands started together with an expired access token all work: one
// renews the login and the others use what it saved (#268).
func TestCommandsRenewingTheLoginTogether(t *testing.T) {
	path := loggedIn(t)
	expireSavedToken(t, path)
	const n = 4
	errs := make(chan error, n)
	for range n {
		go func() { errs <- runWith(&bytes.Buffer{}, []string{"ls"}) }()
	}
	for range n {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}

// The saved login is read again only while it is for the same server, so
// that one server's tokens are never sent to another (#268).
func TestSavedTokensOnlyForTheSameServer(t *testing.T) {
	clearEnv(t)
	path := writeFile(t, filepath.Join(t.TempDir(), "dot"), "SCRIBBLE_URL=https://a\nSCRIBBLE_TOKEN=t\nSCRIBBLE_REFRESH_TOKEN=r\n")
	if got := savedTokens(config{URL: "https://a/", Source: path}); got.Access != "t" || got.Refresh != "r" {
		t.Errorf("same server: %+v", got)
	}
	if got := savedTokens(config{URL: "https://b", Source: path}); got != (client.Tokens{}) {
		t.Errorf("another server: %+v, want none", got)
	}
	// The environment doesn't say which server the file is for (#296).
	t.Setenv("SCRIBBLE_URL", "https://b")
	if got := savedTokens(config{URL: "https://b", Source: path}); got != (client.Tokens{}) {
		t.Errorf("another server, in SCRIBBLE_URL: %+v, want none", got)
	}
	noURL := writeFile(t, filepath.Join(t.TempDir(), "dot"), "SCRIBBLE_TOKEN=t\nSCRIBBLE_REFRESH_TOKEN=r\n")
	if got := savedTokens(config{URL: client.DefaultURL, Source: noURL}); got.Refresh != "r" {
		t.Errorf("no address, default server: %+v", got)
	}
	if got := savedTokens(config{URL: "https://b", Source: noURL}); got != (client.Tokens{}) {
		t.Errorf("no address, another server: %+v, want none", got)
	}
}

// SCRIBBLE_TOKEN in the environment is used as it is: the refresh token
// in the file is not used with it.
func TestEnvTokenIgnoresSavedRefreshToken(t *testing.T) {
	cfg, err := resolveConfig(envOf(map[string]string{"SCRIBBLE_TOKEN": "static"}), []string{
		writeFile(t, filepath.Join(t.TempDir(), "dot"), "SCRIBBLE_TOKEN=a\nSCRIBBLE_REFRESH_TOKEN=r\nSCRIBBLE_TOKEN_EXPIRY=2030-01-01T00:00:00Z\nSCRIBBLE_REFRESH_EXPIRY=2031-01-01T00:00:00Z\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "static" || cfg.Refresh != "" || !cfg.Expiry.IsZero() || !cfg.RefreshExpiry.IsZero() {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestResolveConfigReadsOAuthTokens(t *testing.T) {
	cfg, err := resolveConfig(envOf(nil), []string{
		writeFile(t, filepath.Join(t.TempDir(), "dot"), "SCRIBBLE_TOKEN=a\nSCRIBBLE_REFRESH_TOKEN=r\nSCRIBBLE_TOKEN_EXPIRY=2030-01-01T00:00:00Z\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Token != "a" || cfg.Refresh != "r" || !cfg.Expiry.Equal(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("cfg = %+v", cfg)
	}
}

// The refresh token's expiry is read under its canonical name and the
// lower-case ones (#193).
func TestResolveConfigReadsRefreshExpiry(t *testing.T) {
	want := time.Date(2031, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, key := range []string{"SCRIBBLE_REFRESH_EXPIRY", "scribble_refresh_expiry", "refresh_expiry"} {
		cfg, err := resolveConfig(envOf(nil), []string{
			writeFile(t, filepath.Join(t.TempDir(), "dot"), "SCRIBBLE_TOKEN=a\nSCRIBBLE_REFRESH_TOKEN=r\n"+key+"=2031-01-01T00:00:00Z\n"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.RefreshExpiry.Equal(want) {
			t.Errorf("%s: RefreshExpiry = %v, want %v", key, cfg.RefreshExpiry, want)
		}
	}
}

// A login replaces a refresh expiry saved under another spelling.
func TestLoginReplacesOtherRefreshExpirySpellings(t *testing.T) {
	path := writeFile(t, filepath.Join(t.TempDir(), "dot"), "refresh_expiry=2020-01-01T00:00:00Z\n")
	exp := time.Date(2031, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := saveLogin(path, "https://a", client.Tokens{Access: "a", Refresh: "r", RefreshExpiry: exp}); err != nil {
		t.Fatal(err)
	}
	env := readDotfile(t, path)
	if _, ok := env["refresh_expiry"]; ok {
		t.Errorf("old spelling kept: %v", env)
	}
	if env["SCRIBBLE_REFRESH_EXPIRY"] != "2031-01-01T00:00:00Z" {
		t.Errorf("SCRIBBLE_REFRESH_EXPIRY = %q", env["SCRIBBLE_REFRESH_EXPIRY"])
	}
}
