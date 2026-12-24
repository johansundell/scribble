package gui

import (
	"context"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"golang.design/x/clipboard"
)

// Pasting images into the note editor (#279). Fyne's clipboard holds only
// text, so files and pictures come from a MediaClipboard.

// MediaClipboard reads what is on the clipboard besides text. Its methods
// may block for some seconds.
type MediaClipboard interface {
	// Files is the paths of the files copied in a file manager, if any.
	Files() []string
	// Picture is a copied picture, such as a screenshot, as PNG; nil if
	// there is none.
	Picture() []byte
}

// SystemClipboard is the desktop's clipboard, or nil if it can't be reached.
func SystemClipboard() MediaClipboard {
	if clipboard.Init() != nil {
		return nil
	}
	return systemClipboard{}
}

type systemClipboard struct{}

func (systemClipboard) Files() []string { return readClipboard(time.Second, clipboard.ReadFiles) }

func (systemClipboard) Picture() []byte {
	return readClipboard(5*time.Second, func(ctx context.Context, opts ...clipboard.Option) ([]byte, error) {
		return clipboard.Read(ctx, clipboard.FmtImage, opts...)
	})
}

// readClipboard is what read returns, or nothing if it fails or takes longer
// than limit. On X11 and Wayland the app that made the copy answers, if it
// does, and on Wayland read has no limit of its own.
func readClipboard[T any](limit time.Duration, read func(context.Context, ...clipboard.Option) ([]T, error)) []T {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	done := make(chan []T, 1)
	go func() {
		var out []T
		defer func() {
			// A panic here would take the app down with any unsaved text.
			if recover() != nil {
				out = nil
			}
			done <- out
		}()
		if got, err := read(ctx); err == nil {
			out = got
		}
	}()
	select {
	case out := <-done:
		return out
	case <-ctx.Done():
		return nil
	}
}

// pendingPaste is a paste waiting for the clipboard, and what was typed
// since, to be done after it.
type pendingPaste struct{ held []func() }

// hold keeps do for after the pending paste, and reports whether there is
// one.
func (f *TextField) hold(do func()) bool {
	if f.pending == nil {
		return false
	}
	f.pending.held = append(f.pending.held, do)
	return true
}

// holdTyped is hold for typed input, which a hidden field no longer gets.
func (f *TextField) holdTyped(do func()) bool {
	return f.hold(func() {
		if f.Visible() {
			do()
		}
	})
}

// afterPaste runs do once the note editor has made the paste it is waiting
// for, if any, so that saving or closing the note doesn't lose it. A paste
// that is uploading has its dialog, and do doesn't wait for that.
func (ui *UI) afterPaste(do func()) {
	if ui.dialogOpen() || !ui.Editor.hold(do) {
		do()
	}
}

// paste pastes copied files if any is an image, else text, else a picture.
// The clipboard is read off the UI thread: when the copy was made in this
// app, the UI thread is what answers.
func (f *TextField) paste(clip fyne.Clipboard) {
	text := clip.Content()
	media := f.ui.Media
	p := &pendingPaste{}
	f.pending = p
	go func() {
		var found []newImage
		if files := media.Files(); slices.ContainsFunc(files, looksLikeImage) {
			found = imageFiles(files)
		} else if text == "" {
			if pic := media.Picture(); pic != nil {
				found = []newImage{{alt: altText(""), read: func() ([]byte, error) { return pic, nil }}}
			}
		}
		onUI(func() { f.finishPaste(p, text, found) })
	}()
}

// finishPaste makes paste p, of the images found or else of text, and then
// what was typed since. It does nothing if another text was opened
// meanwhile.
func (f *TextField) finishPaste(p *pendingPaste, text string, found []newImage) {
	if f.pending != p {
		return
	}
	release := func() {
		if f.pending != p {
			return
		}
		f.pending = nil
		for _, do := range p.held {
			do() // held again if one of them is a paste
		}
	}
	switch {
	case len(found) == 0:
		f.pasteText(textClipboard(text))
	case f.Visible() && !f.ui.dialogOpen():
		f.ui.addImages(found, release)
		return
	}
	release()
}

// pasteText pastes clip's text.
func (f *TextField) pasteText(clip fyne.Clipboard) {
	if !f.smartPaste(clip) {
		f.Entry.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clip})
	}
}
