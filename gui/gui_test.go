package gui_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/auth"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/handlers"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/offline"
	"github.com/johansundell/scribble/router"
	"github.com/johansundell/scribble/router/routertest"
	"github.com/johansundell/scribble/store"
	"github.com/johansundell/scribble/types"
	"golang.design/x/hotkey"
)

type discardSink struct{}

func (discardSink) Enqueue(types.UsageLog) {}

// newServer starts a real scribble server on a temp SQLite file and returns
// a client for it.
func newServer(t *testing.T) *client.Client {
	t.Helper()
	return startServer(t, nil, 0)
}

// newSharingServer is newServer with the web app on, which serves share
// links.
func newSharingServer(t *testing.T) *client.Client {
	t.Helper()
	return newSharingServerAt(t, 0)
}

// newSharingServerAt is newSharingServer at API level apiLevel (0: the
// current one).
func newSharingServerAt(t *testing.T, apiLevel int) *client.Client {
	t.Helper()
	a, err := auth.New(auth.Config{TOTPKey: []byte("abcdefghij0123456789"), Secret: []byte("0123456789abcdef0123456789abcdef"), SessionTTL: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	return startServer(t, a, apiLevel)
}

// shownObjects is o and what it shows, laid out, leaving out hidden objects
// and all they hold, such as the content of a tab that is not selected.
func shownObjects(o fyne.CanvasObject) []fyne.CanvasObject {
	test.LaidOutObjects(o) // lays it out
	return objectsIn(o)
}

// objectsIn returns the visible objects in o as they are. shownObjects lays
// them out by making new renderers, after which a code block no longer
// redraws the one it has.
func objectsIn(o fyne.CanvasObject) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	var walk func(fyne.CanvasObject)
	walk = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		out = append(out, o)
		switch o := o.(type) {
		case fyne.Widget:
			for _, c := range test.WidgetRenderer(o).Objects() {
				walk(c)
			}
		case *fyne.Container:
			for _, c := range o.Objects {
				walk(c)
			}
		}
	}
	walk(o)
	return out
}

// startServer starts the server, with the web app on when a is not nil, at
// API level apiLevel (0: the current one) and with extra options more.
func startServer(t *testing.T, a *auth.Authenticator, apiLevel int, more ...handlers.Option) *client.Client {
	t.Helper()
	gin.SetMode(gin.TestMode)
	s, err := store.NewSQLite(filepath.Join(t.TempDir(), "gui.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	opts := more
	if a != nil {
		opts = append(opts, handlers.WithAuth(a))
	}
	h, err := handlers.NewHandler(s, false, fstest.MapFS{}, "test", "dev", opts...)
	if err != nil {
		t.Fatal(err)
	}
	r, err := router.NewRouter(router.Config{
		Handler: h, Auth: a, LogSink: discardSink{}, Tokens: routertest.Token("tok"),
		Assets: fstest.MapFS{}, Version: "dev", APILevel: apiLevel,
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return client.New(srv.URL, "tok")
}

func create(t *testing.T, c *client.Client, body string) {
	t.Helper()
	if _, err := c.Create(context.Background(), body); err != nil {
		t.Fatal(err)
	}
}

// open shows the GUI in a headless test window.
func open(t *testing.T, c *client.Client) (*gui.UI, fyne.Window) {
	t.Helper()
	ui, w := openWithSpy(t, c)
	return ui, w.Window
}

// listTitles returns the titles the note list is showing, top to bottom.
func listTitles(ui *gui.UI) []string {
	var out []string
	for _, o := range test.LaidOutObjects(ui.List) {
		if l, ok := o.(*widget.Label); ok && l.Visible() && l.Text != "" {
			out = append(out, l.Text)
		}
	}
	return out
}

func assertTitles(t *testing.T, ui *gui.UI, want ...string) {
	t.Helper()
	if got := listTitles(ui); !slices.Equal(got, want) {
		t.Fatalf("list shows %q, want %q", got, want)
	}
}

func TestListsNotesNewestFirst(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Ideas\nfly")

	ui, _ := open(t, c)

	assertTitles(t, ui, "Ideas", "Groceries")
}

func TestSearchFiltersListAsYouType(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk and eggs")
	create(t, c, "# Ideas\nfly to the moon")

	ui, _ := open(t, c)
	test.Type(ui.Search, "moon")
	assertTitles(t, ui, "Ideas")

	ui.Search.SetText("")
	assertTitles(t, ui, "Ideas", "Groceries")
}

// segment returns the viewer's text segment with exactly this text, looking
// inside lists and paragraphs too.
func segment(ui *gui.UI, text string) *widget.TextSegment {
	return findSegment(ui.Viewer.Segments, text)
}

func findSegment(segs []widget.RichTextSegment, text string) *widget.TextSegment {
	for _, s := range segs {
		switch s := s.(type) {
		case *widget.TextSegment:
			if s.Text == text {
				return s
			}
		case interface {
			Segments() []widget.RichTextSegment
		}:
			if ts := findSegment(s.Segments(), text); ts != nil {
				return ts
			}
		}
	}
	return nil
}

func TestSelectingNoteShowsRenderedMarkdown(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Ideas\nfly **high**")

	ui, _ := open(t, c)
	ui.List.Select(0)

	if s := segment(ui, "high"); s == nil || !s.Style.TextStyle.Bold {
		t.Fatalf("want bold %q in the viewer, got segments %#v", "high", ui.Viewer.Segments)
	}
	if segment(ui, "milk") != nil {
		t.Error("viewer still shows another note")
	}
}

func byTitle(t *testing.T, c *client.Client, title string) *notes.Note {
	t.Helper()
	n, err := c.ByTitle(context.Background(), title)
	if err != nil {
		t.Fatalf("note %q: %v", title, err)
	}
	return n
}

func TestEditAndSaveNote(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, _ := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)

	if !ui.Editor.Visible() || ui.Viewer.Visible() {
		t.Fatal("edit mode should show the editor instead of the viewer")
	}
	if ui.Editor.Text != "# Ideas\nfly" {
		t.Fatalf("editor holds %q, want the raw Markdown", ui.Editor.Text)
	}

	ui.Editor.SetText("# Big ideas\nfly **higher**")
	test.Tap(ui.Save)

	saved := byTitle(t, c, "Big ideas")
	if saved.Body != "# Big ideas\nfly **higher**" || saved.Revision != 2 {
		t.Fatalf("server holds %+v", saved)
	}
	if ui.Editor.Visible() || !ui.Viewer.Visible() {
		t.Error("saving should return to view mode")
	}
	if s := segment(ui, "higher"); s == nil || !s.Style.TextStyle.Bold {
		t.Error("viewer does not show the saved note")
	}
	assertTitles(t, ui, "Big ideas")
}

func TestSaveRefusedWhenNoteChangedElsewhere(t *testing.T) {
	c, ui, w := staleSave(t)

	if got := byTitle(t, c, "Ideas").Body; got != "# Ideas\ntheirs" {
		t.Fatalf("server holds %q; the other edit was overwritten", got)
	}
	if !ui.Editor.Visible() || ui.Editor.Text != "# Ideas\nmine" {
		t.Error("the user's edit should stay open in the editor")
	}
	if !strings.Contains(ui.Status.Text, "changed elsewhere") {
		t.Errorf("status says %q", ui.Status.Text)
	}
	if w.Canvas().Overlays().Top() == nil {
		t.Error("no dialog asks how to resolve the conflict")
	}
}

// staleSave opens Ideas, edits it to "mine", has someone else save
// "theirs", then taps Save, which the server refuses.
func staleSave(t *testing.T) (*client.Client, *gui.UI, fyne.Window) {
	t.Helper()
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nmine")
	theirs := byTitle(t, c, "Ideas")
	if _, err := c.Update(context.Background(), theirs.ID, "# Ideas\ntheirs", theirs.Revision); err != nil {
		t.Fatal(err)
	}
	test.Tap(ui.Save)
	return c, ui, w
}

func TestStaleSaveKeepEditingLeavesTheDraftOpen(t *testing.T) {
	c, ui, w := staleSave(t)

	tapDialogButton(t, w, "Keep editing")

	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("the conflict dialog is still open")
	}
	if byTitle(t, c, "Ideas").Body != "# Ideas\ntheirs" {
		t.Fatal("keep editing saved the draft")
	}
	if !ui.Editor.Visible() || ui.Editor.Text != "# Ideas\nmine" {
		t.Fatalf("editor visible %v with %q, want the draft", ui.Editor.Visible(), ui.Editor.Text)
	}
}

func TestStaleSaveOverwriteReplacesTheirVersion(t *testing.T) {
	c, ui, w := staleSave(t)

	tapDialogButton(t, w, "Overwrite")

	if got := byTitle(t, c, "Ideas").Body; got != "# Ideas\nmine" {
		t.Fatalf("server holds %q; status %q", got, ui.Status.Text)
	}
	if ui.Editor.Visible() || segment(ui, "mine") == nil {
		t.Error("overwriting should show the saved note in view mode")
	}
	if ui.Status.Text != "" {
		t.Errorf("status says %q", ui.Status.Text)
	}

	// The open note now has the overwritten revision: the next save is not stale.
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nmine again")
	test.Tap(ui.Save)
	if got := byTitle(t, c, "Ideas").Body; got != "# Ideas\nmine again" {
		t.Fatalf("save after overwrite: server holds %q, status %q", got, ui.Status.Text)
	}
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("the save after overwrite asked about a conflict")
	}
}

func TestStaleSaveReloadShowsTheirVersionAndKeepsTheDraftOnTheClipboard(t *testing.T) {
	c, ui, w := staleSave(t)

	tapDialogButton(t, w, "Reload")

	if byTitle(t, c, "Ideas").Body != "# Ideas\ntheirs" {
		t.Fatal("reload saved the draft")
	}
	if ui.Editor.Visible() || segment(ui, "theirs") == nil {
		t.Fatalf("reload should show the latest version, got %#v", ui.Viewer.Segments)
	}
	if got := fyne.CurrentApp().Clipboard().Content(); got != "# Ideas\nmine" {
		t.Fatalf("clipboard holds %q, want the draft", got)
	}
	if want := "Loaded the latest version. Your edit is on the clipboard."; ui.Status.Text != want {
		t.Errorf("status says %q, want %q", ui.Status.Text, want)
	}

	// Editing the reloaded version saves without a conflict.
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\ntheirs and mine")
	test.Tap(ui.Save)
	if got := byTitle(t, c, "Ideas").Body; got != "# Ideas\ntheirs and mine" {
		t.Fatalf("save after reload: server holds %q, status %q", got, ui.Status.Text)
	}
}

func TestCreateNewNote(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, _ := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.NewNote)

	if !ui.Editor.Visible() || ui.Editor.Text != "" {
		t.Fatalf("New should open an empty editor, got %q", ui.Editor.Text)
	}
	ui.Editor.SetText("\n\nShopping list\n- **eggs**")
	test.Tap(ui.Save)

	if got := byTitle(t, c, "Shopping list").Body; got != "\n\nShopping list\n- **eggs**" {
		t.Fatalf("server holds %q", got)
	}
	if byTitle(t, c, "Ideas").Body != "# Ideas\nfly" {
		t.Error("the previously open note was changed")
	}
	if s := segment(ui, "eggs"); s == nil || !s.Style.TextStyle.Bold {
		t.Error("viewer does not show the new note")
	}
	assertTitles(t, ui, "Shopping list", "Ideas")
}

