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

// showRevision brings the line above the open note up to date with the
// local copy.
func (ui *UI) showRevision() {
	text := ui.revisionText(time.Now())
	ui.Revision.SetText(text)
	if show := text != ""; show != ui.Revision.Visible() {
		if show {
			ui.Revision.Show()
		} else {
			ui.Revision.Hide()
		}
		ui.viewScroll.Refresh() // makes room for it, or takes it back
	}
}

// revisionText says which revision the text in view mode is and when it was
// saved, seen at now, all from the local copy. It is "" in edit mode and
// for text that is not what the copy holds: unsaved, or older than a
// version downloaded while the editor was open.
func (ui *UI) revisionText(now time.Time) string {
	if !ui.isSaved() || ui.Editor.Visible() {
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
