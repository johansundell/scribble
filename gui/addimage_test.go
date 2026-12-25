package gui_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/images"
)

// fakeMedia is a clipboard holding files or a picture.
type fakeMedia struct {
	files []string
	pic   []byte
}

func (m *fakeMedia) Files() []string { return m.files }
func (m *fakeMedia) Picture() []byte { return m.pic }

// adding is a GUI with a note open in edit mode, to add images to.
type adding struct {
	*imageTest
	spy   *spyWindow
	media *fakeMedia
	dir   string
}

// newAdding opens the editor on text, with the cursor at its end.
func newAdding(t *testing.T, text string) *adding {
	t.Helper()
	a := &adding{imageTest: newImageTest(t), media: &fakeMedia{}, dir: t.TempDir()}
	create(t, a.c, "# Ideas\nfly")
	a.ui, a.spy = openWithSpy(t, a.c)
	a.w = a.spy.Window
	a.ui.Media = a.media
	a.ui.List.Select(0)
	test.Tap(a.ui.EditToggle)
	a.ui.Editor.SetText(text)
	a.w.Canvas().Focus(a.ui.Editor)
	a.ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
	return a
}

// file writes a file and returns its path.
func (a *adding) file(name string, data []byte) string {
	a.t.Helper()
	p := filepath.Join(a.dir, name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		a.t.Fatal(err)
	}
	return p
}

func (a *adding) drop(paths ...string) {
	var uris []fyne.URI
	for _, p := range paths {
		uris = append(uris, storage.NewFileURI(p))
	}
	a.spy.drop(fyne.NewPos(1, 1), uris)
}

// paste pastes text as Ctrl+V does, and waits for the clipboard.
func (a *adding) paste(text string) {
	a.t.Helper()
	clip := test.NewClipboard()
	clip.SetContent(text)
	a.ui.Editor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	a.arrive(1)
}

func (a *adding) assertText(want string) {
	a.t.Helper()
	if a.ui.Editor.Text != want {
		a.t.Fatalf("editor holds %q, want %q", a.ui.Editor.Text, want)
	}
}

func (a *adding) assertStatus(want string) {
	a.t.Helper()
	if a.ui.Status.Text != want {
		a.t.Fatalf("status says %q, want %q", a.ui.Status.Text, want)
	}
}

// ref is the Markdown of data added as alt.
func ref(t *testing.T, alt string, data []byte) string {
	t.Helper()
	img, err := images.Prepare(data)
	if err != nil {
		t.Fatal(err)
	}
	return "![" + alt + "](" + img.Path() + ")"
}

func TestImageButtonAddsAnImage(t *testing.T) {
	a := newAdding(t, "see this now")
	data := pngOf(t, picture(50, 40))
	path := a.file("my [best] pic.png", data)
	t.Cleanup(gui.SetPickImageFileForTest(func(cb func(fyne.URIReadCloser, error)) {
		cb(storage.Reader(storage.NewFileURI(path)))
	}))
	for range 4 {
		a.ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	}
	selectBack(a.ui.Editor, 4)
	formatButton(t, a.ui, "image").OnActivated()
	if got := shownText(a.w); !strings.Contains(got, "Uploading my best pic.png…") || strings.Contains(got, "1 of 1") {
		t.Errorf("dialog says %q", got)
	}
	a.assertText("see this now") // no placeholder
	a.arrive(1)
	assertNoDialog(t, a.w)
	want := ref(t, "my best pic.png", data)
	a.assertText("see " + want + " now")
	a.assertStatus("")
	if a.w.Canvas().Focused() != a.ui.Editor {
		t.Error("the editor lost the focus")
	}

	// It shows without a download.
	test.Tap(a.ui.EditToggle)
	a.arrive(1)
	a.assertImages(fyne.NewSize(50, 40))
	if n := a.site.requests(); n != 0 {
		t.Errorf("%d downloads", n)
	}
	test.Tap(a.ui.EditToggle)

	menuItem(t, a.w, "Edit", "Undo").Action()
	a.assertText("see this now")
	menuItem(t, a.w, "Edit", "Redo").Action()
	a.assertText("see " + want + " now")
}