// tapDialogButton taps the button labelled text in the dialog on top of w.
func tapDialogButton(t *testing.T, w fyne.Window, text string) {
	t.Helper()
	test.Tap(dialogButton(t, w, text))
}

func TestTogglingToViewPreviewsUnsavedEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, _ := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nfly **higher**")

	test.Tap(ui.EditToggle)
	if s := segment(ui, "higher"); s == nil || !s.Style.TextStyle.Bold {
		t.Error("view mode should preview the unsaved edit")
	}
	test.Tap(ui.EditToggle)
	if ui.Editor.Text != "# Ideas\nfly **higher**" {
		t.Fatalf("editor holds %q; the unsaved edit was lost", ui.Editor.Text)
	}
	if byTitle(t, c, "Ideas").Body != "# Ideas\nfly" {
		t.Error("toggling should not save")
	}
}

func TestNewNoteFromFreshStart(t *testing.T) {
	c := newServer(t)

	ui, _ := open(t, c)
	test.Tap(ui.NewNote)
	ui.Editor.SetText("# Plans\n**soon**")

	if ui.EditToggle.Disabled() {
		t.Fatal("the new note's draft cannot be previewed")
	}
	test.Tap(ui.EditToggle)
	if s := segment(ui, "soon"); s == nil || !s.Style.TextStyle.Bold {
		t.Error("view mode should preview the draft")
	}
	if !ui.Delete.Disabled() {
		t.Error("an unsaved draft cannot be deleted")
	}
	test.Tap(ui.Save)
	byTitle(t, c, "Plans")
	assertTitles(t, ui, "Plans")
}

func TestSwitchingNotesAsksBeforeDiscardingEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Ideas\nfly")

	ui, w := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nunsaved")

	ui.List.Select(1)
	tapDialogButton(t, w, "Cancel")
	if ui.Editor.Text != "# Ideas\nunsaved" || !ui.Editor.Visible() {
		t.Fatalf("cancelling should keep the edit open, editor holds %q", ui.Editor.Text)
	}

	test.Tap(ui.NewNote)
	tapDialogButton(t, w, "Cancel")
	if ui.Editor.Text != "# Ideas\nunsaved" {
		t.Fatalf("cancelling New should keep the edit, editor holds %q", ui.Editor.Text)
	}

	ui.List.Select(1)
	tapDialogButton(t, w, "Discard")
	if segment(ui, "milk") == nil {
		t.Error("discarding should open the other note")
	}
	if byTitle(t, c, "Ideas").Body != "# Ideas\nfly" {
		t.Error("discarding should not save")
	}
}

