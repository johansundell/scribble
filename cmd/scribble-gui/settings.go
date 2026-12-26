package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/envfile"
	"github.com/johansundell/scribble/gui"
	"github.com/joho/godotenv"
)

// The variables a login is saved in (#184, ADR 14). SCRIBBLE_TOKEN holds
// the access token, with the refresh token that renews it and when each
// expires beside it.
const (
	envURL           = "SCRIBBLE_URL"
	envToken         = "SCRIBBLE_TOKEN"
	envRefresh       = "SCRIBBLE_REFRESH_TOKEN"
	envExpiry        = "SCRIBBLE_TOKEN_EXPIRY"
	envRefreshExpiry = "SCRIBBLE_REFRESH_EXPIRY"
)

// The variables the look is saved in (#280). FYNE_THEME is Fyne's own.
const (
	envTheme = "FYNE_THEME"
	envStyle = "SCRIBBLE_STYLE"
)

// login logs in to s.URL with the authenticator code in s as
// scribble-gui version ver, and saves the login to the .env file at path.
func login(path, ver string, s gui.Settings) (client.Tokens, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	url := strings.TrimRight(s.URL, "/")
	c := client.New(url, "")
	c.Name, c.Version, c.ClientID = "gui", ver, client.ClientGUI
	tok, err := c.Login(ctx, s.Code)
	if client.IsWrongCode(err) {
		return tok, errors.New("that code is wrong or was already used; wait for the next one and try again")
	}
	if err != nil {
		return tok, err
	}
	return tok, saveLogin(path, url, tok)
}

// savingLogin keeps a login in Settings out of the time between saveTokens
// checking which login the .env file holds and writing it. It also guards the
// refresh token newClient remembers from that file.
var savingLogin sync.Mutex

// saveLogin writes url and tok to the .env file at path and sets them in
// this process's environment too.
func saveLogin(path, url string, tok client.Tokens) error {
	savingLogin.Lock()
	defer savingLogin.Unlock()
	vars := tokenVars(tok)
	vars[envURL] = url
	return saveVars(path, vars)
}

// saveTokens writes tokens renewed on server as saveLogin does, over the
// login with the refresh token oldRefresh. If the file is for another server
// (#273) or no longer holds that login, it was given another one, logged out
// or deleted since (#298): it is left as it is, as is one that cannot be
// read, and the result is an error. Call with savingLogin held.
func saveTokens(path, server, oldRefresh string, tok client.Tokens) error {
	saved, err := fileTokens(path, server)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && saved.Refresh != oldRefresh) {
		return fmt.Errorf("%s now holds another login, or none", path)
	}
	if err != nil {
		return err
	}
	return saveVars(path, tokenVars(tok))
}

// fileTokens reads the login in the .env file at path, whatever the
// environment holds. It is an error if the file is for another server than
// server; without an address it is for the default one.
func fileTokens(path, server string) (client.Tokens, error) {
	vars, err := godotenv.Read(path)
	if err != nil {
		return client.Tokens{}, fmt.Errorf("cannot read the .env file: %w", err)
	}
	url := serverIn(vars)
	if !client.SameServer(url, server) {
		return client.Tokens{}, fmt.Errorf("%s holds the login to %s, not %s", path, url, server)
	}
	return tokensFrom(func(name string) string { return vars[name] }), nil
}

// serverIn is the server a .env file holding vars is for.
func serverIn(vars map[string]string) string {
	if url := vars[envURL]; url != "" {
		return url
	}
	return client.DefaultURL
}

// otherLoginError is SCRIBBLE_URL in the environment naming another server
// than the one the login in the .env file is for, which is then not used
// (#299).
type otherLoginError struct {
	server, savedFor string
}

func (e *otherLoginError) Error() string {
	return fmt.Sprintf("the saved login is for %s, not %s", e.savedFor, e.server)
}