func TestImagePickerCancelled(t *testing.T) {
	a := newAdding(t, "text")
	t.Cleanup(gui.SetPickImageFileForTest(func(cb func(fyne.URIReadCloser, error)) { cb(nil, nil) }))
	formatButton(t, a.ui, "image").OnActivated()
	assertNoDialog(t, a.w)
	a.assertText("text")
}

func TestDroppedImagesGoOnTheirOwnLines(t *testing.T) {
	a := newAdding(t, "beforeafter")
	for range len("after") {
		a.ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	}
	one, two := pngOf(t, picture(1, 1)), pngOf(t, picture(2, 2))
	a.drop(a.file("one.png", one), a.file("two.png", two))
	if got := shownText(a.w); !strings.Contains(got, "Uploading one.png… 1 of 2") {
		t.Errorf("dialog says %q", got)
	}
	a.arrive(1)
	if got := shownText(a.w); !strings.Contains(got, "Uploading two.png… 2 of 2") {
		t.Errorf("dialog says %q", got)
	}
	a.arrive(1)
	a.assertText("before\n" + ref(t, "one.png", one) + "\n" + ref(t, "two.png", two) + "\nafter")
	menuItem(t, a.w, "Edit", "Undo").Action()
	a.assertText("beforeafter")
}

func TestDropOutsideTheEditor(t *testing.T) {
	a := newAdding(t, "# Ideas\nfly")
	path := a.file("one.png", pngOf(t, picture(1, 1)))

	menuItem(t, a.w, "Help", "About Scribble").Action()
	a.drop(path)
	tapDialogButton(t, a.w, "Close")
	assertNoDialog(t, a.w)
	a.assertStatus("")

	test.Tap(a.ui.EditToggle)
	a.drop(path)
	assertNoDialog(t, a.w)
	a.assertStatus("Click Edit to add images to this note.")
	a.assertText("# Ideas\nfly")
}

func TestImagesThatFail(t *testing.T) {
	a := newAdding(t, "note ")
	good := pngOf(t, picture(1, 1))
	a.drop(
		a.file("a.svg", []byte("<svg></svg>")),
		a.file("good.png", good),
		a.file("big.png", append(slices.Clone(good), make([]byte, images.MaxBytes)...)),
		a.file("b.txt", []byte("text")),
		a.dir,
	)
	a.arrive(5)
	a.assertText("note " + ref(t, "good.png", good))
	a.assertStatus("a.svg, b.txt weren't added: " + images.ErrUnsupported.Error() + ". " +
		"big.png wasn't added: " + images.ErrTooLarge.Error() + ". " +
		filepath.Base(a.dir) + " wasn't added: it isn't a file.")

	// All of them: the text and the selection stay.
	a.ui.Editor.SetText("note")
	a.ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
	selectBack(a.ui.Editor, 2)
	a.drop(filepath.Join(a.dir, "b.txt"), filepath.Join(a.dir, "gone.png"))
	a.arrive(2)
	a.assertText("note")
	if got := a.ui.Editor.SelectedText(); got != "te" {
		t.Errorf("selected %q, want te", got)
	}
	if !strings.Contains(a.ui.Status.Text, "gone.png wasn't added: ") || strings.Contains(a.ui.Status.Text, a.dir) {
		t.Errorf("status says %q", a.ui.Status.Text)
	}

	// The next one that works clears the message.
	a.drop(filepath.Join(a.dir, "good.png"))
	a.arrive(1)
	a.assertStatus("")
}

func TestAddingImagesOffline(t *testing.T) {
	a := newAdding(t, "note")
	cb := plug(a.c)
	cb.unplugged.Store(true)
	a.drop(a.file("one.png", pngOf(t, picture(1, 1))), a.file("two.png", pngOf(t, picture(2, 2))))
	a.arrive(1) // it doesn't try the second
	assertNoDialog(t, a.w)
	a.assertText("note")
	a.assertStatus("one.png, two.png weren't added: the server is unreachable. Try again when it is back.")
	if a.ui.ConnLabel.Text != "Offline" {
		t.Errorf("indicator says %q", a.ui.ConnLabel.Text)
	}
}

// gate holds back uploads until open closes, or the request is cancelled.
type gate struct {
	asked, gone chan struct{}
	open        chan struct{}
}

