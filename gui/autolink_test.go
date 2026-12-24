package gui_test

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
)

const autoLinkStale = "The note was changed elsewhere. Nothing was linked; try Auto-link again."

// autoLinkEnabled reports whether the Auto-link button and File > Auto-link
// are enabled, failing if they disagree.
func autoLinkEnabled(t *testing.T, ui *gui.UI, w fyne.Window) bool {
	t.Helper()
	item := menuItem(t, w, "File", "Auto-link")
	if item.Disabled != ui.AutoLink.Disabled() {
		t.Fatalf("menu item disabled=%v, button disabled=%v", item.Disabled, ui.AutoLink.Disabled())
	}
	return !ui.AutoLink.Disabled()
}

// openPlans shows the GUI with the note Plans open, which mentions the
// note Trip.
func openPlans(t *testing.T, c *client.Client) (*gui.UI, fyne.Window) {
	t.Helper()
	create(t, c, "# Trip\nParis")
	create(t, c, "# Plans\nthe Trip")
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	assertShows(t, ui, "# Plans\nthe Trip")
	return ui, w
}

// assertShows fails unless the open note is body, in view mode.
func assertShows(t *testing.T, ui *gui.UI, body string) {
	t.Helper()
	if ui.Editor.Visible() || !ui.Viewer.Visible() || ui.Editor.Text != body {
		t.Fatalf("editing %v with %q, want %q in view mode; status %q", ui.Editor.Visible(), ui.Editor.Text, body, ui.Status.Text)
	}
}

func assertStatus(t *testing.T, ui *gui.UI, want string) {
	t.Helper()
	if ui.Status.Text != want {
		t.Errorf("status says %q, want %q", ui.Status.Text, want)
	}
}

// updateElsewhere saves body as the note titled title, as another client.
func updateElsewhere(t *testing.T, c *client.Client, title, body string) {
	t.Helper()
	n := byTitle(t, c, title)
	if _, err := c.Update(t.Context(), n.ID, body, n.Revision); err != nil {
		t.Fatal(err)
	}
}

func TestAutoLinkLinksMentions(t *testing.T) {
	for _, mode := range []string{"view", "edit", "menu"} {
		t.Run(mode, func(t *testing.T) {
			c := newServer(t)
			ui, w := openPlans(t, c)
			if mode == "edit" {
				test.Tap(ui.EditToggle)
			}
			if mode == "menu" {
				menuItem(t, w, "File", "Auto-link").Action()
			} else {
				test.Tap(ui.AutoLink)
			}

			assertShows(t, ui, "# Plans\nthe [[Trip]]")
			assertStatus(t, ui, `Linked 1 mention(s) in "Plans".`)
			n := byTitle(t, c, "Plans")
			vs, err := c.Versions(t.Context(), n.ID)
			if err != nil || len(vs) != 2 || vs[0].Reason != "autolink" {
				t.Errorf("versions %+v, %v; want a second one with reason autolink", vs, err)
			}
		})
	}
}

func TestAutoLinkWithNothingToLink(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, _ := openCached(t, c, "")
	ui.List.Select(0)
	test.Tap(ui.EditToggle)

	test.Tap(ui.AutoLink)

	assertShows(t, ui, "# Ideas\nfly")
	assertStatus(t, ui, `No mentions to link in "Ideas".`)
	if got := byTitle(t, c, "Ideas").Revision; got != 1 {
		t.Errorf("revision %d, want no new version", got)
	}
}

func TestAutoLinkSitsBetweenShareAndHistory(t *testing.T) {
	c := newServer(t)
	_, w := openPlans(t, c)

	var buttons []string
	for _, o := range shownObjects(w.Content()) {
		if b, ok := o.(*widget.Button); ok {
			buttons = append(buttons, b.Text)
		}
	}
	if got := strings.Join(buttons, ","); !strings.Contains(got, "Share,Auto-link,History,Rename,Delete") {
		t.Errorf("buttons %s", got)
	}

	var items []string
	for _, item := range w.MainMenu().Items[0].Items {
		items = append(items, item.Label)
	}
	if got := strings.Join(items, ","); !strings.Contains(got, ",Auto-link,History…,Rename…,") {
		t.Errorf("File menu %s", got)
	}
	if s := menuItem(t, w, "File", "Auto-link").Shortcut; s != nil {
		t.Errorf("Auto-link has shortcut %v, want none", s)
	}
}

