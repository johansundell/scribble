package gui_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
)

// settingsFields is the Server URL and Authenticator code fields of the
// dialog on top of w.
func settingsFields(t *testing.T, w fyne.Window) (url, code *widget.Entry) {
	t.Helper()
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("no dialog is showing")
	}
	var entries []*widget.Entry
	for _, o := range test.LaidOutObjects(top) {
		if e, ok := o.(*widget.Entry); ok {
			entries = append(entries, e)
		}
	}
	if len(entries) != 2 {
		t.Fatalf("the dialog has %d text fields, want 2", len(entries))
	}
	return entries[0], entries[1]
}

// dialogButton is the button labelled text in the dialog on top of w.
func dialogButton(t *testing.T, w fyne.Window, text string) *widget.Button {
	t.Helper()
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("no dialog is showing")
	}
	for _, o := range shownObjects(top) {
		if b, ok := o.(*widget.Button); ok && b.Text == text {
			return b
		}
	}
	t.Fatalf("the dialog has no %q button", text)
	return nil
}

func TestSettingsMenuLogsInWithACode(t *testing.T) {
	c := newServer(t)
	ui, w := open(t, c)
	var saved []gui.Settings
	ui.SaveSettings = func(s gui.Settings) error { saved = append(saved, s); return nil }

	menuItem(t, w, "File", "Settings…").Action()
	url, code := settingsFields(t, w)
	if url.Text != c.BaseURL || code.Text != "" {
		t.Fatalf("the dialog shows URL %q and code %q, want the current %q and no code", url.Text, code.Text, c.BaseURL)
	}
	url.SetText("https://notes.example")
	code.SetText(" 123456 ")
	tapDialogButton(t, w, "Save")

	want := gui.Settings{URL: "https://notes.example", Code: "123456"}
	if !slices.Equal(saved, []gui.Settings{want}) {
		t.Fatalf("saved %v, want %v", saved, want)
	}
	if text := dialogText(w); !strings.Contains(text, "Restart Scribble") {
		t.Errorf("after logging in to another server, the dialog says %q; want it to ask for a restart", text)
	}
}

// Logging in again to the same server takes effect at once.
func TestSettingsLoginToTheSameServer(t *testing.T) {
	c := newServer(t)
	ui, w := open(t, c)
	ui.SaveSettings = func(gui.Settings) error { return nil }

	menuItem(t, w, "File", "Settings…").Action()
	_, code := settingsFields(t, w)
	code.SetText("123456")
	tapDialogButton(t, w, "Save")
	if text := dialogText(w); !strings.Contains(text, "Logged in") || strings.Contains(text, "Restart") {
		t.Errorf("after logging in again, the dialog says %q", text)
	}
}

// logInAgain logs in to the same server in File > Settings…, which gives c
// a login the server accepts, and closes the dialog that says so.
func logInAgain(t *testing.T, ui *gui.UI, w fyne.Window, c *client.Client) {
	t.Helper()
	ui.SaveSettings = func(gui.Settings) error {
		c.SetTokens(client.Tokens{Access: "tok"})
		return nil
	}
	menuItem(t, w, "File", "Settings…").Action()
	_, code := settingsFields(t, w)
	code.SetText("123456")
	tapDialogButton(t, w, "Save")
	if text := dialogText(w); !strings.Contains(text, "Logged in") {
		t.Errorf("after logging in again, the dialog says %q", text)
	}
	tapDialogButton(t, w, "OK")
}