func (g *gate) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path == "/images" {
		g.asked <- struct{}{}
		select {
		case <-g.open:
		case <-r.Context().Done():
			g.gone <- struct{}{}
			return nil, r.Context().Err()
		}
	}
	return http.DefaultTransport.RoundTrip(r)
}

func newGate(c *client.Client) *gate {
	g := &gate{asked: make(chan struct{}, 10), gone: make(chan struct{}, 10), open: make(chan struct{})}
	c.HTTP.Transport = g
	return g
}

func TestCancellingAnUpload(t *testing.T) {
	a := newAdding(t, "say hi")
	selectBack(a.ui.Editor, 2)
	g := newGate(a.c)
	a.drop(a.file("one.png", pngOf(t, picture(1, 1))), a.file("two.png", pngOf(t, picture(2, 2))))
	<-g.asked
	tapDialogButton(t, a.w, "Cancel")
	assertNoDialog(t, a.w)
	<-g.gone
	a.arrive(1) // the upload, which finds it was cancelled
	assertNoDialog(t, a.w)
	a.assertText("say hi")
	a.assertStatus("")
	if got := a.ui.Editor.SelectedText(); got != "hi" {
		t.Errorf("selected %q, want hi", got)
	}
	if len(g.asked) != 0 {
		t.Error("the second image was sent after Cancel")
	}
}

func TestNoteChangedDuringAnUpload(t *testing.T) {
	a := newAdding(t, "note")
	g := newGate(a.c)
	a.drop(a.file("one.png", pngOf(t, picture(1, 1))))
	<-g.asked
	a.ui.Editor.SetText("another")
	close(g.open)
	a.arrive(1)
	a.assertText("another")
	if !strings.Contains(a.ui.Status.Text, "weren't added") {
		t.Errorf("status says %q", a.ui.Status.Text)
	}
}

func TestPasteOrder(t *testing.T) {
	pic := pngOf(t, picture(3, 3))
	for _, c := range []struct {
		name    string
		file    string // copied, "" for none
		text    string
		pic     bool
		want    string // "" for the image
		wantAlt string
	}{
		{name: "an image file before its name", file: "shot.png", text: "shot.png", pic: true, wantAlt: "shot.png"},
		{name: "another file's name", file: "doc.txt", text: "doc.txt", want: "a doc.txt"},
		{name: "cells before their picture", text: "x\ty\n1\t2", pic: true, want: "a \n| x | y |\n| --- | --- |\n| 1 | 2 |"},
		{name: "a screenshot", pic: true, wantAlt: "image"},
		{name: "nothing", want: "a "},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := newAdding(t, "a ")
			switch {
			case strings.HasSuffix(c.file, ".png"):
				a.media.files = []string{a.file(c.file, pic)}
			case c.file != "":
				a.media.files = []string{a.file(c.file, []byte("text"))}
			}
			if c.pic {
				a.media.pic = pic
			}
			a.paste(c.text)
			want := c.want
			if want == "" {
				a.arrive(1)
				want = "a " + ref(t, c.wantAlt, pic)
			}
			a.assertText(want)
		})
	}
}

// Files copied with an image among them go the way of a drop.
func TestPasteFilesWithOneImage(t *testing.T) {
	a := newAdding(t, "")
	pic := pngOf(t, picture(3, 3))
	a.media.files = []string{a.file("doc.txt", []byte("text")), a.file("shot.png", pic)}
	a.paste("")
	a.arrive(2)
	a.assertText(ref(t, "shot.png", pic))
	a.assertStatus("doc.txt wasn't added: " + images.ErrUnsupported.Error() + ".")
}

func TestPasteFromTheMenus(t *testing.T) {
	pic := pngOf(t, picture(3, 3))
	a := newAdding(t, "")
	a.media.pic = pic
	menuItem(t, a.w, "Edit", "Paste").Action()
	a.arrive(2)
	a.assertText(ref(t, "image", pic))

	a.ui.Editor.SetText("")
	test.TapSecondary(a.ui.Editor)
	tapMenuItem(t, a.w, "Paste")
	a.arrive(2)
	a.assertText(ref(t, "image", pic))
}