func TestAutoLinkNeedsASavedNoteAndTheServer(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")

	if autoLinkEnabled(t, ui, w) {
		t.Error("enabled with no note open")
	}
	ui.List.Select(0)
	if !autoLinkEnabled(t, ui, w) {
		t.Fatal("disabled on a saved note")
	}

	test.Tap(ui.EditToggle)
	if !autoLinkEnabled(t, ui, w) {
		t.Error("disabled in edit mode without changes")
	}
	ui.Editor.SetText("# Ideas\nfly high")
	if autoLinkEnabled(t, ui, w) {
		t.Error("enabled with unsaved text")
	}
	test.Tap(ui.Save)
	if !autoLinkEnabled(t, ui, w) {
		t.Fatal("disabled once the text is saved")
	}

	cb.unplugged.Store(true)
	ui.Sync()
	if autoLinkEnabled(t, ui, w) {
		t.Error("enabled while offline")
	}
	cb.unplugged.Store(false)
	ui.Sync()
	if !autoLinkEnabled(t, ui, w) {
		t.Error("still disabled once the server is back")
	}

	test.Tap(ui.NewNote)
	if autoLinkEnabled(t, ui, w) {
		t.Error("enabled on a new note")
	}
}

// The app can be online with an edit still queued: one the server failed to
// take, which the next sync tries again.
func TestAutoLinkIsDisabledWithAQueuedEdit(t *testing.T) {
	c := newServer(t)
	ui, w := openPlans(t, c)
	if err := gui.QueueForTest(ui, byTitle(t, c, "Plans").ID, "# Plans\nmy Trip", 1); err != nil {
		t.Fatal(err)
	}
	ui.List.Select(1)
	ui.List.Select(0)

	if ui.ConnLabel.Text != "Connected" || autoLinkEnabled(t, ui, w) {
		t.Errorf("connection %q, Auto-link enabled %v with a queued edit", ui.ConnLabel.Text, !ui.AutoLink.Disabled())
	}
}

func TestAutoLinkIsDisabledInAnOutdatedApp(t *testing.T) {
	c := newServerAt(t, "v0.1.0")
	ui, w := openPlans(t, c)
	c.APILevel = 1
	ui.Sync()

	if autoLinkEnabled(t, ui, w) {
		t.Error("enabled in a too-old app")
	}
}

func TestAutoLinkOnAStaleNoteOpensTheLatestVersion(t *testing.T) {
	for _, mode := range []string{"view", "edit", "edit after a sync"} {
		t.Run(mode, func(t *testing.T) {
			c := newServer(t)
			ui, _ := openPlans(t, c)
			if mode != "view" {
				test.Tap(ui.EditToggle)
			}
			updateElsewhere(t, c, "Plans", "# Plans\ntheir Trip")
			if mode == "edit after a sync" {
				ui.Sync() // leaves the editor on the old revision
			}

			test.Tap(ui.AutoLink)

			assertShows(t, ui, "# Plans\ntheir Trip")
			assertStatus(t, ui, autoLinkStale)
			if got := byTitle(t, c, "Plans"); got.Body != "# Plans\ntheir Trip" || got.Revision != 2 {
				t.Fatalf("server holds %+v, want their version", got)
			}

			test.Tap(ui.AutoLink)
			assertShows(t, ui, "# Plans\ntheir [[Trip]]")
			assertStatus(t, ui, `Linked 1 mention(s) in "Plans".`)
		})
	}
}

