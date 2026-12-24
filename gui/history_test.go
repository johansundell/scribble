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
	"github.com/johansundell/scribble/notes"
)

const (
	restoreButton  = "Restore this version"
	historyStale   = "The note was changed elsewhere. Nothing was restored; look at its history again."
	historyDeleted = "The note was deleted elsewhere. Nothing was restored."
)

// historyEnabled reports whether the History button and File > History… are
// enabled, failing if they disagree.
func historyEnabled(t *testing.T, ui *gui.UI, w fyne.Window) bool {
	t.Helper()
	item := menuItem(t, w, "File", "History…")
	if item.Disabled != ui.History.Disabled() {
		t.Fatalf("menu item disabled=%v, button disabled=%v", item.Disabled, ui.History.Disabled())
	}
	return !ui.History.Disabled()
}

// createBeta makes the note Beta with four versions: r1 "one", r2 "two",
// r3 "one" again (a restore, so the edits around it do not merge) and r4
// "four".
func createBeta(t *testing.T, c *client.Client) *notes.Note {
	t.Helper()
	create(t, c, "# Beta\none")
	updateElsewhere(t, c, "Beta", "# Beta\ntwo")
	n := byTitle(t, c, "Beta")
	if _, err := c.Restore(t.Context(), n.ID, 1, 2); err != nil {
		t.Fatal(err)
	}
	updateElsewhere(t, c, "Beta", "# Beta\nfour")
	return byTitle(t, c, "Beta")
}

// openBeta shows the GUI with the note of createBeta open.
func openBeta(t *testing.T, c *client.Client) (*gui.UI, fyne.Window) {
	t.Helper()
	createBeta(t, c)
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	assertShows(t, ui, "# Beta\nfour")
	return ui, w
}

// historyList is the version list of the history dialog on top of w, nil
// when another dialog or none is.
func historyList(w fyne.Window) *widget.List {
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if l, ok := o.(*widget.List); ok {
			return l
		}
	}
	return nil
}

// historyRows is the text of the version list's rows, top to bottom,
// without the times.
func historyRows(t *testing.T, w fyne.Window) []string {
	t.Helper()
	l := historyList(w)
	if l == nil {
		t.Fatal("no history dialog is on top")
	}
	var out []string
	for i := range l.Length() {
		row := l.CreateItem()
		l.UpdateItem(i, row)
		first, _, _ := strings.Cut(row.(*widget.Label).Text, "\n")
		out = append(out, first)
	}
	return out
}

// historyViewer is what shows the selected version.
func historyViewer(t *testing.T, w fyne.Window) *gui.Viewer {
	t.Helper()
	for _, o := range shownObjects(w.Canvas().Overlays().Top()) {
		if v, ok := o.(*gui.Viewer); ok {
			return v
		}
	}
	t.Fatal("no history dialog is on top")
	return nil
}

// assertVersionShown fails unless the history dialog shows text.
func assertVersionShown(t *testing.T, w fyne.Window, text string) {
	t.Helper()
	if v := historyViewer(t, w); findSegment(v.Segments, text) == nil {
		t.Fatalf("the dialog does not show %q: %#v", text, v.Segments)
	}
}

func assertNoDialog(t *testing.T, w fyne.Window) {
	t.Helper()
	if w.Canvas().Overlays().Top() != nil {
		t.Fatalf("a dialog is open, saying %q", dialogText(w))
	}
}

// restoreShown restores the version the history dialog shows.
func restoreShown(t *testing.T, w fyne.Window) {
	t.Helper()
	tapDialogButton(t, w, restoreButton)
	tapDialogButton(t, w, "Restore")
}

func TestAutoLinkAndHistorySitBetweenShareAndRename(t *testing.T) {
	c := newServer(t)
	_, w := openBeta(t, c)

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
	for _, label := range []string{"Auto-link", "History…"} {
		if s := menuItem(t, w, "File", label).Shortcut; s != nil {
			t.Errorf("%s has shortcut %v, want none", label, s)
		}
	}
}

