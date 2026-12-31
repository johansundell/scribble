package gui_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
)

func TestDeleteSaysWhetherItCanBeUndone(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")

	ui.List.Select(0)
	test.Tap(ui.Delete)
	if got := dialogText(w); !strings.Contains(got, `Delete "Ideas"? You can bring it back from File → Deleted notes.`) {
		t.Errorf("a note on the server asks %q", got)
	}
	tapDialogButton(t, w, "Cancel")

	cb.unplugged.Store(true)
	test.Tap(ui.NewNote)
	ui.Editor.SetText("# Draft\nunsent")
	test.Tap(ui.Save)
	test.Tap(ui.Delete)
	if got := dialogText(w); !strings.Contains(got, `Delete "Draft"? This cannot be undone.`) {
		t.Errorf("a note never sent asks %q", got)
	}
	tapDialogButton(t, w, "Cancel")

	// Once sent it can be, though it was created offline.
	cb.unplugged.Store(false)
	ui.Sync()
	test.Tap(ui.Delete)
	if got := dialogText(w); !strings.Contains(got, `Delete "Draft"? You can bring it back`) {
		t.Errorf("a note sent since asks %q", got)
	}
}

const (
	deletedMenu  = "Deleted notes…"
	noDeleted    = "No deleted notes."
	noLongerGone = "That note is no longer deleted."
)

// deleteNote makes a note with this text on the server, deletes it and
// returns its ID.
func deleteNote(t *testing.T, c *client.Client, body string) int64 {
	t.Helper()
	n, err := c.Create(t.Context(), body)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(t.Context(), n.ID); err != nil {
		t.Fatal(err)
	}
	return n.ID
}

// openDeleted opens File > Deleted notes….
func openDeleted(t *testing.T, w fyne.Window) {
	t.Helper()
	item := menuItem(t, w, "File", deletedMenu)
	if item.Disabled {
		t.Fatal("File > Deleted notes… is greyed out")
	}
	item.Action()
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("no dialog opened")
	}
}

// deletedRows is the text of the rows of the Deleted notes dialog, top to
// bottom: a title above the time. It uses objectsIn, as after shownObjects
// the list no longer drops rows when it gets shorter.
func deletedRows(w fyne.Window) []string {
	var out []string
	for _, o := range objectsIn(w.Canvas().Overlays().Top()) {
		if l, ok := o.(*widget.Label); ok && strings.Contains(l.Text, "\n") {
			out = append(out, l.Text)
		}
	}
	return out
}

// deletedTitles is the titles in deletedRows.
func deletedTitles(w fyne.Window) []string {
	var out []string
	for _, row := range deletedRows(w) {
		title, _, _ := strings.Cut(row, "\n")
		out = append(out, title)
	}
	return out
}

// tapUndelete taps Undelete in row i of the Deleted notes dialog.
func tapUndelete(t *testing.T, w fyne.Window, i int) {
	t.Helper()
	var buttons []*widget.Button
	for _, o := range objectsIn(w.Canvas().Overlays().Top()) {
		if b, ok := o.(*widget.Button); ok && b.Text == "Undelete" {
			buttons = append(buttons, b)
		}
	}
	if i >= len(buttons) {
		t.Fatalf("%d Undelete buttons, want one in row %d", len(buttons), i)
	}
	test.Tap(buttons[i])
}

