package gui

import (
	"image/color"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/alecthomas/chroma/v2"
	"github.com/johansundell/scribble/news"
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

// SyncInBackgroundForTest does one round of the background sync, with the
// news, and returns when it is done.
func SyncInBackgroundForTest(ui *UI) {
	ui.syncInBackground()
	ui.fetchNews()
}

// NewsLineForTest is the text of the news row for it.
func NewsLineForTest(it *news.Item) string { return newsLine(it) }

// SetNewsNowForTest swaps the clock that tells how old the news is.
func SetNewsNowForTest(fn func() time.Time) func() {
	old := newsNow
	newsNow = fn
	return func() { newsNow = old }
}

// SetOpenURLForTest swaps how links are opened.
func SetOpenURLForTest(fn func(*url.URL) error) func() {
	old := openURL
	openURL = fn
	return func() { openURL = old }
}

// ShortcutTextForTest is the keys of s as Help > Keyboard shortcuts shows them.
func ShortcutTextForTest(s fyne.Shortcut) string { return shortcutText(s) }

// KeysTextForTest is key with the modifiers mod in words, as on goos.
func KeysTextForTest(mod fyne.KeyModifier, key, goos string) string { return keysText(mod, key, goos) }

// HotkeyTextForTest is the keys of a global hotkey's spec in words.
func HotkeyTextForTest(spec string) string { return hotkeyText(spec) }

// FormatKeysForTest is the formatting shortcuts.
func FormatKeysForTest() []desktop.CustomShortcut { return slices.Collect(maps.Keys(formatKeys)) }

// AboutTextForTest is the text of the labels and links in Help > About.
func AboutTextForTest(ui *UI) string {
	var out []string
	for _, o := range ui.aboutContent(nil).Objects {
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

// CodeColorsForTest are the text and background colours of code tokens of
// type tt in theme th; false if they keep the text colour.
func CodeColorsForTest(tt chroma.TokenType, th fyne.Theme, dark bool) (fg, bg color.Color, ok bool) {
	fg, bg = codeColors(tt, dark, th, 0)
	return fg, bg, fg != nil
}

// LookForTest is the Fyne theme of ap.
func LookForTest(ap Appearance) fyne.Theme { return newLook(ap) }

// EditorStyleForTest is the text style of the Markdown editor.
func EditorStyleForTest() fyne.TextStyle { return editorStyle }

// StyleCardForTest is a card in the Appearance dialog.
type StyleCardForTest struct {
	fyne.Widget
	ID                string
	Current, Disabled bool
}

// StyleCardsForTest are the cards among objs, in order.
func StyleCardsForTest(objs []fyne.CanvasObject) []StyleCardForTest {
	var out []StyleCardForTest
	for _, o := range objs {
		if c, ok := o.(*styleCard); ok {
			out = append(out, StyleCardForTest{c, c.style.ID, c.current(), c.Disabled()})
		}
	}
	return out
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
