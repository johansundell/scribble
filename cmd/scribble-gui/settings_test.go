package main

import (
	"context"
	"maps"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/envfile"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/oauth"
	"github.com/johansundell/scribble/router"
	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/types"
	"github.com/joho/godotenv"
)

var loginKey = []byte("abcdefghij0123456789")

func loginCode() string { return auth.Code(loginKey, time.Now()) }

// discardSink drops request log entries.
type discardSink struct{}

func (discardSink) Enqueue(types.UsageLog) {}

// newOAuthServerURL starts a server with OAuth2 login (#184) and returns
// its address.
func newOAuthServerURL(t *testing.T) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "gui.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, err := auth.New(auth.Config{TOTPKey: loginKey, Secret: []byte(strings.Repeat("k", 32)), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	o, err := oauth.New(oauth.Config{Auth: a, Tokens: s})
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

func readEnvFile(t *testing.T, path string) map[string]string {
	t.Helper()
	env, err := godotenv.Read(path)
	if err != nil {
		t.Fatalf("the written .env does not parse: %v", err)
	}
	return env
}

func TestSaveLoginWritesDotEnvAndSetsTheEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("SCRIBBLE_HOTKEY=none\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{envURL, envToken, envRefresh, envExpiry, envRefreshExpiry} {
		t.Setenv(k, "")
	}
	exp := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	refreshExp := time.Date(2031, 1, 2, 3, 4, 5, 0, time.UTC)
	tok := client.Tokens{Access: "a", Refresh: "r", Expiry: exp, RefreshExpiry: refreshExp}

	if err := saveLogin(path, "https://notes.example", tok); err != nil {
		t.Fatal(err)
	}

	env := readEnvFile(t, path)
	want := map[string]string{envURL: "https://notes.example", envToken: "a", envRefresh: "r", envExpiry: "2030-01-02T03:04:05Z", envRefreshExpiry: "2031-01-02T03:04:05Z", "SCRIBBLE_HOTKEY": "none"}
	if !maps.Equal(env, want) {
		t.Errorf(".env holds %v, want %v", env, want)
	}
	if got := savedLogin(gui.Overridden{}); got != tok {
		t.Errorf("the saved login in the environment for this run is %+v", got)
	}
}

// A SCRIBBLE_TOKEN from the environment is static; the saved refresh
// token is not used with it.
func TestSavedLoginWithAnOverriddenToken(t *testing.T) {
	t.Setenv(envToken, "static")
	t.Setenv(envRefresh, "r")
	t.Setenv(envExpiry, "2030-01-02T03:04:05Z")
	t.Setenv(envRefreshExpiry, "2031-01-02T03:04:05Z")
	if got := savedLogin(gui.Overridden{Token: true}); got != (client.Tokens{Access: "static"}) {
		t.Errorf("savedLogin = %+v, want the static token only", got)
	}
}