func TestHistoryNeedsASavedNoteAndTheServer(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	createBeta(t, c)
	ui, w := openCached(t, c, "")

	if historyEnabled(t, ui, w) {
		t.Error("enabled with no note open")
	}
	ui.List.Select(0)
	if !historyEnabled(t, ui, w) {
		t.Fatal("disabled on a saved note")
	}
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Beta\nfive")
	if historyEnabled(t, ui, w) {
		t.Error("enabled with unsaved text")
	}
	test.Tap(ui.Save)
	if !historyEnabled(t, ui, w) {
		t.Fatal("disabled once the text is saved")
	}
	cb.unplugged.Store(true)
	ui.Sync()
	if historyEnabled(t, ui, w) {
		t.Error("enabled while offline")
	}
	cb.unplugged.Store(false)
	ui.Sync()
	if !historyEnabled(t, ui, w) {
		t.Error("still disabled once the server is back")
	}
}

func TestHistoryIsDisabledInAnOutdatedApp(t *testing.T) {
	c := newServerAt(t, "v0.1.0")
	ui, w := openBeta(t, c)
	c.APILevel = 1
	ui.Sync()
	if historyEnabled(t, ui, w) {
		t.Error("enabled in a too-old app")
	}
}

func TestHistoryIsDisabledWithAQueuedEdit(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Alpha\nother")
	n := createBeta(t, c)
	ui, w := openCached(t, c, "")
	if err := gui.QueueForTest(ui, n.ID, "# Beta\nmine", n.Revision); err != nil {
		t.Fatal(err)
	}
	ui.List.Select(0)
	if historyEnabled(t, ui, w) {
		t.Error("enabled with a queued edit")
	}
}

func TestHistoryListsVersionsAndShowsThePreviousOne(t *testing.T) {
	for _, from := range []string{"button", "menu"} {
		t.Run(from, func(t *testing.T) {
			c := newServer(t)
			ui, w := openBeta(t, c)
			if from == "menu" {
				menuItem(t, w, "File", "History…").Action()
			} else {
				test.Tap(ui.History)
			}

			want := []string{"r4 · Edited · Current", "r3 · Restored", "r2 · Edited", "r1 · Created"}
			if got := historyRows(t, w); !slices.Equal(got, want) {
				t.Errorf("rows %q, want %q", got, want)
			}
			assertVersionShown(t, w, "one") // r3
			if !hasDialogButton(w, restoreButton) {
				t.Error("an old version has no Restore button")
			}

			historyList(w).Select(2)
			assertVersionShown(t, w, "two")

			historyList(w).Select(0)
			assertVersionShown(t, w, "four")
			if hasDialogButton(w, restoreButton) {
				t.Error("the current version has a Restore button")
			}

			tapDialogButton(t, w, "Close")
			assertNoDialog(t, w)
			assertShows(t, ui, "# Beta\nfour")
		})
	}
}

func TestHistoryOfANoteWithOneVersion(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Beta\none")
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	test.Tap(ui.History)

	if got := historyRows(t, w); !slices.Equal(got, []string{"r1 · Created · Current"}) {
		t.Errorf("rows %q", got)
	}
	assertVersionShown(t, w, "one")
	if hasDialogButton(w, restoreButton) {
		t.Error("the current version has a Restore button")
	}
}

func TestHistoryDialogTakesUpMostOfTheWindow(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	test.Tap(ui.History)

	var got fyne.Size
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if p, ok := o.(*widget.PopUp); ok {
			got = p.Content.Size()
		}
	}
	window := w.Canvas().Size()
	if got.Width < window.Width*0.8 || got.Height < window.Height*0.8 || got.Width > window.Width || got.Height > window.Height {
		t.Errorf("dialog is %v in a window of %v", got, window)
	}
}

// The selected version is the second one, so the list opens at the top even
// where it does not fit.
func TestHistoryListOpensAtTheTop(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	w.Resize(fyne.NewSize(600, 400))
	test.Tap(ui.History)
	for _, o := range drawnTexts(w.Canvas().Overlays().Top()) {
		if strings.HasPrefix(o.Text.Text, "r4 ") {
			return
		}
	}
	t.Error("the current version is scrolled out of view")
}

