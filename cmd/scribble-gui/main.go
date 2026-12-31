// Command scribble-gui is the desktop client for a scribble server.
//
//	SCRIBBLE_URL          server address (default https://notes.sudde.net)
//	SCRIBBLE_TOKEN        the access token of the saved login; set in the
//	                      environment, it is used as it is and not renewed
//	SCRIBBLE_HOTKEY       global new-note shortcut (default Ctrl+Alt+N; "none" to disable)
//	SCRIBBLE_SHOW_HOTKEY  global shortcut that only shows the window (default Ctrl+Alt+S; "none" to disable)
//	SCRIBBLE_STYLE        the look's colours, font and corners, such as "rose" (default scribble)
//	FYNE_THEME            "light" or "dark"; empty follows the system
//
// They can also be set in a .env file next to the executable. File >
// Settings… logs in with a code from the authenticator app and saves
// SCRIBBLE_URL and the login (SCRIBBLE_TOKEN, SCRIBBLE_REFRESH_TOKEN,
// SCRIBBLE_TOKEN_EXPIRY and SCRIBBLE_REFRESH_EXPIRY) there, renewing the
// tokens as they expire (#184). View > Appearance… saves SCRIBBLE_STYLE and
// FYNE_THEME there (#280). Variables already in the environment win. The
// saved login is used only for the server it is for: with SCRIBBLE_URL set to
// another address in the environment, log in there or set SCRIBBLE_TOKEN too
// (#299). The file is read before Fyne starts, so Fyne's own variables (such as
// FYNE_SCALE=1.2) work there too.
//
// It keeps a copy of the notes on disk (see offline.DefaultPath), so it
// starts instantly and works while the server is unreachable.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/offline"
	"github.com/joho/godotenv"
)

// syncInterval is how often the GUI asks the server for changes.
const syncInterval = 30 * time.Second

var Version = "dev"

// iconPNG is the app icon, rendered from assets/img/icon.svg by make icons
// (#106). fyne package and fyne-cross also take it from here.
//
//go:embed Icon.png
var iconPNG []byte

// pngIcon is iconPNG as a resource.
func pngIcon() fyne.Resource {
	return fyne.NewStaticResource("Icon.png", iconPNG)
}

func main() {
	// Both before the .env file sets the rest.
	env, overridden := os.Environ(), envOverrides()
	a, appearance, envErr := newApp(loadEnvNextToExecutable, app.New)
	ver := Version
	if (ver == "" || ver == "dev") && a.Metadata().Version != "" {
		ver = "v" + a.Metadata().Version
	}
	gui.Version = ver
	var up *updater
	if exe, err := os.Executable(); err == nil {
		up = newUpdater(exe, runtime.GOOS, runtime.GOARCH, releaseVersion(Version, a.Metadata()), env)
	}
	if up != nil {
		// The next start tries again if it can't, or if this is too short.
		time.AfterFunc(removeOldAfter, func() { _ = up.app.RemoveOld() })
	}
	w := newWindow(a, "Scribble "+ver)
	w.Resize(fyne.NewSize(1000, 700))

	var cleanup []func()
	defer func() {
		for _, f := range slices.Backward(cleanup) {
			f()
		}
	}()
	save := func(s gui.Settings) error {
		path, err := envPathNextToExecutable()
		if err != nil {
			return err
		}
		_, err = login(path, ver, s)
		return err
	}
	// start shows the notes, or the setup screen if there is no way to
	// reach the server yet. Logging in there starts again.
	var start func(envErr error)
	start = func(envErr error) {
		current := gui.Settings{URL: client.ServerURL()}
		tok := savedLogin(overridden)
		if msg := setupMessage(envErr, tok); msg != "" {
			retry := func() { start(nil) }
			w.SetContent(setupScreen(w, msg, current, overridden, save, retry))
			return
		}
		cleanup = append(cleanup, startUI(a, w, ver, current.URL, tok, appearance, overridden, up)...)
	}
	start(envErr)
	// After start-up, so it overrides the title bar Fyne sets from the
	// Windows app mode when it creates the window. SetOnStarted keeps one
	// callback: add any other start-up work to this one.
	a.Lifecycle().SetOnStarted(func() { gui.MatchTitleBar(w, a.Settings()) })
	w.ShowAndRun()
}

// startUI opens the local copy of the notes on the server at url and shows
// them, syncing in the background with the login tok. appearance is the one the
// app has. File > Settings… and View > Appearance… note what the environment
// overrides. up, if not nil, is what Update and restart uses. It returns what
// to undo when the app quits.
func startUI(a fyne.App, w fyne.Window, ver, url string, tok client.Tokens, appearance gui.Appearance, overridden gui.Overridden, up *updater) []func() {
	cache, err := openCache(url)
	if err != nil {
		var locked *offline.LockedError
		if errors.As(err, &locked) {
			msg := "Another scribble-gui instance is already running for this server."
			if locked.PID > 0 {
				msg = fmt.Sprintf("Another scribble-gui instance (process %d) is already running for this server.", locked.PID)
			}
			w.SetContent(container.NewVBox(
				widget.NewLabel(msg),
				widget.NewButton("Quit", func() { a.Quit() }),
			))
		} else {
			w.SetContent(widget.NewLabel("Cannot open the notes saved on this computer: " + err.Error()))
		}
		return nil
	}
	c, saveSettings := newClient(url, ver, tok, envPathNextToExecutable)
	ui := gui.New(w, c, cache)
	ui.SaveSettings = saveSettings
	ui.Overridden = overridden
	ui.Appearance = appearance
	ui.SaveAppearance = func(ap gui.Appearance) error {
		path, err := envPathNextToExecutable()
		if err != nil {
			return err
		}
		return saveAppearance(path, ap, overridden)
	}
	ui.Media = gui.SystemClipboard()
	var hotkeys []func() error // unregister them
	register := func() {
		hotkeys = ui.RegisterHotkeys(os.Getenv("SCRIBBLE_HOTKEY"), os.Getenv("SCRIBBLE_SHOW_HOTKEY"))
	}
	unregister := func() {
		for _, f := range hotkeys {
			_ = f()
		}
		hotkeys = nil
	}
	if up != nil {
		// Only one process can have a hotkey.
		up.release, up.retake = unregister, register
		ui.Updater = up
	}
	ui.StartSync(syncInterval)
	if desk, ok := a.(desktop.App); ok {
		ui.SetupTray(desk, trayIcon())
	}
	register()
	return []func(){func() { cache.Close() }, unregister}
}

