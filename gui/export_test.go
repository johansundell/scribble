package gui

import (
	"image/color"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/alecthomas/chroma/v2"
	"github.com/johansundell/scribble/offline"
	"golang.design/x/hotkey"
)

// SetParseMarkdownForTest swaps the markdown parser for testing panic recovery.
func SetParseMarkdownForTest(fn func(string) *widget.RichText) func() {
	old := parseMarkdown
	parseMarkdown = fn
	return func() { parseMarkdown = old }
}

// PendingForTest is the queued edit of note id in ui's local copy.
func PendingForTest(ui *UI, id int64) (offline.Edit, bool) { return ui.store.Pending(id) }

// QueueForTest queues an edit of note id in ui's local copy, unsent.
func QueueForTest(ui *UI, id int64, body string, base int64) error {
	_, err := ui.store.Queue(id, body, base)
	return err
}

// SetOpenURLForTest swaps how links are opened.
func SetOpenURLForTest(fn func(*url.URL) error) func() {
	old := openURL
	openURL = fn
	return func() { openURL = old }
}

// AboutTextForTest is the text of the labels and links in Help > About.
func AboutTextForTest(ui *UI) string {
	var out []string
	for _, o := range ui.aboutContent().Objects {
		switch o := o.(type) {
		case *widget.Label:
			out = append(out, o.Text)
		case *widget.Hyperlink:
			out = append(out, o.Text)
		}
	}
	return strings.Join(out, "\n")
}

// SetFilePickersForTest swaps the native save and open file dialogs.
func SetFilePickersForTest(save func(name string, cb func(fyne.URIWriteCloser, error)), open func(cb func(fyne.URIReadCloser, error))) func() {
	oldSave, oldOpen := pickSaveFile, pickOpenFile
	pickSaveFile = func(_ fyne.Window, name string, cb func(fyne.URIWriteCloser, error)) { save(name, cb) }
	pickOpenFile = func(_ fyne.Window, cb func(fyne.URIReadCloser, error)) { open(cb) }
	return func() { pickSaveFile, pickOpenFile = oldSave, oldOpen }
}

// SetRegisterHotkeyForTest swaps how global hotkeys are registered with the
// system, so tests never grab real desktop shortcuts.
func SetRegisterHotkeyForTest(fn func([]hotkey.Modifier, hotkey.Key) (<-chan hotkey.Event, func() error, error)) func() {
	old := registerHotkey
	registerHotkey = fn
	return func() { registerHotkey = old }
}

// CodeColorForTest is the colour of code tokens of type tt in GitHub Dark,
// or GitHub Light if not dark; false if they keep the text colour.
func CodeColorForTest(tt chroma.TokenType, dark bool) (color.Color, bool) {
	fg, _ := codeColors(tt, dark, test.Theme(), fyne.CurrentApp().Settings().ThemeVariant())
	return fg, fg != nil
}

// ShareExpiryTextForTest is the Share dialog's expiry line for a link that
// expires at exp (nil: never), seen at now.
func ShareExpiryTextForTest(now time.Time, exp *time.Time) string { return shareExpiryText(now, exp) }

// HistoryTimeForTest is the history dialog's time of a version from at, seen
// at now.
func HistoryTimeForTest(now, at time.Time) string { return historyTime(now, at) }

// SetOnUIForTest swaps how a loaded image gets to the UI thread. The test
// driver would run it in the goroutine that loaded it.
func SetOnUIForTest(fn func(func())) func() {
	old := onUI
	onUI = fn
	return func() { onUI = old }
}

// SetImageCacheForTest swaps where uploaded images are kept on disk and how
// many bytes of them.
func SetImageCacheForTest(dir string, limit int64) func() {
	oldDir, oldLimit := imageCacheDir, imageDiskLimit
	imageCacheDir, imageDiskLimit = func() (string, error) { return dir, nil }, limit
	return func() { imageCacheDir, imageDiskLimit = oldDir, oldLimit }
}

// SetImageTimeoutForTest swaps how long downloading an image may take.
func SetImageTimeoutForTest(d time.Duration) func() {
	old := imageTimeout
	imageTimeout = d
	return func() { imageTimeout = old }
}

// SetAfterFuncForTest swaps how the code blocks' Copy buttons wait to say
// Copy again.
func SetAfterFuncForTest(fn func(time.Duration, func()) func() bool) func() {
	old := afterFunc
	afterFunc = fn
	return func() { afterFunc = old }
}

// SetPickImageFileForTest swaps the Image button's file dialog.
func SetPickImageFileForTest(fn func(cb func(fyne.URIReadCloser, error))) func() {
	old := pickImageFile
	pickImageFile = func(_ fyne.Window, cb func(fyne.URIReadCloser, error)) { fn(cb) }
	return func() { pickImageFile = old }
}
