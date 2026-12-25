package gui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/images"
)

// Adding images to the open note (#279): the Image button, dropped files and
// a paste (paste.go) all go through addImages.

// imageUploadTimeout is how long uploading one image may take.
const imageUploadTimeout = 2 * time.Minute

// pickImageFile shows the Image button's file dialog. Tests swap it.
var pickImageFile = func(w fyne.Window, cb func(fyne.URIReadCloser, error)) {
	d := dialog.NewFileOpen(cb, w)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".png", ".jpg", ".jpeg", ".gif", ".webp"}))
	d.Show()
}

// newImage is an image to add to a note.
type newImage struct {
	alt  string // its description in the note
	read func() ([]byte, error)
}

// imageFile is the file at path as an image to add.
func imageFile(path string) newImage {
	return newImage{alt: altText(filepath.Base(path)), read: func() ([]byte, error) { return readImageFile(path) }}
}

func imageFiles(paths []string) []newImage {
	out := make([]newImage, len(paths))
	for i, p := range paths {
		out[i] = imageFile(p)
	}
	return out
}

// altText is a file's name as an image description, as in the web editor: no
// brackets, backslashes or line breaks, which would end it early, and
// "image" when nothing is left.
func altText(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if strings.ContainsRune("[]\\\r\n", r) {
			return -1
		}
		return r
	}, name))
	if name == "" {
		return "image"
	}
	return name
}

// openRegular opens the file at path, unless it is a folder, a pipe or the
// like. An error leaves out the path, for the status line.
func openRegular(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("it isn't a file")
	}
	var f *os.File
	if err == nil {
		f, err = os.Open(path)
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return f, err
}

func readImageFile(path string) ([]byte, error) {
	f, err := openRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readImage(f)
}

// otherImages are the extensions of common image types that can't be added
// and that http.DetectContentType doesn't know.
var otherImages = []string{".svg", ".heic", ".heif", ".avif", ".tif", ".tiff"}

// looksLikeImage reports whether the file at path holds a picture of any
// type, one that can be added or not, going by its first bytes or its
// extension.
func looksLikeImage(path string) bool {
	if slices.Contains(otherImages, strings.ToLower(filepath.Ext(path))) {
		return true
	}
	f, err := openRegular(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := f.Read(head)
	return strings.HasPrefix(http.DetectContentType(head[:n]), "image/")
}

// askImage asks for an image file and adds it to the note.
func (ui *UI) askImage() {
	pickImageFile(ui.w, func(f fyne.URIReadCloser, err error) {
		ui.w.Canvas().Focus(ui.Editor)
		if ui.report(err) || f == nil {
			return
		}
		path := f.URI().Path()
		f.Close()
		ui.addImages([]newImage{imageFile(path)}, nil)
	})
}

// dropped adds files dropped on the window to the note, at the text cursor.
func (ui *UI) dropped(_ fyne.Position, uris []fyne.URI) {
	if !ui.dialogOpen() && len(uris) > 0 {
		ui.afterPaste(func() { ui.addDropped(uris) })
	}
}

func (ui *UI) addDropped(uris []fyne.URI) {
	if ui.current == nil {
		return
	}
	if !ui.Editor.Visible() {
		ui.Status.SetText("Click Edit to add images to this note.")
		return
	}
	var paths []string
	for _, u := range uris {
		paths = append(paths, u.Path())
	}
	ui.addImages(imageFiles(paths), nil)
}

// imageFailure is an image that could not be added.
type imageFailure struct {
	alt string
	err error
}

// addImages uploads list one at a time behind a dialog, then puts the
// images in place of the editor's selection or at its cursor. Cancel puts
// none in. then, if not nil, runs once the dialog has closed.
func (ui *UI) addImages(list []newImage, then func()) {
	before := ui.Editor.Text
	ctx, cancel := context.WithCancel(context.Background())
	label := widget.NewLabel(uploadingText(list, 0))
	label.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustomWithoutButtons("Add images", label, ui.w)
	closed := false
	finish := func(show func()) {
		if closed {
			return // cancelled
		}
		closed = true
		cancel()
		d.Hide()
		show()
		ui.w.Canvas().Focus(ui.Editor)
		if then != nil {
			then()
		}
	}
	d.SetButtons([]fyne.CanvasObject{widget.NewButton("Cancel", func() { finish(func() {}) })})
	d.Resize(fyne.NewSize(400, d.MinSize().Height))
	d.Show()

	go func() {
		var added []string
		var failed []imageFailure
		for i, img := range list {
			if i > 0 {
				onUI(func() { label.SetText(uploadingText(list, i)) })
			}
			md, err := ui.uploadImage(ctx, img)
			if err == nil {
				added = append(added, md)
				continue
			}
			failed = append(failed, imageFailure{img.alt, err})
			if client.IsUnreachable(err) || client.IsUpgradeRequired(err) || client.IsUnauthorized(err) {
				// The rest would fail the same way.
				for _, rest := range list[i+1:] {
					failed = append(failed, imageFailure{rest.alt, err})
				}
				break
			}
		}
		onUI(func() { finish(func() { ui.showAdded(before, added, failed) }) })
	}()
}

// uploadingText is the dialog's text while image i of list uploads.
func uploadingText(list []newImage, i int) string {
	s := "Uploading " + list[i].alt + "…"
	if len(list) > 1 {
		s += fmt.Sprintf(" %d of %d", i+1, len(list))
	}
	return s
}

// uploadImage checks and uploads img, keeps it in the image cache, and
// returns the Markdown that shows it. It blocks: call it off the UI thread.
func (ui *UI) uploadImage(ctx context.Context, img newImage) (string, error) {
	data, err := img.read()
	if err != nil {
		return "", err
	}
	ready, err := images.Prepare(data)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, imageUploadTimeout)
	defer cancel()
	path, err := ui.c.UploadImage(ctx, img.alt, ready.Data)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return "", errors.New("uploading it took too long")
	}
	if err != nil {
		return "", err
	}
	if !images.IsPath(path) {
		return "", errors.New("the server didn't say where it is")
	}
	ui.images.keep(ready)
	return "![" + img.alt + "](" + path + ")", nil
}

// showAdded puts the uploaded images in the editor, which held before when
// the upload began, and says which failed.
func (ui *UI) showAdded(before string, added []string, failed []imageFailure) {
	status := ui.imageTrouble(failed)
	if len(added) > 0 {
		if !ui.Editor.Visible() || ui.Editor.Text != before {
			// A sync closed the note, or brought a refused edit back.
			status = "The note changed during the upload, so the images weren't added. Add them again."
		} else {
			start, end := ui.Editor.selection()
			ui.Editor.applyEdit(insertImages(before, start, end, added))
		}
	}
	ui.Status.SetText(status)
}

// imageTrouble is serverTrouble for images that failed: it names them and
// says why, "" for none. Those that failed for the same reason share a
// sentence.
func (ui *UI) imageTrouble(failed []imageFailure) string {
	var whys []string
	names := map[string][]string{}
	for _, f := range failed {
		why := strings.TrimSuffix(ui.serverTrouble(f.err, "the server is unreachable. Try again when it is back"), ".")
		if !slices.Contains(whys, why) {
			whys = append(whys, why)
		}
		names[why] = append(names[why], f.alt)
	}
	var out []string
	for _, why := range whys {
		verb := " wasn't added: "
		if len(names[why]) > 1 {
			verb = " weren't added: "
		}
		end := "."
		if strings.HasSuffix(why, "…") { // as in "File > Settings…"
			end = ""
		}
		out = append(out, strings.Join(names[why], ", ")+verb+why+end)
	}
	return strings.Join(out, " ")
}