func TestHistoryTime(t *testing.T) {
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.Local)
	for want, at := range map[string]time.Time{
		"Dec 24, 14:30":       time.Date(2026, 12, 24, 14, 30, 0, 0, time.Local),
		"Dec 31, 2025, 23:59": time.Date(2025, 12, 31, 23, 59, 0, 0, time.Local),
	} {
		if got := gui.HistoryTimeForTest(now, at.UTC()); got != want {
			t.Errorf("%v: %q, want %q", at, got, want)
		}
	}
}

func TestHistoryLinksAndCopy(t *testing.T) {
	c := newServer(t)
	body := "# Beta\n[[Missing]] #home [web](https://example.com) www.example.com\n\n| t |\n| --- |\n| [[Gone]] |\n\n```\ncode\n```"
	create(t, c, body)
	ui, w := openCached(t, c, "")
	ui.List.Select(0)
	test.Tap(ui.History)
	v := historyViewer(t, w)

	webLinks := map[string]string{"web": "https://example.com", "www.example.com": "http://www.example.com"}
	tapped, web := 0, 0
	for _, o := range test.LaidOutObjects(v) {
		h, ok := o.(*widget.Hyperlink)
		if !ok {
			continue
		}
		if want, ok := webLinks[h.Text]; ok {
			if h.OnTapped != nil || h.URL.String() != want {
				t.Errorf("%q does not open %s in the browser, but %v", h.Text, want, h.URL)
			}
			web++
			continue
		}
		test.TapAt(h, fyne.NewPos(h.MinSize().Width/2, h.Size().Height/2))
		if h.OnTapped == nil {
			t.Errorf("%q would open %v", h.Text, h.URL)
		}
		tapped++
	}
	if web != len(webLinks) {
		t.Errorf("found %d web links, want %d", web, len(webLinks))
	}
	if tapped != 3 {
		t.Errorf("tapped %d note and project links, want 3", tapped)
	}
	if got := serverTitles(t, c); !slices.Equal(got, []string{"Beta"}) {
		t.Errorf("a link made a note: %q", got)
	}
	if ui.Project.Selected != "All notes" {
		t.Errorf("a link selected project %q", ui.Project.Selected)
	}

	tapDialogButton(t, w, "Copy")
	if got := fyne.CurrentApp().Clipboard().Content(); got != "code" {
		t.Errorf("clipboard holds %q", got)
	}
}

func TestHistoryRestoresAVersion(t *testing.T) {
	for _, mode := range []string{"view", "edit"} {
		t.Run(mode, func(t *testing.T) {
			c := newServer(t)
			ui, w := openBeta(t, c)
			if mode == "edit" {
				test.Tap(ui.EditToggle)
			}
			test.Tap(ui.History)
			historyList(w).Select(2)

			tapDialogButton(t, w, restoreButton)
			if !strings.Contains(dialogText(w), `Restore revision r2 of "Beta"?`) {
				t.Errorf("asks %q", dialogText(w))
			}
			tapDialogButton(t, w, "Cancel")
			assertVersionShown(t, w, "two") // back in the history dialog
			if got := byTitle(t, c, "Beta").Revision; got != 4 {
				t.Fatalf("Cancel made revision %d", got)
			}

			restoreShown(t, w)
			assertNoDialog(t, w)
			assertShows(t, ui, "# Beta\ntwo")
			assertStatus(t, ui, `Restored revision r2 of "Beta".`)
			if n := byTitle(t, c, "Beta"); n.Body != "# Beta\ntwo" || n.Revision != 5 {
				t.Errorf("server holds %+v", n)
			}
		})
	}
}

// The open note is behind the server until the next sync; the restore goes
// by the list the user looked at.
func TestHistoryRestoresWhenTheOpenNoteIsBehind(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	if _, err := c.Rename(t.Context(), byTitle(t, c, "Beta").ID, "Gamma"); err != nil {
		t.Fatal(err)
	}

	test.Tap(ui.History)
	assertVersionShown(t, w, "four") // r4, the one before the rename
	restoreShown(t, w)

	assertNoDialog(t, w)
	assertShows(t, ui, "# Beta\nfour")
	assertStatus(t, ui, `Restored revision r4 of "Gamma".`)
}