// setupMessage is what the setup screen says when scribble-gui cannot start
// with the login tok after loadEnv returned envErr, or "" when it can.
func setupMessage(envErr error, tok client.Tokens) string {
	var other *otherLoginError
	switch {
	case errors.As(envErr, &other):
		return fmt.Sprintf("Not logged in to %s, the address in SCRIBBLE_URL. The saved login is for %s. Choose Settings… to log in, which replaces it, or unset SCRIBBLE_URL and start again.", other.server, other.savedFor)
	case envErr != nil:
		return "Cannot read the .env file next to scribble-gui: " + envErr.Error()
	case tok.Access == "":
		return "Not logged in. Choose Settings… and enter the server's address and a code from the authenticator app you set up for the web app."
	}
	return ""
}

// tokensFrom is the login in the variables get returns, the reverse of
// tokenVars.
func tokensFrom(get func(string) string) client.Tokens {
	tok := client.Tokens{Access: get(envToken), Refresh: get(envRefresh)}
	// An unreadable expiry is zero: the token is used until refused.
	tok.Expiry, _ = time.Parse(time.RFC3339, get(envExpiry))
	tok.RefreshExpiry, _ = time.Parse(time.RFC3339, get(envRefreshExpiry))
	return tok
}

func tokenVars(tok client.Tokens) map[string]string {
	vars := map[string]string{envToken: tok.Access, envRefresh: tok.Refresh, envExpiry: "", envRefreshExpiry: ""}
	if !tok.Expiry.IsZero() {
		vars[envExpiry] = tok.Expiry.UTC().Format(time.RFC3339)
	}
	if !tok.RefreshExpiry.IsZero() {
		vars[envRefreshExpiry] = tok.RefreshExpiry.UTC().Format(time.RFC3339)
	}
	return vars
}

func saveVars(path string, vars map[string]string) error {
	if err := envfile.Write(path, vars); err != nil {
		return err
	}
	for k, v := range vars {
		os.Setenv(k, v)
	}
	return nil
}

// savedLogin is the login in the environment, which holds the .env file
// once it is loaded. A SCRIBBLE_TOKEN set in the environment from the start
// (overridden) is used as it is: the saved refresh token does not belong
// to it.
func savedLogin(overridden gui.Overridden) client.Tokens {
	if overridden.Token {
		return client.Tokens{Access: os.Getenv(envToken)}
	}
	return tokensFrom(os.Getenv)
}

// takeAppearance is the look saved in the environment, which holds the .env
// file once it is loaded. It takes FYNE_THEME out of the environment:
// otherwise Fyne would keep to it, and not know the system's theme once
// System is picked in the Appearance dialog.
func takeAppearance() gui.Appearance {
	ap := gui.NewAppearance(os.Getenv(envTheme), os.Getenv(envStyle))
	os.Unsetenv(envTheme)
	return ap
}

// saveAppearance writes ap to the .env file at path, apart from what the
// environment overrides: that choice was not made in the dialog.
func saveAppearance(path string, ap gui.Appearance, overridden gui.Overridden) error {
	vars := map[string]string{}
	if !overridden.Theme {
		vars[envTheme] = ap.Theme
	}
	if !overridden.Style {
		vars[envStyle] = ap.Style
	}
	return envfile.Write(path, vars)
}

// envOverrides marks the settings set in this process's environment. Call
// it before loading the .env file, which sets the rest.
func envOverrides() gui.Overridden {
	set := func(name string) bool { _, ok := os.LookupEnv(name); return ok }
	return gui.Overridden{URL: set(envURL), Token: set(envToken), Theme: set(envTheme), Style: set(envStyle)}
}

// setupScreen is the window's content while scribble-gui cannot reach a
// server yet: msg, and a Settings… button that opens the Settings dialog
// filled in with current and noting the fields overridden marks. Once save
// succeeds it calls saved.
func setupScreen(w fyne.Window, msg string, current gui.Settings, overridden gui.Overridden, save func(gui.Settings) error, saved func()) fyne.CanvasObject {
	label := widget.NewLabel(msg)
	label.Wrapping = fyne.TextWrapWord
	return container.NewVBox(label, container.NewHBox(
		widget.NewButton("Settings…", func() {
			gui.ShowSettings(w, current, overridden, func(s gui.Settings) error {
				if err := save(s); err != nil {
					return err
				}
				saved()
				return nil
			})
		}),
	))
}