func TestAutoLinkOnAStaleNoteWhenTheSyncFails(t *testing.T) {
	c := newServer(t)
	other := client.New(c.BaseURL, c.Token)
	cb := plug(c)
	ui, _ := openPlans(t, c)
	test.Tap(ui.EditToggle)
	updateElsewhere(t, other, "Plans", "# Plans\ntheir Trip")
	unplugAfter(cb, "POST", "/autolink")

	test.Tap(ui.AutoLink)

	if !ui.Editor.Visible() || ui.Editor.Text != "# Plans\nthe Trip" {
		t.Errorf("editor visible %v with %q, want the note left as it was", ui.Editor.Visible(), ui.Editor.Text)
	}
	if !strings.Contains(ui.Status.Text, "unreachable") {
		t.Errorf("status says %q, want the sync error", ui.Status.Text)
	}
	if got := byTitle(t, other, "Plans").Body; got != "# Plans\ntheir Trip" {
		t.Errorf("server holds %q", got)
	}
}

func TestAutoLinkKeepsTheProblemOfTheSyncAfterIt(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	ui, _ := openPlans(t, c)
	unplugAfter(cb, "POST", "/autolink")

	test.Tap(ui.AutoLink)

	assertShows(t, ui, "# Plans\nthe [[Trip]]")
	if !strings.Contains(ui.Status.Text, "unreachable") {
		t.Errorf("status says %q, want the sync error", ui.Status.Text)
	}
}

func TestAutoLinkOnANoteDeletedElsewhere(t *testing.T) {
	for _, mode := range []string{"view", "edit"} {
		t.Run(mode, func(t *testing.T) {
			c := newServer(t)
			ui, w := openPlans(t, c)
			if mode == "edit" {
				test.Tap(ui.EditToggle)
			}
			if err := c.Delete(t.Context(), byTitle(t, c, "Plans").ID); err != nil {
				t.Fatal(err)
			}

			test.Tap(ui.AutoLink)

			assertTitles(t, ui, "Trip")
			assertShows(t, ui, "")
			assertStatus(t, ui, "The note was deleted elsewhere. Nothing was linked.")
			if autoLinkEnabled(t, ui, w) {
				t.Error("enabled with no note open")
			}
		})
	}
}

func TestAutoLinkWhenTheServerIsUnreachable(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	ui, w := openPlans(t, c)
	cb.unplugged.Store(true)

	test.Tap(ui.AutoLink)

	assertShows(t, ui, "# Plans\nthe Trip")
	if !strings.Contains(ui.Status.Text, "unreachable") || !strings.Contains(ui.Status.Text, "auto-linking") {
		t.Errorf("status says %q", ui.Status.Text)
	}
	if ui.ConnLabel.Text != "Offline" || autoLinkEnabled(t, ui, w) {
		t.Errorf("connection %q, Auto-link enabled %v", ui.ConnLabel.Text, !ui.AutoLink.Disabled())
	}
}

// Our own edit, saved offline and sent by a sync while the editor stayed
// open, is not a change made elsewhere.
func TestAutoLinkAfterAnOfflineSaveWasSent(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Trip\nParis")
	create(t, c, "# Plans\nthe")
	ui, w := openCached(t, c, filepath.Join(t.TempDir(), "cache.json"))
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Plans\nthe Trip")
	cb.unplugged.Store(true)
	menuItem(t, w, "File", "Save").Action() // stays in the editor
	cb.unplugged.Store(false)
	ui.Sync()

	test.Tap(ui.AutoLink)

	assertShows(t, ui, "# Plans\nthe [[Trip]]")
	assertStatus(t, ui, `Linked 1 mention(s) in "Plans".`)
}

// A server database replaced since the last sync: the note is closed and
// the reset notice stays.
func TestAutoLinkThatMeetsAReset(t *testing.T) {
	c := newServer(t)
	ui, _ := openPlans(t, c)
	replaceServer(t, c, "# Other\nstuff")

	test.Tap(ui.AutoLink) // Plans' ID is unknown to the new database

	assertTitles(t, ui, "Other")
	assertShows(t, ui, "")
	if !strings.Contains(ui.Status.Text, "replaced") {
		t.Errorf("status says %q, want the reset notice", ui.Status.Text)
	}
}
