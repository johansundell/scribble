package gui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// newRevisionLine returns the muted line above the open note (#283), empty
// and hidden.
func newRevisionLine() *widget.Label {
	l := widget.NewLabel("")
	l.Importance = widget.LowImportance
	l.Wrapping = fyne.TextWrapWord
	l.Hide()
	return l
}

// lineAbove lays out a label that wraps above the rest, which gets the rest
// of the height. An empty line takes no room. One with text keeps its room
// while hidden, so that in edit mode the note stays scrolled to the same
// place for when view mode comes back. A border layout would give the line
// the height it had at its last width.
type lineAbove struct {
	line *widget.Label
	rest fyne.CanvasObject
}

func (p lineAbove) MinSize([]fyne.CanvasObject) fyne.Size {
	size := p.rest.MinSize()
	if p.line.Text != "" {
		line := p.line.MinSize()
		size = fyne.NewSize(max(size.Width, line.Width), size.Height+line.Height)
	}
	return size
}

func (p lineAbove) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	top := float32(0)
	if p.line.Text != "" {
		// How high it is depends on the width it wraps at.
		p.line.Resize(fyne.NewSize(size.Width, p.line.MinSize().Height))
		top = p.line.MinSize().Height
		p.line.Resize(fyne.NewSize(size.Width, top))
	}
	p.rest.Move(fyne.NewPos(0, top))
	p.rest.Resize(fyne.NewSize(size.Width, size.Height-top))
}

// showRevision brings the line above the open note up to date with the
// local copy.
func (ui *UI) showRevision() {
	if ui.Editor.Visible() {
		ui.Revision.Hide() // but keep its room, see lineAbove
		return
	}
	text := ui.revisionText(time.Now())
	roomChanged := (text == "") != (ui.Revision.Text == "")
	ui.Revision.SetText(text)
	if text == "" {
		ui.Revision.Hide()
	} else {
		ui.Revision.Show()
	}
	if roomChanged {
		ui.viewScroll.Refresh()
		// The scroller lays the page out only if its size changed, which
		// a short note's does not. Refreshing the page would drop the
		// viewer's selection.
		ui.page.Layout.Layout(ui.page.Objects, ui.page.Size())
	}
}

// revisionText says which revision the text in view mode is and when it was
// saved, seen at now, all from the local copy. It is "" for text that is not
// what the copy holds: unsaved, or older than a version downloaded while
// the editor was open.
func (ui *UI) revisionText(now time.Time) string {
	if !ui.isSaved() {
		return ""
	}
	id := ui.store.ServerID(ui.current.ID)
	_, queued := ui.store.Pending(id)
	n, ok := ui.store.Get(id)
	if !ok || n.Body != ui.Editor.Text {
		return ""
	}
	var revision string
	switch {
	case id < 0:
		revision = "Waiting to be sent"
	case queued:
		revision = fmt.Sprintf("Revision %d + changes waiting to be sent", n.Revision)
	default:
		revision = fmt.Sprintf("Revision %d", n.Revision)
	}
	return revision + " · Updated " + historyTime(now, n.UpdatedAt)
}