// newClient is the client for the server at url with the login tok. Tokens
// it renews are saved to the .env file envPath names, and ones another
// program renewed are read from it (#273), both only while that file is for
// the server at url. Renewed tokens are saved only over the login they renew
// (#298). saveSettings is File > Settings…: it logs in and saves that, and a
// login to the same server takes effect at once.
func newClient(url, ver string, tok client.Tokens, envPath func() (string, error)) (c *client.Client, saveSettings func(gui.Settings) error) {
	c = client.New(url, "")
	c.Name, c.Version, c.ClientID = "gui", ver, client.ClientGUI
	c.SetTokens(tok)
	// inFile is the refresh token the file holds as long as nothing but this
	// app changes it: the one the client uses, or an older one if saving
	// failed. It is "" with a token from the environment, until a login
	// through Settings. Guarded by savingLogin.
	inFile := tok.Refresh
	// Set without a refresh token too: logging in through Settings gives one.
	c.TokensChanged = func(tok client.Tokens) {
		savingLogin.Lock()
		defer savingLogin.Unlock()
		path, err := envPath()
		if err == nil {
			err = saveTokens(path, c.BaseURL, inFile, tok)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "scribble-gui: the renewed login was not saved: %v\n", err)
			return
		}
		inFile = tok.Refresh
	}
	c.SavedTokens = func() client.Tokens {
		savingLogin.Lock()
		defer savingLogin.Unlock()
		path, err := envPath()
		if err != nil {
			return client.Tokens{}
		}
		tok, err := fileTokens(path, c.BaseURL)
		if err != nil {
			return client.Tokens{}
		}
		// The client switches to this login if both tokens are there.
		if tok.Access != "" && tok.Refresh != "" {
			inFile = tok.Refresh
		}
		return tok
	}
	saveSettings = func(s gui.Settings) error {
		path, err := envPath()
		if err != nil {
			return err
		}
		tok, err := login(path, ver, s)
		if err == nil && client.SameServer(s.URL, c.BaseURL) {
			// In this order: a renewal of the old login that is under way
			// ends before SetTokens returns, and must not be saved over the
			// new one.
			c.SetTokens(tok)
			savingLogin.Lock()
			inFile = tok.Refresh
			savingLogin.Unlock()
		}
		return err
	}
	return c, saveSettings
}

// newApp loads the .env file, then creates the app, so variables Fyne reads
// while starting up (such as FYNE_SCALE) can be set there too. An error from
// readEnv is returned with the app, for the window to show. The app gets the
// saved look, which is returned too, and the Scribble icon, which its windows
// show in the title bar and taskbar.
func newApp(readEnv func() error, create func() fyne.App) (fyne.App, gui.Appearance, error) {
	err := readEnv()
	appearance := takeAppearance()
	a := create()
	a.SetIcon(pngIcon())
	appearance.Apply(a)
	return a, appearance, err
}

// newWindow creates the main window with the app icon set on it directly,
// so taskbars, docks and task switchers show it on every platform.
func newWindow(a fyne.App, title string) fyne.Window {
	w := a.NewWindow(title)
	w.SetIcon(a.Icon())
	return w
}

// loadEnvNextToExecutable is loadEnv for the directory scribble-gui runs
// from. A desktop launcher starts it with an unpredictable working
// directory, so the file is looked for there rather than in it.
func loadEnvNextToExecutable() error {
	path, err := envPathNextToExecutable()
	if err != nil {
		return nil // nowhere to look; the environment still applies
	}
	return loadEnv(filepath.Dir(path))
}

// envPathNextToExecutable is the .env file next to scribble-gui.
func envPathNextToExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("cannot find the folder scribble-gui runs from: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), ".env"), nil
}

// loadEnv sets the variables in dir/.env that are not set yet, but not the
// login if SCRIBBLE_URL is set to another server than the file is for (#299).
// The error is then an otherLoginError, unless SCRIBBLE_TOKEN is set and used
// instead. A missing file is not an error.
func loadEnv(dir string) error {
	vars, err := godotenv.Read(filepath.Join(dir, ".env"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, urlSet := os.LookupEnv(envURL)
	_, tokenSet := os.LookupEnv(envToken)
	if server, savedFor := client.ServerURL(), serverIn(vars); urlSet && !client.SameServer(server, savedFor) {
		if vars[envToken] != "" && !tokenSet {
			err = &otherLoginError{server: strings.TrimRight(server, "/"), savedFor: strings.TrimRight(savedFor, "/")}
		}
		for k := range tokenVars(client.Tokens{}) {
			delete(vars, k)
		}
	}
	for k, v := range vars {
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
	return err
}

func openCache(baseURL string) (*offline.Store, error) {
	path, err := offline.DefaultPath(baseURL)
	if err != nil {
		return nil, err
	}
	return offline.Open(path)
}