func TestHistoryKeepsTheProblemOfTheSyncAfterARestore(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	ui, w := openBeta(t, c)
	test.Tap(ui.History)
	unplugAfter(cb, "POST", "/restore")

	restoreShown(t, w)

	assertNoDialog(t, w)
	assertShows(t, ui, "# Beta\none")
	if !strings.Contains(ui.Status.Text, "unreachable") {
		t.Errorf("status says %q, want the sync error", ui.Status.Text)
	}
}

func TestHistoryRestoreOfANoteChangedElsewhere(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	test.Tap(ui.History)
	historyList(w).Select(2) // r2
	if _, err := c.Rename(t.Context(), byTitle(t, c, "Beta").ID, "Gamma"); err != nil {
		t.Fatal(err)
	}

	restoreShown(t, w)

	if !strings.Contains(shownText(w), historyStale) {
		t.Errorf("dialog says %q", shownText(w))
	}
	want := []string{"r5 · Renamed · Current", "r4 · Edited", "r3 · Restored", "r2 · Edited", "r1 · Created"}
	if got := historyRows(t, w); !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
	assertVersionShown(t, w, "two")
	if got := byTitle(t, c, "Gamma"); got.Revision != 5 {
		t.Fatalf("server holds %+v, want nothing restored", got)
	}

	// The list marks r2's new row: choosing its old row, now r3, shows r3.
	historyList(w).Select(2)
	assertVersionShown(t, w, "one")
	if strings.Contains(shownText(w), historyStale) {
		t.Error("the message stays after choosing another version")
	}
	historyList(w).Select(3)

	restoreShown(t, w)
	assertNoDialog(t, w)
	assertShows(t, ui, "# Beta\ntwo")
}

// The version on show was merged away by a later edit elsewhere.
func TestHistoryRestoreWhenTheSelectedVersionIsGone(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	test.Tap(ui.History)
	updateElsewhere(t, c, "Beta", "# Beta\nfive") // replaces r4

	restoreShown(t, w) // r3
	historyList(w).Select(0)
	assertVersionShown(t, w, "five")
	updateElsewhere(t, c, "Beta", "# Beta\nsix") // replaces r5
	historyList(w).Select(2)
	restoreShown(t, w)

	if got := historyRows(t, w); got[0] != "r6 · Edited · Current" {
		t.Errorf("rows %q", got)
	}
	assertVersionShown(t, w, "two")
}

func TestHistoryRestoreWhenTheOldTitleIsTaken(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	if _, err := c.Rename(t.Context(), byTitle(t, c, "Beta").ID, "Gamma"); err != nil {
		t.Fatal(err)
	}
	create(t, c, "# Beta\nanother")
	ui.Sync()
	test.Tap(ui.History)

	restoreShown(t, w)

	if !strings.Contains(shownText(w), "Another note already has that title.") {
		t.Errorf("dialog says %q", shownText(w))
	}
	assertVersionShown(t, w, "four")
	if got := byTitle(t, c, "Gamma").Revision; got != 5 {
		t.Errorf("revision %d, want nothing restored", got)
	}
}

func TestHistoryRestoreOfANoteDeletedElsewhere(t *testing.T) {
	for _, when := range []string{"not synced", "synced"} {
		for _, mode := range []string{"view", "edit"} {
			t.Run(when+" "+mode, func(t *testing.T) {
				c := newServer(t)
				ui, w := openBeta(t, c)
				if mode == "edit" {
					test.Tap(ui.EditToggle)
				}
				test.Tap(ui.History)
				if err := c.Delete(t.Context(), byTitle(t, c, "Beta").ID); err != nil {
					t.Fatal(err)
				}
				if when == "synced" {
					ui.Sync()
					tapDialogButton(t, w, restoreButton)
				} else {
					restoreShown(t, w)
				}

				assertNoDialog(t, w)
				assertTitles(t, ui)
				assertStatus(t, ui, historyDeleted)
			})
		}
	}
}