// Copied images of a type that can't be added are refused, not ignored.
func TestPasteUnsupportedImageFiles(t *testing.T) {
	a := newAdding(t, "a")
	for _, name := range []string{"x.svg", "x.HEIC"} {
		a.media.files = []string{a.file(name, []byte("not a type Go knows"))}
		a.paste(name)
		a.arrive(1)
		a.assertText("a")
		a.assertStatus(name + " wasn't added: " + images.ErrUnsupported.Error() + ".")
	}
}

// Text typed after an image is undone before it.
func TestUndoAfterTypingBehindAnImage(t *testing.T) {
	a := newAdding(t, "see ")
	pic := pngOf(t, picture(3, 3))
	a.media.pic = pic
	a.paste("")
	a.arrive(1)
	test.Type(a.ui.Editor, "abc")
	undo := menuItem(t, a.w, "Edit", "Undo").Action
	undo()
	a.assertText("see " + ref(t, "image", pic))
	undo()
	a.assertText("see ")
}

// Saving, toggling, dropping and leaving the note wait for a paste.
func TestActionsWaitForAPaste(t *testing.T) {
	start := func(t *testing.T) *adding {
		a := newAdding(t, "# Ideas\nfly") // nothing to save yet
		clip := test.NewClipboard()
		clip.SetContent(" high")
		a.ui.Editor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
		return a
	}
	t.Run("save", func(t *testing.T) {
		a := start(t)
		menuItem(t, a.w, "File", "Save").Action()
		a.arrive(1)
		if n := byTitle(t, a.c, "Ideas"); n.Body != "# Ideas\nfly high" {
			t.Errorf("saved %q", n.Body)
		}
	})
	t.Run("view", func(t *testing.T) {
		a := start(t)
		test.Tap(a.ui.EditToggle)
		test.Type(a.ui.Editor, "x") // typed at a hidden editor
		a.arrive(1)
		a.assertText("# Ideas\nfly high")
		if a.ui.Editor.Visible() || !shows(a.ui, "fly high") {
			t.Error("the view doesn't show the paste")
		}
	})
	t.Run("drop", func(t *testing.T) {
		a := start(t)
		pic := pngOf(t, picture(1, 1))
		a.drop(a.file("one.png", pic))
		a.arrive(2)
		a.assertText("# Ideas\nfly high" + ref(t, "one.png", pic))
	})
	t.Run("new note", func(t *testing.T) {
		a := start(t)
		test.Tap(a.ui.NewNote)
		a.arrive(1)
		a.assertText("# Ideas\nfly high")
		tapDialogButton(t, a.w, "Cancel")
	})
	t.Run("shift enter", func(t *testing.T) {
		a := newAdding(t, "- a")
		a.ui.Editor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: test.NewClipboard()})
		a.ui.Editor.KeyDown(shiftKey)
		a.ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
		a.ui.Editor.KeyUp(shiftKey)
		a.arrive(1)
		a.assertText("- a\n")
	})
}

// What is typed while the clipboard is read goes after the paste.
func TestTypingWhileAPasteWaits(t *testing.T) {
	a := newAdding(t, "")
	press := func(text string) {
		clip := test.NewClipboard()
		clip.SetContent(text)
		a.ui.Editor.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	}
	press("one")
	test.Type(a.ui.Editor, " two")
	a.ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	press("three")
	test.Type(a.ui.Editor, " four")
	a.assertText("")
	a.arrive(1)
	a.assertText("one two\n")
	a.arrive(1)
	a.assertText("one two\nthree four")

	// After an image too.
	a.ui.Editor.SetText("")
	a.media.pic = pngOf(t, picture(3, 3))
	press("")
	test.Type(a.ui.Editor, "!")
	a.arrive(2)
	a.assertText(ref(t, "image", a.media.pic) + "!")

	// Another note opened meanwhile gets neither.
	press("lost")
	test.Type(a.ui.Editor, "lost")
	a.ui.Editor.SetText("other")
	a.arrive(1)
	a.assertText("other")
}

func TestImageRefusedWithTheLogin(t *testing.T) {
	a := newAdding(t, "note")
	a.c.SetTokens(client.Tokens{Access: "refused"})
	a.drop(a.file("one.png", pngOf(t, picture(1, 1))))
	a.arrive(1)
	a.assertStatus("one.png wasn't added: The server no longer accepts this login. Log in again in File > Settings…")
}
