package gui

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/gui/emoji"
	"github.com/johansundell/scribble/news"
)

// The news (#377), which the server's instances share (#347): a row at the
// top of the window, and File > News… to set it. It is not in the local
// copy.

// newsNow is the time the age of the news is told by. Swappable for testing.
var newsNow = time.Now

// newNewsRow returns the row with the news, hidden while there is none.
func newNewsRow() *widget.Label {
	l := widget.NewLabel("")
	l.Wrapping = fyne.TextWrapWord
	l.Hide()
	return l
}

// lineAbove lays out a label that wraps above the rest, which gets the
// other room. A border layout would give the label the height it had at its
// last width.
type lineAbove struct {
	line *widget.Label
	rest fyne.CanvasObject
}

func (b lineAbove) MinSize([]fyne.CanvasObject) fyne.Size {
	size := b.rest.MinSize()
	if b.line.Visible() {
		line := b.line.MinSize()
		size = fyne.NewSize(max(size.Width, line.Width), size.Height+line.Height)
	}
	return size
}

func (b lineAbove) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	top := float32(0)
	if b.line.Visible() {
		b.line.Resize(fyne.NewSize(size.Width, b.line.MinSize().Height))
		top = b.line.MinSize().Height // at this width
		b.line.Resize(fyne.NewSize(size.Width, top))
	}
	b.rest.Move(fyne.NewPos(0, top))
	b.rest.Resize(fyne.NewSize(size.Width, size.Height-top))
}

// fetchNews gets the news from the server and shows it, in the background.
// If that fails, or this version is too old for the server, the last news
// stays until it is too old.
func (ui *UI) fetchNews() {
	if ui.outdated.Load() {
		fyne.Do(func() { ui.showNews(ui.news) })
		return
	}
	sets := ui.newsSets.Load()
	ctx, cancel := requestContext()
	defer cancel()
	it, err := ui.c.News(ctx)
	fyne.Do(func() {
		if err != nil || ui.newsSets.Load() != sets {
			// Set here in the meantime: it may be the news from before that.
			ui.showNews(ui.news)
			return
		}
		ui.showNews(it)
	})
}

// showNews makes it the news, nil for none, and shows it unless it is too
// old.
func (ui *UI) showNews(it *news.Item) {
	if it != nil && newsNow().Sub(it.Time) >= news.MaxAge {
		it = nil
	}
	ui.news = it
	text := ""
	if it != nil {
		text = newsLine(it)
	}
	if text == ui.News.Text {
		return
	}
	ui.News.SetText(text)
	if text == "" {
		ui.News.Hide()
	} else {
		ui.News.Show()
	}
	ui.window.Refresh() // lays it out
}

// newsLine is the news with who posted it, if known, and the day, in local
// time.
func newsLine(it *news.Item) string {
	by := it.Time.Local().Format("2 Jan")
	if it.Name != "" {
		by = it.Name + ", " + by
	}
	return it.Text + " · " + by
}

// newsDialog is the open News dialog.
type newsDialog struct {
	problemDialog
	field *widget.Entry
	count *widget.Label
	post  *widget.Button
}

// showNewsDialog opens the News dialog, with the current news selected so
// that typing replaces it.
func (ui *UI) showNewsDialog() {
	ui.showNews(ui.news) // it may have become too old
	n := &newsDialog{problemDialog: newProblemDialog(ui), field: widget.NewEntry(), count: widget.NewLabel("")}
	n.problem.Hide()
	n.post = widget.NewButton("Post", n.send)
	n.post.Importance = widget.HighImportance
	n.field.SetPlaceHolder("What's new?")
	n.field.OnChanged = func(string) { n.update() }
	n.field.OnSubmitted = func(string) {
		if !n.post.Disabled() {
			n.send()
		}
	}
	picker := emoji.NewPicker(func(e string) {
		n.field.TypedShortcut(&fyne.ShortcutPaste{Clipboard: textClipboard(e)})
		ui.w.Canvas().Focus(n.field)
	})
	n.content = container.NewBorder(container.NewBorder(nil, nil, nil, n.count, n.field), nil, nil, nil,
		container.New(lineAbove{n.problem, picker}, n.problem, picker))

	d := dialog.NewCustomWithoutButtons("News", n.content, ui.w)
	n.d = d
	buttons := []fyne.CanvasObject{widget.NewButton("Cancel", d.Hide)}
	if ui.news != nil {
		n.field.SetText(ui.news.Text)
		n.field.TypedShortcut(&fyne.ShortcutSelectAll{})
		buttons = append(buttons, widget.NewButton("Remove", n.remove))
	}
	d.SetButtons(append(buttons, n.post))
	n.update()
	window := ui.w.Canvas().Size()
	d.Resize(fyne.NewSize(min(560, window.Width*0.9), window.Height*0.9))
	d.Show()
	ui.w.Canvas().Focus(n.field)
}

// update counts the characters, as the server does, and turns Post on or
// off.
func (n *newsDialog) update() {
	used := utf8.RuneCountInString(strings.TrimSpace(n.field.Text))
	n.count.Importance = widget.MediumImportance
	if used > news.MaxLength {
		n.count.Importance = widget.DangerImportance
	}
	n.count.SetText(fmt.Sprintf("%d / %d", used, news.MaxLength))
	if used == 0 || used > news.MaxLength {
		n.post.Disable()
	} else {
		n.post.Enable()
	}
}

// send posts the text.
func (n *newsDialog) send() {
	ctx, cancel := requestContext()
	defer cancel()
	it, err := n.ui.c.SetNews(ctx, n.field.Text)
	n.done(it, err)
}

// remove removes the news.
func (n *newsDialog) remove() {
	ctx, cancel := requestContext()
	defer cancel()
	n.done(nil, n.ui.c.ClearNews(ctx))
}

// done closes the dialog and shows the news it set, nil for none, or says
// why that failed.
func (n *newsDialog) done(it *news.Item, err error) {
	n.ui.newsSets.Add(1)
	if err != nil {
		n.say(n.trouble(err))
		return
	}
	n.d.Hide()
	n.ui.showNews(it)
}

// trouble says why a request failed, for the dialog, after noting what err
// says about the server (see serverTrouble).
func (n *newsDialog) trouble(err error) string {
	var e *client.Error
	if errors.As(err, &e) && (e.Status == http.StatusBadRequest || e.Status == http.StatusNotImplemented) {
		return e.Message // the server's own words: a refused text, or no news there
	}
	return n.ui.serverTrouble(err, "The server is unreachable. Setting the news needs it; try again when it is back.")
}