// A 409 with the server lost before the sync: whether the note is gone is
// not known, so the dialog says what is.
func TestHistoryRestoreRefusedAndThenOffline(t *testing.T) {
	c := newServer(t)
	other := client.New(c.BaseURL, c.Token)
	cb := plug(c)
	ui, w := openBeta(t, c)
	test.Tap(ui.History)
	if err := other.Delete(t.Context(), byTitle(t, other, "Beta").ID); err != nil {
		t.Fatal(err)
	}
	unplugAfter(cb, "POST", "/restore")

	restoreShown(t, w)

	if !strings.Contains(shownText(w), "unreachable") || strings.Contains(shownText(w), "title") {
		t.Errorf("dialog says %q", shownText(w))
	}
}

func TestHistoryWhenTheServerIsUnreachable(t *testing.T) {
	c := newServer(t)
	cb := plug(c)
	ui, w := openBeta(t, c)

	cb.unplugged.Store(true)
	test.Tap(ui.History)
	assertNoDialog(t, w)
	if !strings.Contains(ui.Status.Text, "unreachable") {
		t.Errorf("status says %q", ui.Status.Text)
	}

	cb.unplugged.Store(false)
	ui.Sync()
	test.Tap(ui.History)
	cb.unplugged.Store(true)

	// Choosing a version fails: the one on show stays chosen.
	historyList(w).Select(3)
	if !strings.Contains(shownText(w), "unreachable") {
		t.Errorf("dialog says %q", shownText(w))
	}
	assertVersionShown(t, w, "one")
	restoreShown(t, w)
	if !strings.Contains(shownText(w), "unreachable") {
		t.Errorf("dialog says %q", shownText(w))
	}

	cb.unplugged.Store(false)
	if got := byTitle(t, c, "Beta").Revision; got != 4 {
		t.Fatalf("revision %d, want nothing restored", got)
	}
	historyList(w).Select(2)
	assertVersionShown(t, w, "two")
	if strings.Contains(shownText(w), "unreachable") {
		t.Errorf("dialog still says %q", shownText(w))
	}
}

// A sync that finds the server's database replaced while the dialog, or
// its question, is open: the note's ID now names another note.
func TestHistoryRefusesToRestoreAfterAReset(t *testing.T) {
	for _, when := range []string{"dialog", "question"} {
		t.Run(when, func(t *testing.T) {
			c := newServer(t)
			ui, w := openBeta(t, c)
			test.Tap(ui.History)
			if when == "question" {
				tapDialogButton(t, w, restoreButton)
			}
			old := c.BaseURL
			fresh := replaceServer(t, c)
			if old == c.BaseURL {
				t.Fatal("the server was not replaced")
			}
			createBeta(t, fresh) // the same ID and revisions
			ui.Sync()

			if when == "question" {
				tapDialogButton(t, w, "Restore")
			} else {
				tapDialogButton(t, w, restoreButton)
			}

			assertNoDialog(t, w)
			if got := byTitle(t, fresh, "Beta"); got.Revision != 4 {
				t.Errorf("the new database's note was restored: %+v", got)
			}
			if !strings.Contains(ui.Status.Text, "replaced") || !strings.Contains(ui.Status.Text, "Nothing was restored.") {
				t.Errorf("status says %q", ui.Status.Text)
			}
		})
	}
}

// Once the dialog is closed, the Edit menu acts on the note again.
func TestEditMenuReachesTheNoteAfterHistory(t *testing.T) {
	c := newServer(t)
	ui, w := openBeta(t, c)
	ui.Viewer.FocusGained()
	test.Tap(ui.History)
	w.Canvas().Focus(historyViewer(t, w))
	w.Canvas().Unfocus()
	tapDialogButton(t, w, "Close")
	w.Canvas().Unfocus()

	menuItem(t, w, "Edit", "Select all").Action()
	if got := ui.Viewer.SelectedText(); got != "Beta\nfour" {
		t.Errorf("Select all selected %q in the note", got)
	}
}