// Replacing the server's database logs the app out too. The next login
// closes the open note at once: its ID now names another note (#287).
func TestSettingsLoginClosesTheNoteOfAReplacedDatabase(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")
	ui.List.Select(0)

	fresh := replaceServer(t, c, "# Other\nstuff")
	c.SetTokens(client.Tokens{Access: "refused"})
	ui.Sync()
	if segment(ui, "fly") == nil {
		t.Fatal("the note was closed before the login")
	}
	before := byTitle(t, fresh, "Other")
	logInAgain(t, ui, w, c)

	assertTitles(t, ui, "Other")
	if segment(ui, "stuff") != nil || segment(ui, "fly") != nil {
		t.Errorf("a note is still open: %#v", ui.Viewer.Segments)
	}
	for _, b := range []*widget.Button{ui.AutoLink, ui.Rename, ui.Delete, ui.Share} {
		if !b.Disabled() {
			t.Errorf("%s is enabled with no note open", b.Text)
		}
	}
	if !strings.Contains(ui.Status.Text, "replaced") {
		t.Errorf("status says %q, want that the notes were replaced", ui.Status.Text)
	}
	if got := byTitle(t, fresh, "Other"); got.Body != before.Body || got.Revision != before.Revision {
		t.Errorf("the new database's note was changed: %+v, was %+v", got, before)
	}
}

func TestSettingsLoginKeepsUnsavedTextAfterTheDatabaseIsReplaced(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nfly to the moon")

	fresh := replaceServer(t, c, "# Other\nstuff")
	c.SetTokens(client.Tokens{Access: "refused"})
	logInAgain(t, ui, w, c)

	if ui.Editor.Text != "# Ideas\nfly to the moon" {
		t.Fatalf("editor holds %q", ui.Editor.Text)
	}
	if !strings.Contains(ui.Status.Text, "replaced") {
		t.Errorf("status says %q, want that the notes were replaced", ui.Status.Text)
	}
	test.Tap(ui.Save)
	if got := byTitle(t, fresh, "Other").Body; got != "# Other\nstuff" {
		t.Errorf("the new database's note was overwritten: %q", got)
	}
	if got := byTitle(t, fresh, "Ideas").Body; got != "# Ideas\nfly to the moon" {
		t.Errorf("server holds %q", got)
	}
}

// The login counts even if the sync after it fails, and the status line says
// what is wrong now, not that the user should log in again.
func TestSettingsLoginCountsWhenTheSyncAfterItFails(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")
	c.SetTokens(client.Tokens{Access: "refused"})
	ui.Sync()

	cb.unplugged.Store(true)
	logInAgain(t, ui, w, c)
	if !strings.Contains(ui.Status.Text, "unreachable") {
		t.Errorf("status says %q, want that the server is unreachable", ui.Status.Text)
	}

	cb.unplugged.Store(false)
	ui.Sync()
	if ui.Status.Text != "" {
		t.Errorf("after the next sync, status says %q", ui.Status.Text)
	}
}

// A login that works takes away the message that asked for it.
func TestSettingsLoginClearsTheRefusedLogin(t *testing.T) {
	c := newServer(t)
	ui, w := openCached(t, c, "")
	c.SetTokens(client.Tokens{Access: "refused"})
	ui.Sync()
	if !strings.Contains(ui.Status.Text, "Log in again") {
		t.Fatalf("status says %q, want it to ask for a login", ui.Status.Text)
	}

	logInAgain(t, ui, w, c)
	if ui.Status.Text != "" {
		t.Errorf("after logging in again, status says %q", ui.Status.Text)
	}
}

func TestSettingsCancelSavesNothing(t *testing.T) {
	ui, w := open(t, newServer(t))
	ui.SaveSettings = func(gui.Settings) error { t.Error("settings were saved"); return nil }

	menuItem(t, w, "File", "Settings…").Action()
	url, code := settingsFields(t, w)
	url.SetText("https://elsewhere.example")
	code.SetText("123456")
	tapDialogButton(t, w, "Cancel")
}

func TestSettingsShowsSaveError(t *testing.T) {
	ui, w := open(t, newServer(t))
	ui.SaveSettings = func(gui.Settings) error { return errors.New("that code is wrong") }

	menuItem(t, w, "File", "Settings…").Action()
	_, code := settingsFields(t, w)
	code.SetText("123456")
	tapDialogButton(t, w, "Save")

	if text := dialogText(w); !strings.Contains(strings.ToLower(text), "that code is wrong") {
		t.Errorf("after a failed login, the dialog says %q; want the error", text)
	}
}