func TestLoginWithACode(t *testing.T) {
	for _, k := range []string{envURL, envToken, envRefresh, envExpiry, envRefreshExpiry} {
		t.Setenv(k, "")
	}
	srvURL := newOAuthServerURL(t)
	path := filepath.Join(t.TempDir(), ".env")

	wrong := "000000"
	if wrong == loginCode() {
		wrong = "111111"
	}
	if _, err := login(path, "dev", gui.Settings{URL: srvURL, Code: wrong}); err == nil || !strings.Contains(err.Error(), "wrong") {
		t.Fatalf("wrong code: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("a failed login wrote the .env file")
	}

	tok, err := login(path, "dev", gui.Settings{URL: srvURL + "/", Code: loginCode()})
	if err != nil {
		t.Fatal(err)
	}
	env := readEnvFile(t, path)
	if env[envURL] != srvURL || env[envToken] != tok.Access || env[envRefresh] != tok.Refresh || tok.Refresh == "" || env[envRefreshExpiry] == "" {
		t.Fatalf(".env holds %v after logging in with %+v", env, tok)
	}

	// The client renews the token and saves the new one.
	tok.Expiry = time.Now().Add(-time.Minute)
	c, _ := newClient(srvURL, "dev", tok, func() (string, error) { return path, nil })
	if _, err := c.List(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if env := readEnvFile(t, path); env[envToken] == tok.Access || env[envToken] != c.Tokens().Access {
		t.Errorf("the renewed token was not saved: %v", env)
	}
}

// loggedIn starts a server, logs in to it and saves that in a .env file. It
// returns the app's client for that login, and the file's path.
func loggedIn(t *testing.T) (*client.Client, string) {
	t.Helper()
	for _, k := range []string{envURL, envToken, envRefresh, envExpiry, envRefreshExpiry} {
		t.Setenv(k, "")
	}
	srvURL := newOAuthServerURL(t)
	path := filepath.Join(t.TempDir(), ".env")
	tok, err := login(path, "dev", gui.Settings{URL: srvURL, Code: loginCode()})
	if err != nil {
		t.Fatal(err)
	}
	c, _ := newClient(srvURL, "dev", tok, func() (string, error) { return path, nil })
	return c, path
}

// nextCode is the code after loginCode's, for a second login: the server
// takes each code once.
func nextCode() string { return auth.Code(loginKey, time.Now().Add(30*time.Second)) }

// captureStderr sends this process's stderr to a file until the test ends.
// written returns what is in it so far.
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

// wantSaved checks that the .env file at path holds the login c uses.
func wantSaved(t *testing.T, c *client.Client, path string) {
	t.Helper()
	env, tok := readEnvFile(t, path), c.Tokens()
	if env[envToken] != tok.Access || env[envRefresh] != tok.Refresh {
		t.Errorf("the renewed login %+v was not saved: %v", tok, env)
	}
}

// Renewed tokens are saved only over the login they renew: a logout, another
// login to the same server or a deleted file stays, and the app keeps
// working (#298).
func TestRenewedLoginIsNotSavedOverAnother(t *testing.T) {
	for name, change := range map[string]func(t *testing.T, c *client.Client, path string){
		"logout": func(t *testing.T, _ *client.Client, path string) {
			// As sn logout does.
			if err := envfile.Write(path, nil, envToken, envRefresh, envExpiry, envRefreshExpiry); err != nil {
				t.Fatal(err)
			}
		},
		"new login to the same server": func(t *testing.T, c *client.Client, path string) {
			other := client.New(c.BaseURL, "")
			other.ClientID = client.ClientCLI
			tok, err := other.Login(t.Context(), nextCode())
			if err != nil {
				t.Fatal(err)
			}
			if err := envfile.Write(path, tokenVars(tok)); err != nil {
				t.Fatal(err)
			}
		},
		"deleted file": func(t *testing.T, _ *client.Client, path string) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			c, path := loggedIn(t)
			first := c.Tokens()
			change(t, c, path)
			want, wantErr := os.ReadFile(path)
			stderr := captureStderr(t)

			if err := c.Refresh(t.Context()); err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(path)
			if string(got) != string(want) || os.IsNotExist(err) != os.IsNotExist(wantErr) {
				t.Errorf("the .env file holds %q (%v), want %q (%v)", got, err, want, wantErr)
			}
			line := "scribble-gui: the renewed login was not saved: " + path + " now holds another login, or none\n"
			if got := stderr(); got != line {
				t.Errorf("stderr = %q, want %q", got, line)
			}
			if c.Tokens().Access == first.Access {
				t.Error("the client does not use the renewed login")
			}
			if _, err := c.List(t.Context(), ""); err != nil {
				t.Errorf("list with the renewed login: %v", err)
			}
		})
	}
}

// When saving a renewed login fails, the next renewal is saved (#298).
func TestFailedSaveIsMadeUpForByTheNext(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a folder that cannot be written to")
	}
	c, path := loggedIn(t)
	dir := filepath.Dir(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o700) })
	stderr := captureStderr(t)
	if err := c.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := stderr(); !strings.Contains(got, "was not saved") {
		t.Fatalf("stderr = %q, want a failed save", got)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := c.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	wantSaved(t, c, path)
}

// After a login through Settings to the same server, renewals of that login
// are saved (#298).
func TestRenewedLoginIsSavedAfterLoggingInThroughSettings(t *testing.T) {
	c, path := loggedIn(t)
	c, saveSettings := newClient(c.BaseURL, "dev", c.Tokens(), func() (string, error) { return path, nil })
	if err := saveSettings(gui.Settings{URL: c.BaseURL, Code: nextCode()}); err != nil {
		t.Fatal(err)
	}
	wantSaved(t, c, path)
	if err := c.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	wantSaved(t, c, path)
}

// renewElsewhere renews c's login as another program would, which ends the
// tokens c holds, and returns the new ones.
func renewElsewhere(t *testing.T, c *client.Client) client.Tokens {
	t.Helper()
	other := client.New(c.BaseURL, "")
	other.ClientID = client.ClientCLI
	other.SetTokens(c.Tokens())
	if err := other.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	return other.Tokens()
}

