package gui_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
)

// assertRevisionLine checks the line above the open note: want, then the
// time at; "" for no line.
func assertRevisionLine(t *testing.T, ui *gui.UI, want string, at time.Time) {
	t.Helper()
	got := ""
	if ui.Viewer.Visible() && ui.Revision.Visible() {
		got = ui.Revision.Text
	}
	if want != "" {
		want += " · Updated " + gui.HistoryTimeForTest(time.Now(), at)
	}
	if got != want {
		t.Fatalf("the line says %q, want %q", got, want)
	}
}

// queuedAt is when the queued edit of note id was saved.
func queuedAt(t *testing.T, ui *gui.UI, id int64) time.Time {
	t.Helper()
	e, ok := gui.PendingForTest(ui, id)
	if !ok {
		t.Fatalf("note %d has no queued edit", id)
	}
	return e.Queued
}

// saveText saves text as the open note's, from view mode.
func saveText(ui *gui.UI, text string) {
	test.Tap(ui.EditToggle)
	ui.Editor.SetText(text)
	test.Tap(ui.Save)
}

func TestRevisionLineOfANoteOnTheServer(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, _ := open(t, c)
	assertRevisionLine(t, ui, "", time.Time{}) // no note open

	ui.List.Select(0)
	n := byTitle(t, c, "Ideas")
	assertRevisionLine(t, ui, "Revision 1", n.UpdatedAt)

	saveText(ui, "# Ideas\nswim")
	n = byTitle(t, c, "Ideas")
	assertRevisionLine(t, ui, "Revision 2", n.UpdatedAt)

	// Changed elsewhere: the next sync shows it.
	n, err := c.Update(t.Context(), n.ID, "# Ideas\nrun", n.Revision)
	if err != nil {
		t.Fatal(err)
	}
	ui.Sync()
	assertRevisionLine(t, ui, "Revision 3", n.UpdatedAt)

	if _, err := c.Pin(t.Context(), n.ID, true); err != nil {
		t.Fatal(err)
	}
	ui.Sync()
	assertRevisionLine(t, ui, "Revision 3", n.UpdatedAt)
}

func TestRevisionLineOfAQueuedEdit(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	path := filepath.Join(t.TempDir(), "cache.json")
	ui, _ := openCached(t, c, path)
	id := byTitle(t, c, "Ideas").ID

	cb.unplugged.Store(true)
	ui.List.Select(0)
	saveText(ui, "# Ideas\nswim")
	const queued = "Revision 1 + changes waiting to be sent"
	assertRevisionLine(t, ui, queued, queuedAt(t, ui, id))

	// The same after a start without the server.
	ui.CloseStore()
	ui, _ = openCached(t, c, path)
	ui.List.Select(0)
	assertRevisionLine(t, ui, queued, queuedAt(t, ui, id))

	cb.unplugged.Store(false)
	ui.Sync()
	assertRevisionLine(t, ui, "Revision 2", byTitle(t, c, "Ideas").UpdatedAt)
}

func TestRevisionLineOfANewNote(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	ui, _ := openCached(t, c, "")

	cb.unplugged.Store(true)
	test.Tap(ui.NewNote)
	ui.Editor.SetText("# Ideas\nfly")
	test.Tap(ui.EditToggle) // preview, never saved
	assertRevisionLine(t, ui, "", time.Time{})

	test.Tap(ui.Save)
	assertRevisionLine(t, ui, "Waiting to be sent", queuedAt(t, ui, -1))

	cb.unplugged.Store(false)
	ui.Sync()
	assertRevisionLine(t, ui, "Revision 1", byTitle(t, c, "Ideas").UpdatedAt)
}

func TestNoRevisionLineOverUnsavedText(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, _ := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.EditToggle)
	assertRevisionLine(t, ui, "", time.Time{})
	ui.Editor.SetText("# Ideas\nswim")
	test.Tap(ui.EditToggle) // preview
	assertRevisionLine(t, ui, "", time.Time{})
	ui.Sync()
	assertRevisionLine(t, ui, "", time.Time{})

	// Taken back: the text is the saved one again.
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nfly")
	test.Tap(ui.EditToggle)
	assertRevisionLine(t, ui, "Revision 1", byTitle(t, c, "Ideas").UpdatedAt)
}