func TestSettingsSaveNeedsAWebAddressAndACode(t *testing.T) {
	w := test.NewTempWindow(t, nil)
	w.Resize(fyne.NewSize(600, 400))
	gui.ShowSettings(w, gui.Settings{URL: "https://notes.example"}, gui.Overridden{}, func(gui.Settings) error {
		t.Error("invalid settings were saved")
		return nil
	})
	url, code := settingsFields(t, w)
	save := dialogButton(t, w, "Save")

	for _, c := range []struct{ url, code string }{
		{"notes.example", "123456"},
		{"ftp://notes.example", "123456"},
		{"https://", "123456"},
		{"https://notes.example", ""},
		{"https://notes.example", "12345"},
		{"https://notes.example", "12345a"},
		{"https://notes.example", "1234567"},
	} {
		// Fyne reports a field's error once the field loses focus.
		w.Canvas().Focus(url)
		url.SetText(c.url)
		w.Canvas().Focus(code)
		code.SetText(c.code)
		w.Canvas().Unfocus()
		if !save.Disabled() {
			t.Errorf("Save is enabled for URL %q and code %q", c.url, c.code)
		}
	}
	url.SetText("http://localhost:8080")
	code.SetText("123 456")
	if save.Disabled() {
		t.Error("Save is disabled for valid settings")
	}
}

// envHints is the hint text about the environment under the fields of the dialog on top of w.
func envHints(w fyne.Window) []string {
	var out []string
	if top := w.Canvas().Overlays().Top(); top != nil {
		for _, o := range test.LaidOutObjects(top) {
			if t, ok := o.(*canvas.Text); ok && t.Visible() && strings.Contains(t.Text, "environment") {
				out = append(out, t.Text)
			}
		}
	}
	return out
}

func TestSettingsSaysWhichFieldsTheEnvironmentOverrides(t *testing.T) {
	ui, w := open(t, newServer(t))
	var saved []gui.Settings
	ui.SaveSettings = func(s gui.Settings) error { saved = append(saved, s); return nil }

	menuItem(t, w, "File", "Settings…").Action()
	if h := envHints(w); len(h) != 0 {
		t.Errorf("with nothing set in the environment, the dialog says %q", h)
	}
	tapDialogButton(t, w, "Cancel")

	ui.Overridden = gui.Overridden{Token: true}
	menuItem(t, w, "File", "Settings…").Action()
	h := envHints(w)
	if len(h) != 1 || !strings.Contains(h[0], "SCRIBBLE_TOKEN") {
		t.Fatalf("with SCRIBBLE_TOKEN set in the environment, the dialog says %q", h)
	}
	_, code := settingsFields(t, w)
	if code.Disabled() {
		t.Fatal("the overridden field cannot be changed")
	}
	code.SetText("123456")
	tapDialogButton(t, w, "Save")
	if len(saved) != 1 || saved[0].Code != "123456" {
		t.Errorf("saved %v, want the login saved for the .env file", saved)
	}
}

// A refused login says what to do about it, which is not to log in again
// when the environment sets the token (#273).
func TestRefusedLoginSaysWhatToDo(t *testing.T) {
	c := newServer(t)
	ui, _ := open(t, c)
	c.SetTokens(client.Tokens{Access: "refused"})

	ui.Sync()
	if want := "The server no longer accepts this login. Log in again in File > Settings…"; ui.Status.Text != want {
		t.Errorf("status says %q, want %q", ui.Status.Text, want)
	}

	ui.Overridden = gui.Overridden{Token: true}
	ui.Sync()
	if want := "The server rejected SCRIBBLE_TOKEN."; ui.Status.Text != want {
		t.Errorf("with SCRIBBLE_TOKEN set in the environment, status says %q, want %q", ui.Status.Text, want)
	}
}