// A login that another program sharing the .env file renewed while the app is
// open is used (#273).
func TestLoginRenewedByAnotherProgram(t *testing.T) {
	c, path := loggedIn(t)
	renewed := renewElsewhere(t, c)
	if err := envfile.Write(path, tokenVars(renewed)); err != nil {
		t.Fatal(err)
	}
	// The address in the environment doesn't matter, only the file's.
	t.Setenv(envURL, "https://elsewhere.example")
	if _, err := c.List(context.Background(), ""); err != nil {
		t.Fatalf("list after another program renewed the login: %v", err)
	}
	if got := c.Tokens(); got.Access != renewed.Access || got.Refresh != renewed.Refresh {
		t.Errorf("the client holds %+v, want %+v", got, renewed)
	}
	// The app renews that login in turn, and saves it (#298).
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.Tokens().Refresh == renewed.Refresh {
		t.Fatal("the login was not renewed again")
	}
	wantSaved(t, c, path)
}

func TestSavedTokensOnlyForTheSameServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	t.Setenv(envURL, "https://a.example")
	for _, tc := range []struct {
		name, server, file string
		want               string
	}{
		{"same server", "https://a.example", "SCRIBBLE_URL=https://a.example/\n", "a"},
		{"another server", "https://a.example", "SCRIBBLE_URL=https://b.example\n", ""},
		{"no address, on the default server", client.DefaultURL, "", "a"},
		{"no address, on another server", "https://a.example", "", ""},
		{"unreadable", "https://a.example", "SCRIBBLE_URL=https://a.example\n!\n", ""},
	} {
		if err := os.WriteFile(path, []byte(tc.file+"SCRIBBLE_TOKEN=a\nSCRIBBLE_REFRESH_TOKEN=r\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		c, _ := newClient(tc.server, "dev", client.Tokens{}, func() (string, error) { return path, nil })
		if got := c.SavedTokens(); got.Access != tc.want {
			t.Errorf("%s: SavedTokens = %+v, want access token %q", tc.name, got, tc.want)
		}
	}
	c, _ := newClient("https://a.example", "dev", client.Tokens{}, func() (string, error) { return path + ".missing", nil })
	if got := c.SavedTokens(); got != (client.Tokens{}) {
		t.Errorf("missing file: SavedTokens = %+v", got)
	}
}

// Renewed tokens are not saved over the login to another server, made in
// Settings while the app still runs on this one, but the app uses them (#273).
func TestRenewedLoginIsNotSavedForAnotherServer(t *testing.T) {
	for name, file := range map[string]string{
		"another server": "SCRIBBLE_URL=https://b.example\nSCRIBBLE_TOKEN=b\nSCRIBBLE_REFRESH_TOKEN=rb\n",
		"unreadable":     "SCRIBBLE_TOKEN=b\n!\n",
		"missing":        "",
	} {
		t.Run(name, func(t *testing.T) {
			c, path := loggedIn(t)
			first := c.Tokens()
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if file != "" {
				if err := os.WriteFile(path, []byte(file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(envToken, "b")
			if err := c.Refresh(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got, _ := os.ReadFile(path); string(got) != file {
				t.Errorf("the .env file holds %q, want %q", got, file)
			}
			if got := os.Getenv(envToken); got != "b" {
				t.Errorf("%s in the environment is now %q", envToken, got)
			}
			if c.Tokens().Access == first.Access {
				t.Error("the client does not use the renewed login")
			}
			if _, err := c.List(context.Background(), ""); err != nil {
				t.Errorf("list with the renewed login: %v", err)
			}
		})
	}
}

// An app started with a token from the environment has no refresh token until
// it logs in through Settings. That login's renewals are saved too (#273).
func TestRenewedLoginIsSavedAfterStartingWithAStaticToken(t *testing.T) {
	c, path := loggedIn(t)
	c, saveSettings := newClient(c.BaseURL, "dev", client.Tokens{Access: "static"}, func() (string, error) { return path, nil })
	if err := saveSettings(gui.Settings{URL: c.BaseURL, Code: nextCode()}); err != nil {
		t.Fatal(err)
	}
	if err := c.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	wantSaved(t, c, path)
}

func TestSetupScreenOffersSettings(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewTempWindow(t, nil)
	var saved gui.Settings
	started := false
	w.SetContent(setupScreen(w, "Not logged in.", gui.Settings{URL: "https://notes.sudde.net"}, gui.Overridden{},
		func(s gui.Settings) error { saved = s; return nil },
		func() { started = true }))
	w.Resize(fyne.NewSize(600, 400))

	var button *widget.Button
	for _, o := range test.LaidOutObjects(w.Content()) {
		if b, ok := o.(*widget.Button); ok && b.Text == "Settings…" {
			button = b
		}
	}
	if button == nil {
		t.Fatal("the setup screen has no Settings… button")
	}
	test.Tap(button)

	var entries []*widget.Entry
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if e, ok := o.(*widget.Entry); ok {
			entries = append(entries, e)
		}
	}
	if len(entries) != 2 || entries[0].Text != "https://notes.sudde.net" {
		t.Fatalf("the Settings dialog is not filled in with the default URL")
	}
	entries[1].SetText("123456")
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if b, ok := o.(*widget.Button); ok && b.Text == "Save" {
			test.Tap(b)
		}
	}

	if saved != (gui.Settings{URL: "https://notes.sudde.net", Code: "123456"}) || !started {
		t.Errorf("saved %v, started %v; want the settings saved and the app started", saved, started)
	}
}

func TestTakeAppearance(t *testing.T) {
	for _, tc := range []struct {
		theme, style string
		want         gui.Appearance
	}{
		{"", "", gui.Appearance{Style: "scribble"}},
		{"light", "nordic", gui.Appearance{Theme: gui.ThemeLight, Style: "nordic"}},
		{"purple", "nosuchstyle", gui.Appearance{Style: "scribble"}},
	} {
		t.Setenv(envTheme, tc.theme)
		t.Setenv(envStyle, tc.style)
		if got := takeAppearance(); got != tc.want {
			t.Errorf("theme %q and style %q: %+v, want %+v", tc.theme, tc.style, got, tc.want)
		}
	}
}

// A saved look comes back on the next start, and the rest of the file stays.
func TestSaveAppearance(t *testing.T) {
	for _, k := range []string{envURL, envToken, envTheme, envStyle} {
		t.Setenv(k, "")
	}
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# mine\nSCRIBBLE_TOKEN=a\nFYNE_THEME=dark\nSCRIBBLE_REFRESH_TOKEN=r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := saveAppearance(path, gui.Appearance{Theme: gui.ThemeLight, Style: "rose"}, gui.Overridden{}); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{envToken: "a", envRefresh: "r", envTheme: "light", envStyle: "rose"}
	if env := readEnvFile(t, path); !maps.Equal(env, want) {
		t.Errorf(".env holds %v, want %v", env, want)
	}

	if err := saveAppearance(path, gui.Appearance{Style: "mint"}, gui.Overridden{}); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{envTheme, envStyle, envToken, envRefresh} {
		os.Unsetenv(k)
	}
	if err := loadEnv(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	if got := takeAppearance(); got != (gui.Appearance{Style: "mint"}) {
		t.Errorf("the next start has %+v, want the system's theme and mint", got)
	}

	// What the environment sets was not picked, so it is not saved.
	if err := saveAppearance(path, gui.Appearance{Theme: gui.ThemeDark, Style: "ocean"}, gui.Overridden{Theme: true}); err != nil {
		t.Fatal(err)
	}
	if env := readEnvFile(t, path); env[envTheme] != "" || env[envStyle] != "ocean" {
		t.Errorf("with the theme overridden, .env holds %v", env)
	}
}

func TestEnvOverridesSeesTheLook(t *testing.T) {
	for _, k := range []string{envURL, envToken, envTheme, envStyle} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	if got := envOverrides(); got != (gui.Overridden{}) {
		t.Errorf("with nothing set: %+v", got)
	}
	t.Setenv(envTheme, "dark")
	if got := envOverrides(); got != (gui.Overridden{Theme: true}) {
		t.Errorf("with FYNE_THEME set: %+v", got)
	}
	t.Setenv(envStyle, "rose")
	if got := envOverrides(); got != (gui.Overridden{Theme: true, Style: true}) {
		t.Errorf("with both set: %+v", got)
	}
}

func TestEnvOverridesSeesVariablesSetInTheEnvironment(t *testing.T) {
	t.Setenv("SCRIBBLE_URL", "https://notes.example")
	t.Setenv("SCRIBBLE_TOKEN", "")
	os.Unsetenv("SCRIBBLE_TOKEN")

	if got := envOverrides(); got != (gui.Overridden{URL: true}) {
		t.Errorf("envOverrides() = %+v, want only the URL", got)
	}

	t.Setenv("SCRIBBLE_TOKEN", "") // set, even if empty: .env cannot change it
	if got := envOverrides(); got != (gui.Overridden{URL: true, Token: true}) {
		t.Errorf("envOverrides() = %+v, want both", got)
	}
}