func TestReopeningAfterConflictLoadsLatestVersion(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Ideas\nfly")

	ui, w := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nmine")
	theirs := byTitle(t, c, "Ideas")
	if _, err := c.Update(context.Background(), theirs.ID, "# Ideas\ntheirs", theirs.Revision); err != nil {
		t.Fatal(err)
	}
	test.Tap(ui.Save) // refused: 412

	ui.List.Select(1)
	tapDialogButton(t, w, "Discard")
	ui.List.Select(0)
	if s := segment(ui, "theirs"); s == nil {
		t.Fatalf("reopening should show the latest version, got %#v", ui.Viewer.Segments)
	}

	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\ntheirs and mine")
	test.Tap(ui.Save)
	if got := byTitle(t, c, "Ideas").Body; got != "# Ideas\ntheirs and mine" {
		t.Fatalf("save after reopening failed: server holds %q, status %q", got, ui.Status.Text)
	}
}

func TestClosingAsksBeforeDiscardingEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, w := open(t, c)
	closed := false
	w.SetOnClosed(func() { closed = true })

	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nunsaved")

	ui.Close()
	tapDialogButton(t, w, "Cancel")
	if closed || ui.Editor.Text != "# Ideas\nunsaved" {
		t.Fatal("cancelling should keep the window and the edit open")
	}

	ui.Close()
	tapDialogButton(t, w, "Discard")
	if !closed {
		t.Fatal("discarding should close the window")
	}
}

func TestClosingWithoutChangesClosesStraightAway(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, w := open(t, c)
	closed := false
	w.SetOnClosed(func() { closed = true })
	ui.List.Select(0)

	ui.Close()
	if !closed {
		t.Fatal("the window should close without asking")
	}
}

func TestSearchKeepsErrorInStatus(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Ideas\nfly")

	ui, _ := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Groceries\ndup title")
	test.Tap(ui.Save)
	if !strings.Contains(ui.Status.Text, "already has that title") {
		t.Fatalf("status says %q", ui.Status.Text)
	}

	test.Type(ui.Search, "fly")
	if !strings.Contains(ui.Status.Text, "already has that title") {
		t.Errorf("searching cleared the error, status says %q", ui.Status.Text)
	}
}

func TestProjectFilterNarrowsList(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nfor #Scribble and #home")
	create(t, c, "# Bugs\n#scribble sync bug")
	create(t, c, "# Groceries\nmilk")

	ui, _ := open(t, c)
	if want := []string{"All notes", "home", "scribble"}; !slices.Equal(ui.Project.Options, want) {
		t.Fatalf("project options %q, want %q", ui.Project.Options, want)
	}
	if ui.Project.Selected != "All notes" {
		t.Errorf("starts on %q, want All notes", ui.Project.Selected)
	}

	ui.Project.SetSelected("scribble")
	assertTitles(t, ui, "Bugs", "Plans")

	test.Type(ui.Search, "sync")
	assertTitles(t, ui, "Bugs")

	ui.Search.SetText("")
	ui.Project.SetSelected("All notes")
	assertTitles(t, ui, "Groceries", "Bugs", "Plans")
}

// link returns the viewer's hyperlink with exactly this text.
func link(ui *gui.UI, text string) *widget.HyperlinkSegment {
	return findLink(ui.Viewer.Segments, text)
}

func findLink(segs []widget.RichTextSegment, text string) *widget.HyperlinkSegment {
	for _, s := range segs {
		switch s := s.(type) {
		case *widget.HyperlinkSegment:
			if s.Text == text {
				return s
			}
		case interface {
			Segments() []widget.RichTextSegment
		}:
			if l := findLink(s.Segments(), text); l != nil {
				return l
			}
		}
	}
	return nil
}

// tapLink taps the rendered hyperlink with this text in the viewer, the way
// a user clicks it.
func tapLink(t *testing.T, ui *gui.UI, text string) {
	t.Helper()
	for _, o := range test.LaidOutObjects(ui.Viewer) {
		if h, ok := o.(*widget.Hyperlink); ok && h.Text == text {
			// Taps beside the text are ignored, and a link may be laid out
			// wider than its text; aim at the middle of the text.
			test.TapAt(h, fyne.NewPos(h.MinSize().Width/2, h.Size().Height/2))
			return
		}
	}
	t.Fatalf("the viewer shows no %q link, segments %#v", text, ui.Viewer.Segments)
}

func TestTappingProjectLinkSwitchesFilter(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nfor #Scribble and #home\n\n- see #home-lab\n\n| where |\n| --- |\n| at #work |")
	create(t, c, "# Bugs\n#scribble sync bug")
	create(t, c, "# Lab\n#home-lab")
	create(t, c, "# Job\n#work")

	ui, _ := open(t, c)
	ui.List.Select(3) // Plans
	if link(ui, "#Plans") != nil {
		t.Error("the title line must not become a project link")
	}

	tapLink(t, ui, "#Scribble")
	if ui.Project.Selected != "scribble" {
		t.Fatalf("project filter is %q, want scribble", ui.Project.Selected)
	}
	assertTitles(t, ui, "Bugs", "Plans")

	tapLink(t, ui, "#home-lab") // inside a list item
	assertTitles(t, ui, "Lab", "Plans")
	if segment(ui, "for ") == nil {
		t.Error("switching project should keep the open note")
	}

	tapLink(t, ui, "#work") // inside a table cell
	assertTitles(t, ui, "Job", "Plans")
}

// checkBox returns the viewer's task-list item with exactly this text.
func checkBox(segs []widget.RichTextSegment, text string) *widget.CheckBoxSegment {
	for _, s := range segs {
		switch s := s.(type) {
		case *widget.CheckBoxSegment:
			if s.Text == text {
				return s
			}
		case interface {
			Segments() []widget.RichTextSegment
		}:
			if c := checkBox(s.Segments(), text); c != nil {
				return c
			}
		}
	}
	return nil
}

func TestTaskListWithTagsRenders(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Todo\n\n- [ ] #home\n- [x] do #home more")

	ui, _ := open(t, c)
	ui.List.Select(0) // panicked in Fyne's renderer before the fix

	for _, want := range []string{"#home", "do #home more"} {
		if checkBox(ui.Viewer.Segments, want) == nil {
			t.Errorf("no task item %q, segments %#v", want, ui.Viewer.Segments)
		}
	}
}