func TestRevisionLineAfterSavingWhileEditing(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	id := byTitle(t, c, "Ideas").ID

	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nswim")
	menuItem(t, w, "File", "Save").Action()
	if !ui.Editor.Visible() {
		t.Fatal("saving from the menu left the editor")
	}
	test.Tap(ui.EditToggle)
	assertRevisionLine(t, ui, "Revision 2", byTitle(t, c, "Ideas").UpdatedAt)

	// Saved offline, and sent while the editor is still open.
	cb.unplugged.Store(true)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nrun")
	menuItem(t, w, "File", "Save").Action()
	test.Tap(ui.EditToggle)
	assertRevisionLine(t, ui, "Revision 2 + changes waiting to be sent", queuedAt(t, ui, id))
	test.Tap(ui.EditToggle)
	cb.unplugged.Store(false)
	ui.Sync()
	test.Tap(ui.EditToggle)
	assertRevisionLine(t, ui, "Revision 3", byTitle(t, c, "Ideas").UpdatedAt)
}

// A version that arrives while the editor is open is not what View then
// shows, so its revision must not stand above the older text.
func TestNoRevisionLineOverTextOlderThanTheLocalCopy(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, _ := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	n := byTitle(t, c, "Ideas")
	n, err := c.Update(t.Context(), n.ID, "# Ideas\ntheirs", n.Revision)
	if err != nil {
		t.Fatal(err)
	}
	ui.Sync()

	test.Tap(ui.EditToggle)
	assertRevisionLine(t, ui, "", time.Time{})
	ui.Sync()
	assertRevisionLine(t, ui, "Revision 2", n.UpdatedAt)
}

// The line is above the note, scrolls with it, and takes no room when there
// is none.
func TestRevisionLineIsAboveTheNote(t *testing.T) {
	ui, w := openNote(t, "# Plan\n\nuse it")
	shown := func() bool {
		// Not shownObjects, which would lay out what the app forgot to.
		return slices.Contains(objectsIn(w.Canvas().Content()), fyne.CanvasObject(ui.Revision))
	}
	if !shown() {
		t.Fatal("the line is not in the window")
	}
	if c := noteScroll(t, w, ui).Content.(*fyne.Container); !slices.Contains(c.Objects, fyne.CanvasObject(ui.Revision)) {
		t.Error("the line does not scroll with the note")
	}
	if top, end := ui.Viewer.Position().Y, ui.Revision.Position().Y+ui.Revision.Size().Height; end <= 0 || top < end {
		t.Errorf("the note starts at %v, over the line that ends at %v", top, end)
	}

	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Plan\n\nuse it now")
	test.Tap(ui.EditToggle)
	if shown() {
		t.Error("the line is shown over unsaved text")
	}
	if y := ui.Viewer.Position().Y; y != 0 {
		t.Errorf("the note starts at %v without a line, want 0", y)
	}
}

// Editing a long note and going back to view mode leaves it scrolled where
// it was.
func TestEditingKeepsTheNoteScrolled(t *testing.T) {
	ui, w := openNote(t, "# Plan\n"+strings.Repeat("\nfiller line\n", 60))
	page := noteScroll(t, w, ui)
	page.ScrollToBottom()
	at := page.Offset.Y
	if at == 0 {
		t.Fatal("the note is too short to scroll")
	}

	test.Tap(ui.EditToggle)
	page.Refresh() // as the real window does once its content changed size
	test.Tap(ui.EditToggle)
	if page.Offset.Y != at {
		t.Errorf("scrolled to %v after Edit and View, want %v", page.Offset.Y, at)
	}

	test.Tap(ui.EditToggle)
	page.Refresh()
	ui.Editor.SetText(ui.Editor.Text + "more\n")
	test.Tap(ui.Save)
	if page.Offset.Y != at {
		t.Errorf("scrolled to %v after Edit and Save, want %v", page.Offset.Y, at)
	}
}

func TestSelectAllAndCopyLeaveOutTheRevisionLine(t *testing.T) {
	ui, w := openNote(t, "# Plan\n\nuse it")
	w.Canvas().Focus(ui.Viewer)
	ui.Viewer.TypedShortcut(&fyne.ShortcutSelectAll{})
	clip := test.NewClipboard()
	ui.Viewer.TypedShortcut(&fyne.ShortcutCopy{Clipboard: clip})
	if got := clip.Content(); got != "Plan\nuse it" {
		t.Errorf("copied %q", got)
	}
}

// A sync that changes nothing leaves the selection alone.
func TestSyncWithTheRevisionLineKeepsTheSelection(t *testing.T) {
	ui, _ := openNote(t, "# Plan\n\nuse it")
	ui.Viewer.TypedShortcut(&fyne.ShortcutSelectAll{})
	ui.Sync()
	if got := ui.Viewer.SelectedText(); got != "Plan\nuse it" {
		t.Errorf("%q is selected after the sync", got)
	}
}

// The line comes from the local copy alone.
func TestRevisionLineNeedsNoServer(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, _ := openCached(t, c, "")
	n := byTitle(t, client.New(c.BaseURL, c.Token), "Ideas")
	cb.unplugged.Store(true)
	ui.List.Select(0)
	assertRevisionLine(t, ui, "Revision 1", n.UpdatedAt)
}