func TestDeletedNotesAreListedNewestFirst(t *testing.T) {
	c := newServer(t)
	for _, title := range []string{"One", "Two", "Three"} {
		deleteNote(t, c, "# "+title+"\ntext")
	}
	_, w := openCached(t, c, "")
	openDeleted(t, w)

	deleted, err := c.Deleted(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for i, title := range []string{"Three", "Two", "One"} {
		want = append(want, title+"\n"+gui.HistoryTimeForTest(time.Now(), deleted[i].DeletedAt))
	}
	if got := deletedRows(w); !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
	if strings.Contains(shownText(w), noDeleted) {
		t.Errorf("dialog says %q", shownText(w))
	}
	tapDialogButton(t, w, "Close")
	assertNoDialog(t, w)
}

func TestDeletedNotesWithNone(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Alive\ntext")
	_, w := openCached(t, c, "")
	openDeleted(t, w)
	if !strings.Contains(shownText(w), noDeleted) || hasDialogButton(w, "Undelete") {
		t.Errorf("dialog says %q", shownText(w))
	}
}

func TestUndeleteOpensTheNote(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Other\ntext")
	deleteNote(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	openDeleted(t, w)

	tapUndelete(t, w, 0)

	assertNoDialog(t, w)
	assertShows(t, ui, "# Ideas\nfly")
	assertStatus(t, ui, `Undeleted "Ideas".`)
	assertTitles(t, ui, "Ideas", "Other")
	byTitle(t, c, "Ideas") // on the server
}

func TestUndeleteWithTheTitleTaken(t *testing.T) {
	c := newServer(t)
	deleteNote(t, c, "# Ideas\nold")
	create(t, c, "# Ideas\nnew")
	ui, w := openCached(t, c, "")
	openDeleted(t, w)

	tapUndelete(t, w, 0)

	assertNoDialog(t, w)
	assertShows(t, ui, "# Ideas (revived)\nold")
	assertStatus(t, ui, `Undeleted "Ideas" (now titled "Ideas (revived)").`)
	if got := byTitle(t, c, "Ideas").Body; got != "# Ideas\nnew" {
		t.Errorf("the live note holds %q", got)
	}
}

func TestUndeleteTheOlderOfTwoWithTheSameTitle(t *testing.T) {
	c := newServer(t)
	deleteNote(t, c, "# Ideas\nolder")
	deleteNote(t, c, "# Ideas\nnewer")
	ui, w := openCached(t, c, "")
	openDeleted(t, w)

	tapUndelete(t, w, 1)

	assertNoDialog(t, w)
	assertShows(t, ui, "# Ideas\nolder")
}

func TestUndeleteOfANoteNoLongerDeleted(t *testing.T) {
	c := newServer(t)
	deleteNote(t, c, "# One\ntext")
	two := deleteNote(t, c, "# Two\ntext")
	ui, w := openCached(t, c, "")
	openDeleted(t, w)
	if _, err := c.Undelete(t.Context(), two); err != nil {
		t.Fatal(err)
	}

	tapUndelete(t, w, 0)

	if got := deletedTitles(w); !slices.Equal(got, []string{"One"}) {
		t.Errorf("rows %q, want the list loaded again", got)
	}
	if !strings.Contains(shownText(w), noLongerGone) {
		t.Errorf("dialog says %q", shownText(w))
	}

	tapUndelete(t, w, 0)
	assertNoDialog(t, w)
	assertShows(t, ui, "# One\ntext")
}

func TestUndeleteWhenTheServerIsUnreachable(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	deleteNote(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")

	// Not known to be offline yet, so the menu item still acts.
	cb.unplugged.Store(true)
	menuItem(t, w, "File", deletedMenu).Action()
	assertNoDialog(t, w)
	if !strings.Contains(ui.Status.Text, "unreachable") || !strings.Contains(ui.Status.Text, "undeleting") {
		t.Errorf("status says %q", ui.Status.Text)
	}

	cb.unplugged.Store(false)
	ui.Sync()
	openDeleted(t, w)
	cb.unplugged.Store(true)
	tapUndelete(t, w, 0)
	if !strings.Contains(shownText(w), "unreachable") {
		t.Errorf("dialog says %q", shownText(w))
	}
	if got := deletedTitles(w); !slices.Equal(got, []string{"Ideas"}) {
		t.Errorf("rows %q", got)
	}

	cb.unplugged.Store(false)
	tapUndelete(t, w, 0)
	assertNoDialog(t, w)
	assertShows(t, ui, "# Ideas\nfly")
	assertStatus(t, ui, `Undeleted "Ideas".`)
}

func TestUndeleteKeepsTheProblemOfTheSyncAfterIt(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	deleteNote(t, c, "# Ideas\nfly")
	ui, w := openCached(t, c, "")
	openDeleted(t, w)
	unplugAfter(cb, "POST", "/undelete")

	tapUndelete(t, w, 0)

	assertNoDialog(t, w)
	assertShows(t, ui, "# Ideas\nfly")
	if !strings.Contains(ui.Status.Text, "unreachable") {
		t.Errorf("status says %q, want the sync error", ui.Status.Text)
	}
}

// The server's database is replaced while the dialog is open: the ID now
// names another deleted note, or, not being one there, gets a 404.
func TestUndeleteRefusesAfterAReset(t *testing.T) {
	for _, when := range []string{"synced", "not synced"} {
		t.Run(when, func(t *testing.T) {
			c := newServer(t)
			deleteNote(t, c, "# Ideas\nfly")
			ui, w := openCached(t, c, "")
			openDeleted(t, w)
			fresh := replaceServer(t, c)
			if when == "synced" {
				deleteNote(t, fresh, "# Other\nstuff") // the same ID
				ui.Sync()
			} else {
				create(t, fresh, "# Other\nstuff")
			}

			tapUndelete(t, w, 0)

			assertNoDialog(t, w)
			if !strings.Contains(ui.Status.Text, "replaced") || !strings.Contains(ui.Status.Text, "Nothing was undeleted.") {
				t.Errorf("status says %q", ui.Status.Text)
			}
			deleted, err := fresh.Deleted(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if when == "synced" && len(deleted) != 1 {
				t.Error("the new database's note was undeleted")
			}
		})
	}
}

// While the dialog is open, a background sync finds that the server refuses
// the open note's queued edit and puts it back in the editor.
func TestUndeleteKeepsAnEditRefusedMeanwhile(t *testing.T) {
	for _, when := range []string{"before", "by the sync after it"} {
		t.Run(when, func(t *testing.T) {
			c := newServer(t)
			create(t, c, "# Beta\none")
			deleteNote(t, c, "# Ideas\nfly")
			ui, w := openCached(t, c, "")
			ui.List.Select(0)
			n := byTitle(t, c, "Beta")
			if err := gui.QueueForTest(ui, n.ID, "# Beta\nmine", n.Revision); err != nil {
				t.Fatal(err)
			}
			updateElsewhere(t, c, "Beta", "# Beta\ntheirs")
			openDeleted(t, w)
			if when == "before" {
				ui.Sync()
			}

			tapUndelete(t, w, 0)

			e, queued := gui.PendingForTest(ui, n.ID)
			if ui.Editor.Text != "# Beta\nmine" && (!queued || e.Body != "# Beta\nmine") {
				t.Errorf("the edit is lost; the editor holds %q", ui.Editor.Text)
			}
		})
	}
}

func TestDeletedNotesMenuItemGreysOut(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	create(t, c, "# Beta\none")
	ui, w := openCached(t, c, "")
	off := func() bool { return menuItem(t, w, "File", deletedMenu).Disabled }

	if off() {
		t.Error("greyed out with no note open")
	}
	ui.List.Select(0)
	if off() {
		t.Error("greyed out on a saved note")
	}
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Beta\ntwo")
	if !off() {
		t.Error("enabled with unsaved text")
	}
	menuItem(t, w, "File", deletedMenu).Action()
	assertNoDialog(t, w)
	test.Tap(ui.Save)
	if off() {
		t.Error("greyed out once the text is saved")
	}
	cb.unplugged.Store(true)
	ui.Sync()
	if !off() {
		t.Error("enabled while offline")
	}
	cb.unplugged.Store(false)
	ui.Sync()
	if off() {
		t.Error("greyed out once the server is back")
	}
}

func TestDeletedNotesMenuItemIsGreyedOutInAnOutdatedApp(t *testing.T) {
	c := newServerAt(t, "v0.1.0")
	ui, w := openCached(t, c, "")
	c.APILevel = 1
	ui.Sync()
	if !menuItem(t, w, "File", deletedMenu).Disabled {
		t.Error("enabled in a too-old app")
	}
}