func TestTaskListWithFormattingRenders(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Todo\n\n- [ ] **bold** item\n- [ ] [a link](https://example.com) item\n- [ ] ``  code  `` item\n- [ ] plain then **bold**")

	ui, _ := open(t, c)
	ui.List.Select(0) // panicked in Fyne's renderer before the fix

	for _, want := range []string{"bold item", "a link item", "code item", "plain then bold"} {
		if checkBox(ui.Viewer.Segments, want) == nil {
			t.Errorf("no task item %q, segments %#v", want, ui.Viewer.Segments)
		}
	}
}

func TestPreviewTaskListDraftWithFormatting(t *testing.T) {
	c := newServer(t)
	ui, _ := open(t, c)
	test.Tap(ui.NewNote)
	test.Type(ui.Editor, "# Draft\n\n- [ ] **bold** item\n- [ ] plain then **bold**")
	test.Tap(ui.EditToggle) // Edit -> View preview

	if ui.Viewer.Hidden {
		t.Fatal("viewer should be visible after toggling to View")
	}
	for _, want := range []string{"bold item", "plain then bold"} {
		if checkBox(ui.Viewer.Segments, want) == nil {
			t.Errorf("no task item %q, segments %#v", want, ui.Viewer.Segments)
		}
	}
}

func TestShowViewParsePanicRecovery(t *testing.T) {
	restore := gui.SetParseMarkdownForTest(func(string) *widget.RichText {
		panic("simulated renderer panic")
	})
	defer restore()

	c := newServer(t)
	create(t, c, "# Title\n\nSome content")
	ui, _ := open(t, c)
	ui.List.Select(0) // triggers showView

	if !strings.Contains(ui.Status.Text, "Failed to render note as Markdown") {
		t.Fatalf("expected status message on panic, got %q", ui.Status.Text)
	}
	if len(ui.Viewer.Segments) != 1 {
		t.Fatalf("expected fallback text segment, got %d segments", len(ui.Viewer.Segments))
	}
	ts, ok := ui.Viewer.Segments[0].(*widget.TextSegment)
	if !ok || !strings.Contains(ts.Text, "Some content") {
		t.Fatalf("expected raw text in viewer, got %#v", ui.Viewer.Segments[0])
	}
}

func TestNewNoteInProjectStaysInProject(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\n#scribble")

	ui, w := open(t, c)
	test.Tap(ui.NewNote)
	if ui.Editor.Text != "" {
		t.Fatalf("New outside a project should be empty, got %q", ui.Editor.Text)
	}
	ui.Project.SetSelected("scribble")
	test.Tap(ui.NewNote)
	tapDialogButton(t, w, "Discard") // the empty draft from the first New
	if ui.Editor.Text != "\n\n#scribble\n" {
		t.Fatalf("editor holds %q, want the project tag pre-filled", ui.Editor.Text)
	}

	test.Type(ui.Editor, "Roadmap") // the cursor starts on the title line
	test.Tap(ui.Save)
	assertTitles(t, ui, "Roadmap", "Plans")
}

func TestTappingTagOfUnsavedDraftSwitchesFilter(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nmilk")

	ui, _ := open(t, c)
	test.Tap(ui.NewNote)
	ui.Editor.SetText("# Draft\nfor #brand-new")
	test.Tap(ui.EditToggle)

	tapLink(t, ui, "#brand-new")
	if ui.Project.Selected != "brand-new" {
		t.Fatalf("project filter is %q, want brand-new", ui.Project.Selected)
	}
	assertTitles(t, ui)
}

func TestNewNoteInProjectStartsOnTitleLine(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nfirst line\nsecond line #scribble")

	ui, _ := open(t, c)
	ui.Project.SetSelected("scribble")
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.CursorRow, ui.Editor.CursorColumn = 2, 5 // in the note's body
	test.Tap(ui.EditToggle)                            // back to view, no edits

	test.Tap(ui.NewNote)
	test.Type(ui.Editor, "Roadmap")
	if ui.Editor.Text != "Roadmap\n\n#scribble\n" {
		t.Fatalf("editor holds %q; typing should land on the title line", ui.Editor.Text)
	}
}

func TestSavingUntitledProjectDraftIsRefused(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\n#scribble")

	ui, _ := open(t, c)
	ui.Project.SetSelected("scribble")
	test.Tap(ui.NewNote)
	ui.Project.SetSelected("All notes") // the check must not rely on the filter
	test.Tap(ui.Save)

	if _, err := c.ByTitle(context.Background(), "scribble"); !client.IsNotFound(err) {
		t.Fatalf("the untitled draft was saved as %q: %v", "scribble", err)
	}
	if !ui.Editor.Visible() || ui.Editor.Text != "\n\n#scribble\n" {
		t.Errorf("the draft should stay open, editor holds %q", ui.Editor.Text)
	}
	if !strings.Contains(ui.Status.Text, "title") {
		t.Errorf("status says %q", ui.Status.Text)
	}
}

func TestSavingProjectDraftWithTitleWorks(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\n#scribble")

	ui, _ := open(t, c)
	ui.Project.SetSelected("scribble")
	test.Tap(ui.NewNote)
	test.Type(ui.Editor, "#Roadmap") // a title that looks like a tag
	test.Tap(ui.Save)
	if got := byTitle(t, c, "Roadmap").Body; got != "#Roadmap\n\n#scribble\n" {
		t.Fatalf("server holds %q, status %q", got, ui.Status.Text)
	}
	assertTitles(t, ui, "Roadmap", "Plans")

	test.Tap(ui.NewNote)
	test.Type(ui.Editor, "#scribble") // titled after its own project
	test.Tap(ui.Save)
	if got := byTitle(t, c, "scribble").Body; got != "#scribble\n\n#scribble\n" {
		t.Fatalf("server holds %q, status %q", got, ui.Status.Text)
	}

	ui.Project.SetSelected("All notes")
	test.Tap(ui.NewNote)
	ui.Editor.SetText("#Ideas\nbody")
	test.Tap(ui.Save)
	byTitle(t, c, "Ideas")
}

func TestSavingNewTagAddsProject(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nnothing yet")

	ui, _ := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Plans\nnow #tagged")
	test.Tap(ui.Save)

	if want := []string{"All notes", "tagged"}; !slices.Equal(ui.Project.Options, want) {
		t.Fatalf("project options %q, want %q", ui.Project.Options, want)
	}
}

func TestDeleteNoteAfterConfirming(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Ideas\nfly")

	ui, w := open(t, c)
	ui.List.Select(0)

	test.Tap(ui.Delete)
	tapDialogButton(t, w, "Cancel")
	byTitle(t, c, "Ideas")
	assertTitles(t, ui, "Ideas", "Groceries")

	test.Tap(ui.Delete)
	tapDialogButton(t, w, "Delete")

	if _, err := c.ByTitle(context.Background(), "Ideas"); !client.IsNotFound(err) {
		t.Fatalf("note still on the server: %v", err)
	}
	assertTitles(t, ui, "Groceries")
	if segment(ui, "fly") != nil {
		t.Error("viewer still shows the deleted note")
	}
}

func TestTappingWikiLinkOpensNote(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nbuy from [[groceries]] and `[[code]]`\n\n| see |\n| --- |\n| [[Groceries]] |")

	ui, _ := open(t, c)
	ui.List.Select(0) // Plans
	if segment(ui, "[[code]]") == nil {
		t.Error("a [[link]] in code must stay code")
	}

	tapLink(t, ui, "groceries")
	if segment(ui, "milk") == nil {
		t.Fatalf("viewer should show Groceries, segments %#v", ui.Viewer.Segments)
	}
	assertTitles(t, ui, "Plans", "Groceries")

	ui.List.Select(0)
	tapLink(t, ui, "Groceries") // inside a table cell
	if segment(ui, "milk") == nil {
		t.Fatal("a link in a table cell should open Groceries")
	}
}

func TestWikiLinksShowTitlesLiterally(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\n[[C:\\temp\\]] [[*star*]] [[snake_case_]] [[<b>x</b>]] [[Plan #home]] [[a & b]]")

	ui, _ := open(t, c)
	ui.List.Select(0)
	for _, title := range []string{`C:\temp\`, "*star*", "snake_case_", "<b>x</b>", "Plan #home", "a & b"} {
		l := link(ui, title)
		if l == nil {
			t.Errorf("no link %q, segments %#v", title, ui.Viewer.Segments)
			continue
		}
		if got, ok := notes.LinkTitle(l.URL); !ok || got != title {
			t.Errorf("link %q points at %q", title, got)
		}
	}
}

func TestBareAddressesAreLinks(t *testing.T) {
	c := newServer(t)
	body := "# Plans\nsee https://x.com/a_b_c?a=1&copy=2 or <me@example.com>\n\n- [ ] read https://example.com/a_b"
	create(t, c, body)

	ui, _ := open(t, c)
	ui.List.Select(0)
	for text, target := range map[string]string{
		"https://x.com/a_b_c?a=1&copy=2": "https://x.com/a_b_c?a=1&copy=2",
		"me@example.com":                 "mailto:me@example.com",
	} {
		l := link(ui, text)
		if l == nil {
			t.Errorf("no link %q, segments %#v", text, ui.Viewer.Segments)
			continue
		}
		// Without OnTapped, Fyne opens the URL with the system's app.
		if l.OnTapped != nil || l.URL.String() != target {
			t.Errorf("link %q opens %v, want %q", text, l.URL, target)
		}
	}
	if checkBox(ui.Viewer.Segments, "read https://example.com/a_b") == nil {
		t.Errorf("no task item with the address, segments %#v", ui.Viewer.Segments)
	}
	if ui.Editor.Text != body {
		t.Errorf("the note's text became %q", ui.Editor.Text)
	}
}

func TestTappingWikiLinkToMissingNoteCreatesIt(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nsee [[Packing List]]")

	ui, w := open(t, c)
	ui.List.Select(0)
	tapLink(t, ui, "Packing List")

	n := byTitle(t, c, "Packing List")
	assertTitles(t, ui, "Packing List", "Plans")
	if !ui.Editor.Visible() || ui.Editor.Text != n.Body {
		t.Fatalf("want the new note open for editing, editor visible %v with %q", ui.Editor.Visible(), ui.Editor.Text)
	}
	if w.Canvas().Focused() != ui.Editor {
		t.Fatalf("the editor should have keyboard focus, %v has", w.Canvas().Focused())
	}
	test.Type(w.Canvas().Focused(), "socks") // where the keyboard goes
	test.Tap(ui.Save)
	if got := byTitle(t, c, "Packing List").Body; !strings.HasPrefix(got, "# Packing List\nsocks") {
		t.Fatalf("typing should continue below the title, saved %q", got)
	}
}

func TestWikiLinkCreatesNoteInActiveProject(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Plans\nsee [[Packing List]]\n#trip")

	ui, _ := open(t, c)
	ui.Project.SetSelected("trip")
	ui.List.Select(0)
	tapLink(t, ui, "Packing List")

	if n := byTitle(t, c, "Packing List"); !notes.HasProject(n.Body, "trip") {
		t.Fatalf("new note should be tagged #trip, has %q", n.Body)
	}
	assertTitles(t, ui, "Packing List", "Plans")
}

func TestFollowingWikiLinkClearsOldError(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nsee [[Groceries]]")

	ui, w := open(t, c)
	ui.List.Select(1) // Groceries
	renameTo(t, ui, w, "Plans", "Rename")
	if ui.Status.Text == "" {
		t.Fatal("renaming to a taken title should report an error")
	}
	ui.List.Select(0) // Plans
	tapLink(t, ui, "Groceries")
	if ui.Status.Text != "" {
		t.Fatalf("status still says %q", ui.Status.Text)
	}
}

func TestTappingWikiLinkAsksBeforeDiscardingEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nsee [[Groceries]]")

	ui, w := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	test.Type(ui.Editor, "draft ")
	test.Tap(ui.EditToggle) // preview the unsaved edit

	tapLink(t, ui, "Groceries")
	tapDialogButton(t, w, "Cancel")
	if !strings.HasPrefix(ui.Editor.Text, "draft ") {
		t.Fatalf("cancelling should keep the edit, editor has %q", ui.Editor.Text)
	}

	tapLink(t, ui, "Groceries")
	tapDialogButton(t, w, "Discard")
	if segment(ui, "milk") == nil {
		t.Fatal("discarding should open Groceries")
	}
}

// backlinks returns the titles the "Linked from" panel shows, or nil when it
// is hidden.
func backlinks(ui *gui.UI) []string {
	if !ui.Backlinks.Visible() {
		return nil
	}
	var out []string
	for _, o := range test.LaidOutObjects(ui.Backlinks) {
		if b, ok := o.(*widget.Button); ok {
			out = append(out, b.Text)
		}
	}
	return out
}

func tapBacklink(t *testing.T, ui *gui.UI, title string) {
	t.Helper()
	for _, o := range test.LaidOutObjects(ui.Backlinks) {
		if b, ok := o.(*widget.Button); ok && b.Text == title {
			test.Tap(b)
			return
		}
	}
	t.Fatalf("no backlink %q, panel shows %q", title, backlinks(ui))
}

func TestBacklinksPanelListsLinkingNotes(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nsee [[Groceries]]")
	create(t, c, "# Recipes\nfrom [[groceries]]")
	create(t, c, "# Ideas\nfly")

	ui, _ := open(t, c)
	if got := backlinks(ui); got != nil {
		t.Fatalf("with no note open the panel shows %q", got)
	}
	ui.List.Select(3) // Groceries
	if got := backlinks(ui); !slices.Equal(got, []string{"Plans", "Recipes"}) {
		t.Fatalf("panel shows %q, want Plans and Recipes", got)
	}

	tapBacklink(t, ui, "Recipes")
	if segment(ui, "from ") == nil {
		t.Fatalf("tapping a backlink should open Recipes, segments %#v", ui.Viewer.Segments)
	}
	if got := backlinks(ui); got != nil {
		t.Fatalf("nothing links to Recipes, panel shows %q", got)
	}
}

func TestBacklinksFollowSavedEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nnothing yet")

	ui, _ := open(t, c)
	ui.List.Select(0) // Plans
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Plans\nsee [[Groceries]]")
	test.Tap(ui.Save)

	tapLink(t, ui, "Groceries")
	if got := backlinks(ui); !slices.Equal(got, []string{"Plans"}) {
		t.Fatalf("panel shows %q, want Plans", got)
	}
}

// renameTo taps Rename and enters title in the dialog, then taps button.
func renameTo(t *testing.T, ui *gui.UI, w fyne.Window, title, button string) {
	t.Helper()
	test.Tap(ui.Rename)
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("Rename showed no dialog")
	}
	for _, o := range test.LaidOutObjects(top) {
		if e, ok := o.(*widget.Entry); ok {
			e.SetText(title)
			tapDialogButton(t, w, button)
			return
		}
	}
	t.Fatal("the rename dialog has no entry")
}

func TestRenameNoteRewritesLinks(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nsee [[groceries]]")

	ui, w := open(t, c)
	ui.List.Select(1) // Groceries

	renameTo(t, ui, w, "Food", "Cancel")
	byTitle(t, c, "Groceries")

	renameTo(t, ui, w, "Food", "Rename")
	if got := byTitle(t, c, "Plans").Body; got != "# Plans\nsee [[Food]]" {
		t.Fatalf("Plans now reads %q", got)
	}
	assertTitles(t, ui, "Plans", "Food") // both just changed; newest id first
	if segment(ui, "Food") == nil || segment(ui, "milk") == nil {
		t.Fatalf("viewer should show the renamed note, segments %#v", ui.Viewer.Segments)
	}
	if got := backlinks(ui); !slices.Equal(got, []string{"Plans"}) {
		t.Fatalf("panel shows %q, want Plans", got)
	}
}

func TestRenameToTakenTitleIsRefused(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")
	create(t, c, "# Plans\nfly")

	ui, w := open(t, c)
	ui.List.Select(1) // Groceries
	renameTo(t, ui, w, "plans", "Rename")

	if ui.Status.Text != "Another note already has that title." {
		t.Fatalf("status is %q", ui.Status.Text)
	}
	byTitle(t, c, "Groceries")
}

func TestRenameNeedsSavedNoteWithoutEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Groceries\nmilk")

	ui, _ := open(t, c)
	if !ui.Rename.Disabled() {
		t.Error("Rename enabled with no note open")
	}
	ui.List.Select(0)
	if ui.Rename.Disabled() {
		t.Fatal("Rename disabled on a saved note")
	}
	test.Tap(ui.EditToggle)
	test.Type(ui.Editor, "x")
	if !ui.Rename.Disabled() {
		t.Error("Rename enabled with unsaved edits; save them first")
	}
}

type spyWindow struct {
	fyne.Window
	hidden    bool
	minimized bool
	closed    bool
	drop      func(fyne.Position, []fyne.URI)
}

func (s *spyWindow) SetOnDropped(f func(fyne.Position, []fyne.URI)) { s.drop = f }

func (s *spyWindow) Hide() {
	s.hidden = true
	s.Window.Hide()
}

func (s *spyWindow) Show() {
	s.hidden = false
	s.Window.Show()
}

func (s *spyWindow) RunNative(f func(any)) {
	f(s)
}

func (s *spyWindow) Restore() {
	s.minimized = false
}

func (s *spyWindow) Close() {
	s.closed = true
	s.Window.Close()
}

type fakeTray struct {
	menu *fyne.Menu
	icon fyne.Resource
	win  fyne.Window
}

func (f *fakeTray) SetSystemTrayMenu(m *fyne.Menu)    { f.menu = m }
func (f *fakeTray) SetSystemTrayIcon(r fyne.Resource) { f.icon = r }
func (f *fakeTray) SetSystemTrayWindow(w fyne.Window) { f.win = w }

func trayItem(t *testing.T, m *fyne.Menu, label string) *fyne.MenuItem {
	t.Helper()
	if m == nil {
		t.Fatal("tray menu is nil")
	}
	for _, item := range m.Items {
		if item.Label == label {
			return item
		}
	}
	t.Fatalf("tray menu has no %q item", label)
	return nil
}

func openWithSpy(t *testing.T, c *client.Client) (*gui.UI, *spyWindow) {
	t.Helper()
	a := test.NewTempApp(t)
	gui.NewAppearance(gui.ThemeDark, "").Apply(a) // the app always has a look
	raw := test.NewWindow(nil)
	t.Cleanup(func() {
		if slices.Contains(a.Driver().AllWindows(), raw) {
			raw.Close()
		}
	})
	w := &spyWindow{Window: raw}
	cache, err := offline.Open("")
	if err != nil {
		t.Fatal(err)
	}
	ui := gui.New(w, c, cache)
	ui.Sync()
	w.Resize(fyne.NewSize(900, 600))
	return ui, w
}

func TestSystemTrayKeepsAppResidentAndReopensWindow(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, w := openWithSpy(t, c)
	tray := &fakeTray{}
	ui.SetupTray(tray, nil)

	if tray.icon == nil {
		t.Fatal("expected system tray icon to be set")
	}
	if tray.win != w {
		t.Fatal("expected system tray window to be set")
	}
	for _, label := range []string{"New Note", "Open Scribble", "Quit"} {
		if item := trayItem(t, tray.menu, label); item.Action == nil {
			t.Fatalf("tray item %q has no action", label)
		}
	}

	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nunsaved")

	// Closing the main window with a tray hides it instead of closing or asking to discard.
	ui.Close()
	if w.closed || !w.hidden {
		t.Fatalf("closing the window should hide it to the tray (closed=%v, hidden=%v)", w.closed, w.hidden)
	}
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("hiding to the tray should not ask to discard unsaved edits")
	}
	if ui.Editor.Text != "# Ideas\nunsaved" {
		t.Fatalf("unsaved edit was lost on hide: %q", ui.Editor.Text)
	}

	// Open Scribble shows the window again with the unsaved edit intact.
	trayItem(t, tray.menu, "Open Scribble").Action()
	if w.hidden {
		t.Fatal("Open Scribble should show the hidden window")
	}
	if ui.Editor.Text != "# Ideas\nunsaved" || !ui.Editor.Visible() {
		t.Fatalf("expected unsaved edit still open after Open Scribble, got %q", ui.Editor.Text)
	}
}

func TestSystemTrayQuitAsksBeforeDiscardingEdits(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, w := openWithSpy(t, c)
	tray := &fakeTray{}
	ui.SetupTray(tray, nil)

	ui.List.Select(0)
	test.Tap(ui.EditToggle)
	ui.Editor.SetText("# Ideas\nunsaved")
	ui.Close() // hidden to tray

	// Quit from the tray while hidden with unsaved edits shows the window and asks.
	trayItem(t, tray.menu, "Quit").Action()
	if w.hidden {
		t.Fatal("Quit with unsaved edits should show the window so the prompt is visible")
	}
	tapDialogButton(t, w, "Cancel")
	if w.closed || ui.Editor.Text != "# Ideas\nunsaved" {
		t.Fatal("cancelling Quit should keep the window and edit open")
	}

	trayItem(t, tray.menu, "Quit").Action()
	tapDialogButton(t, w, "Discard")
	if !w.closed {
		t.Fatal("discarding on Quit should close the window")
	}

	// Without unsaved changes, an open Delete confirmation dialog blocks Quit
	// and must show the hidden window so the user can dismiss the dialog.
	ui2, w2 := openWithSpy(t, c)
	tray2 := &fakeTray{}
	ui2.SetupTray(tray2, nil)
	ui2.List.Select(0)
	test.Tap(ui2.Delete)
	ui2.Close() // hidden to tray while Delete dialog is open
	trayItem(t, tray2.menu, "Quit").Action()
	if w2.hidden || w2.closed {
		t.Fatalf("Quit with an open dialog should show the window (hidden=%v, closed=%v)", w2.hidden, w2.closed)
	}
	tapDialogButton(t, w2, "Cancel")

	// Without unsaved changes or an open dialog, Quit closes straight away.
	ui2.Close()
	trayItem(t, tray2.menu, "Quit").Action()
	if !w2.closed {
		t.Fatal("Quit without unsaved changes should close straight away")
	}
}

func TestOpenNewNoteFromTrayOrHotkey(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, w := openWithSpy(t, c)
	tray := &fakeTray{}
	ui.SetupTray(tray, nil)

	ui.List.Select(0)
	ui.Close() // hidden to tray

	// Tray "New Note" shows the window, opens a blank note, and focuses the editor ready for typing.
	trayItem(t, tray.menu, "New Note").Action()
	if w.hidden {
		t.Fatal("New Note should show the hidden window")
	}
	if !ui.Editor.Visible() || ui.Editor.Text != "" {
		t.Fatalf("expected blank editor visible, got %q", ui.Editor.Text)
	}
	if w.Canvas().Focused() != ui.Editor {
		t.Fatal("editor should be focused ready for typing")
	}
	test.Type(w.Canvas().Focused(), "# Quick note")
	if ui.Editor.Text != "# Quick note" {
		t.Fatalf("typing on focused widget landed %q, want %q", ui.Editor.Text, "# Quick note")
	}

	// Pressing the global hotkey (OpenNewNote) with unsaved edits asks before discarding.
	ui.Close()
	ui.OpenNewNote()
	if w.hidden {
		t.Fatal("OpenNewNote should show the hidden window")
	}
	tapDialogButton(t, w, "Cancel")
	if ui.Editor.Text != "# Quick note" {
		t.Fatalf("cancelling should keep the draft, got %q", ui.Editor.Text)
	}

	// Pressing the global hotkey (OpenNewNote) repeatedly while a discard prompt
	// is already open must not stack a second prompt over the new editor.
	ui.OpenNewNote()
	ui.OpenNewNote()
	tapDialogButton(t, w, "Discard")
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("a stale discard dialog remained open after confirming Discard")
	}
	if ui.Editor.Text != "" || w.Canvas().Focused() != ui.Editor {
		t.Fatalf("discarding should open a fresh focused editor, got %q", ui.Editor.Text)
	}
}

func TestTrayAndHotkeyRestoreMinimizedWindow(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")

	ui, w := openWithSpy(t, c)
	tray := &fakeTray{}
	ui.SetupTray(tray, nil)

	// Open Scribble restores a minimized window.
	w.minimized = true
	trayItem(t, tray.menu, "Open Scribble").Action()
	if w.minimized {
		t.Fatal("Open Scribble should restore a minimized window")
	}

	// Global hotkey / OpenNewNote restores a minimized window and focuses the editor.
	w.minimized = true
	ui.OpenNewNote()
	if w.minimized {
		t.Fatal("OpenNewNote should restore a minimized window")
	}
	if !ui.Editor.Visible() || w.Canvas().Focused() != ui.Editor {
		t.Fatal("OpenNewNote should open and focus the editor after restoring")
	}

	// Quit with unsaved changes restores a minimized window so the prompt is visible.
	test.Type(ui.Editor, "# Draft")
	w.minimized = true
	trayItem(t, tray.menu, "Quit").Action()
	if w.minimized {
		t.Fatal("Quit with unsaved changes should restore a minimized window")
	}
	tapDialogButton(t, w, "Cancel")
}

func TestParseHotkey(t *testing.T) {
	mods, key, err := gui.ParseHotkey("", gui.DefaultHotkey)
	if err != nil {
		t.Fatalf("default hotkey failed: %v", err)
	}
	if !slices.Equal(mods, []hotkey.Modifier{gui.ModCtrl, gui.ModAlt}) || key != hotkey.KeyN {
		t.Fatalf("default hotkey = (%v, %v), want Ctrl+Alt+N", mods, key)
	}

	mods, key, err = gui.ParseHotkey("ctrl+shift+f12", gui.DefaultHotkey)
	if err != nil {
		t.Fatalf("ctrl+shift+f12 failed: %v", err)
	}
	if !slices.Equal(mods, []hotkey.Modifier{gui.ModCtrl, gui.ModShift}) || key != hotkey.KeyF12 {
		t.Fatalf("got (%v, %v), want Ctrl+Shift+F12", mods, key)
	}

	mods, key, err = gui.ParseHotkey("Alt+Super+Space", gui.DefaultHotkey)
	if err != nil {
		t.Fatalf("Alt+Super+Space failed: %v", err)
	}
	if !slices.Equal(mods, []hotkey.Modifier{gui.ModAlt, gui.ModSuper}) || key != hotkey.KeySpace {
		t.Fatalf("got (%v, %v), want Alt+Super+Space", mods, key)
	}

	_, key0, err := gui.ParseHotkey("Ctrl+Alt+0", gui.DefaultHotkey)
	if err != nil {
		t.Fatalf("Ctrl+Alt+0 failed: %v", err)
	}
	_, key1, err := gui.ParseHotkey("Ctrl+Alt+1", gui.DefaultHotkey)
	if err != nil {
		t.Fatalf("Ctrl+Alt+1 failed: %v", err)
	}
	if key0 != gui.Key0 || key1 != gui.Key1 || key0 == key1 {
		t.Fatalf("digit keys = (0:%#x, 1:%#x), want (%#x, %#x)", key0, key1, gui.Key0, gui.Key1)
	}

	for _, disabled := range []string{"none", "OFF"} {
		mods, key, err = gui.ParseHotkey(disabled, gui.DefaultHotkey)
		if err != nil || mods != nil || key != 0 {
			t.Fatalf("ParseHotkey(%q) = (%v, %v, %v), want disabled", disabled, mods, key, err)
		}
	}

	for _, bad := range []string{"N", "Ctrl+", "Ctrl+Unknown", "Unknown+N"} {
		if _, _, err := gui.ParseHotkey(bad, gui.DefaultHotkey); err == nil {
			t.Errorf("ParseHotkey(%q) succeeded, want error", bad)
		}
	}
}

func TestHotkeyEventOpensFocusedNewNoteEditor(t *testing.T) {
	c := newServer(t)
	ui, w := openWithSpy(t, c)
	tray := &fakeTray{}
	ui.SetupTray(tray, nil)
	ui.Close()

	ch := make(chan hotkey.Event, 1)
	done := ui.BindHotkey(ch)
	ch <- hotkey.Event{}
	close(ch)
	<-done

	if w.hidden {
		t.Fatal("hotkey should show the hidden window")
	}
	if !ui.Editor.Visible() || w.Canvas().Focused() != ui.Editor {
		t.Fatal("hotkey should open and focus the new-note editor")
	}
}

func TestParseShowHotkeyDefaultsToCtrlAltS(t *testing.T) {
	mods, key, err := gui.ParseHotkey("", gui.DefaultShowHotkey)
	if err != nil {
		t.Fatalf("default show hotkey failed: %v", err)
	}
	if !slices.Equal(mods, []hotkey.Modifier{gui.ModCtrl, gui.ModAlt}) || key != hotkey.KeyS {
		t.Fatalf("default show hotkey = (%v, %v), want Ctrl+Alt+S", mods, key)
	}
	mods, key, err = gui.ParseHotkey("none", gui.DefaultShowHotkey)
	if err != nil || mods != nil || key != 0 {
		t.Fatalf("ParseHotkey(none) = (%v, %v, %v), want disabled", mods, key, err)
	}
}

func TestShowHotkeyShowsHiddenWindowWithoutOpeningANote(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := openWithSpy(t, c)
	tray := &fakeTray{}
	ui.SetupTray(tray, nil)
	ui.OpenNewNote()
	test.Type(ui.Editor, "# Draft")
	ui.Close()
	w.minimized = true

	ch := make(chan hotkey.Event, 1)
	done := ui.BindShowHotkey(ch)
	ch <- hotkey.Event{}
	close(ch)
	<-done

	if w.hidden || w.minimized {
		t.Fatal("show hotkey should show and restore the hidden window")
	}
	if ui.Editor.Text != "# Draft" {
		t.Fatalf("show hotkey changed the editor text to %q", ui.Editor.Text)
	}
	if w.Canvas().Focused() != ui.Editor {
		t.Fatal("show hotkey should keep focus where it was")
	}
	if len(w.Canvas().Overlays().List()) != 0 {
		t.Fatal("show hotkey should not ask any questions")
	}
}

// fakeHotkeyRegistrar stands in for system hotkey registration for the rest
// of the test and records each registered hotkey as "mods key".
func fakeHotkeyRegistrar(t *testing.T) *[]string {
	t.Helper()
	var got []string
	t.Cleanup(gui.SetRegisterHotkeyForTest(func(mods []hotkey.Modifier, key hotkey.Key) (<-chan hotkey.Event, func() error, error) {
		got = append(got, fmt.Sprint(mods, key))
		return make(chan hotkey.Event), func() error { return nil }, nil
	}))
	return &got
}

func TestRegisterHotkeysRegistersNewNoteThenShow(t *testing.T) {
	got := fakeHotkeyRegistrar(t)
	c := newServer(t)
	ui, _ := openWithSpy(t, c)

	unregister := ui.RegisterHotkeys("", "")
	want := []string{
		fmt.Sprint([]hotkey.Modifier{gui.ModCtrl, gui.ModAlt}, hotkey.KeyN),
		fmt.Sprint([]hotkey.Modifier{gui.ModCtrl, gui.ModAlt}, hotkey.KeyS),
	}
	if !slices.Equal(*got, want) || len(unregister) != 2 {
		t.Fatalf("registered %v (%d unregister funcs), want %v (2)", *got, len(unregister), want)
	}
	if ui.Status.Text != "" {
		t.Fatalf("status = %q, want empty", ui.Status.Text)
	}

	*got = nil
	if unregister := ui.RegisterHotkeys("none", "off"); len(*got) != 0 || len(unregister) != 0 {
		t.Fatalf("disabled hotkeys registered %v", *got)
	}
}

func TestShowHotkeySameAsNewNoteHotkeyReportsErrorAndKeepsNewNote(t *testing.T) {
	got := fakeHotkeyRegistrar(t)
	c := newServer(t)
	ui, _ := openWithSpy(t, c)

	unregister := ui.RegisterHotkeys("Ctrl+Alt+N", "alt+CTRL+n")
	if len(*got) != 1 || len(unregister) != 1 {
		t.Fatalf("registered %v, want only the new-note hotkey", *got)
	}
	if !strings.Contains(ui.Status.Text, "same") {
		t.Fatalf("status = %q, want an error about the same keys", ui.Status.Text)
	}
}

func TestShowHotkeyErrorsGoToStatusBar(t *testing.T) {
	defer gui.SetRegisterHotkeyForTest(func(mods []hotkey.Modifier, key hotkey.Key) (<-chan hotkey.Event, func() error, error) {
		if key == hotkey.KeyS {
			return nil, nil, errors.New("taken by another app")
		}
		return make(chan hotkey.Event), func() error { return nil }, nil
	})()
	c := newServer(t)

	ui, _ := openWithSpy(t, c)
	if unregister := ui.RegisterHotkeys("", "Ctrl+Bogus"); len(unregister) != 1 || !strings.Contains(ui.Status.Text, "Bogus") {
		t.Fatalf("bad spec: status = %q, %d registered", ui.Status.Text, len(unregister))
	}

	ui, _ = openWithSpy(t, c)
	if unregister := ui.RegisterHotkeys("", ""); len(unregister) != 1 || !strings.Contains(ui.Status.Text, "taken by another app") {
		t.Fatalf("register failure: status = %q, %d registered", ui.Status.Text, len(unregister))
	}
}

func TestSystemTrayShowsTheAppIcon(t *testing.T) {
	c := newServer(t)
	ui, _ := openWithSpy(t, c)
	icon := fyne.NewStaticResource("Icon.png", []byte("png"))
	withAppIcon(t, icon)

	tray := &fakeTray{}
	ui.SetupTray(tray, nil)

	if tray.icon != icon {
		t.Errorf("tray icon = %v, want the app icon", tray.icon)
	}
}

func TestSystemTrayFallsBackToDocumentIconWithoutAppIcon(t *testing.T) {
	c := newServer(t)
	ui, _ := openWithSpy(t, c)
	if fyne.CurrentApp().Icon() != nil {
		t.Fatal("test app unexpectedly has an icon")
	}

	tray := &fakeTray{}
	ui.SetupTray(tray, nil)

	if tray.icon != theme.DocumentIcon() {
		t.Errorf("tray icon = %v, want the document icon", tray.icon)
	}
}

func TestSystemTrayShowsTheGivenIconOverTheAppIcon(t *testing.T) {
	c := newServer(t)
	ui, _ := openWithSpy(t, c)
	withAppIcon(t, fyne.NewStaticResource("Icon.png", []byte("png")))
	ico := fyne.NewStaticResource("icon.ico", []byte("ico"))

	tray := &fakeTray{}
	ui.SetupTray(tray, ico)

	if tray.icon != ico {
		t.Errorf("tray icon = %v, want the given icon", tray.icon)
	}
}
