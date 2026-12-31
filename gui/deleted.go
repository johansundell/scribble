package gui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
)

// File > Deleted notes… (#346), as the web app's page: the deleted notes,
// each with Undelete. They are not in the local copy, so all of it needs
// the server.

// deletedDialog is the open Deleted notes dialog.
type deletedDialog struct {
	ui     *UI
	resets int // ui.resets when the dialog opened

	deleted []notes.DeletedNote // most recently deleted first

	list    *widget.List
	none    *widget.Label // shown instead of list when it is empty
	problem *widget.Label // what went wrong last, if anything
	content *fyne.Container
	d       dialog.Dialog
}

// canUndelete reports whether deleted notes can be listed and undeleted
// now: the server is reachable and takes this version, and there is no
// unsaved text that opening the undeleted note would lose.
func (ui *UI) canUndelete() bool {
	return !ui.outdated.Load() && !ui.offline && !ui.hasUnsavedChanges()
}

// showDeleted opens the Deleted notes dialog.
func (ui *UI) showDeleted() {
	if !ui.canUndelete() {
		return
	}
	d := &deletedDialog{ui: ui, resets: ui.resets}
	d.list = widget.NewList(func() int { return len(d.deleted) }, newDeletedRow, d.updateRow)
	d.list.OnSelected = func(i widget.ListItemID) { d.list.Unselect(i) } // only the buttons act
	d.none = widget.NewLabel("No deleted notes.")
	d.problem = widget.NewLabel("")
	d.problem.Wrapping = fyne.TextWrapWord
	d.problem.Hide()
	d.content = container.NewBorder(nil, d.problem, nil, nil, d.list, d.none)
	if ui.reportOnline(d.load()) {
		return
	}
	d.d = dialog.NewCustom("Deleted notes", "Close", d.content, ui.w)
	window := ui.w.Canvas().Size()
	d.d.Resize(fyne.NewSize(min(560, window.Width*0.9), window.Height*0.8))
	d.d.Show()
}

// newDeletedRow is an empty row of the list.
func newDeletedRow() fyne.CanvasObject {
	text := widget.NewLabel("\n") // as high as the title above the time
	text.Truncation = fyne.TextTruncateEllipsis
	return container.NewBorder(nil, nil, nil, container.NewCenter(widget.NewButton("Undelete", nil)), text)
}

// updateRow makes o the list's row i.
func (d *deletedDialog) updateRow(i widget.ListItemID, o fyne.CanvasObject) {
	n := d.deleted[i]
	row := o.(*fyne.Container).Objects // the text, then the centred button
	row[0].(*widget.Label).SetText(n.Title + "\n" + historyTime(time.Now(), n.DeletedAt))
	row[1].(*fyne.Container).Objects[0].(*widget.Button).OnTapped = func() { d.undelete(n) }
}

// load fetches the deleted notes and lists them. On an error the list stays
// as it was.
func (d *deletedDialog) load() error {
	ctx, cancel := requestContext()
	defer cancel()
	deleted, err := d.ui.c.Deleted(ctx)
	if err != nil {
		return err
	}
	d.deleted = deleted
	if len(deleted) == 0 {
		d.list.Hide()
		d.none.Show()
	} else {
		d.none.Hide()
		d.list.Show()
	}
	d.list.Refresh()
	return nil
}

// undelete brings note n back and opens it.
func (d *deletedDialog) undelete(n notes.DeletedNote) {
	if d.closeIfReset() {
		return
	}
	if d.ui.hasUnsavedChanges() {
		// A sync has put a refused edit back in the editor since the
		// dialog opened.
		d.say("The open note has unsaved text. Close this and sort that out first.")
		return
	}
	ctx, cancel := requestContext()
	defer cancel()
	back, err := d.ui.c.Undelete(ctx, n.ID)
	switch {
	case err == nil:
		d.d.Hide()
		// With the note left open, the sync could put a refused edit of it
		// in the editor, for the undeleted note to replace.
		d.ui.closeNote()
		d.ui.openFromServer(*back)
		if d.ui.Status.Text != "" {
			return // the sync's trouble matters more
		}
		msg := fmt.Sprintf("Undeleted \"%s\"", n.Title)
		if back.Title != n.Title {
			msg += fmt.Sprintf(" (now titled \"%s\")", back.Title)
		}
		d.ui.Status.SetText(msg + ".")
	case client.IsNotFound(err):
		// Or the database was replaced: a sync tells.
		d.ui.Sync()
		if d.closeIfReset() {
			return
		}
		msg := "That note is no longer deleted."
		if err := d.load(); err != nil {
			msg += " " + d.trouble(err)
		}
		d.say(msg)
	default:
		d.say(d.trouble(err))
	}
}

// say puts msg at the bottom of the dialog.
func (d *deletedDialog) say(msg string) {
	d.problem.SetText(msg)
	d.problem.Show()
	d.content.Refresh() // makes room for it
}

// trouble says why a request failed, for the dialog, after noting what err
// says about the server (see serverTrouble).
func (d *deletedDialog) trouble(err error) string {
	return d.ui.serverTrouble(err, "The server is unreachable. Undeleting a note needs it; try again when it is back.")
}

// closeIfReset closes the dialog if the server's database was replaced since
// it opened, and says so (see refuseAfterReset). It reports whether it did.
func (d *deletedDialog) closeIfReset() bool {
	if !d.ui.refuseAfterReset(d.resets, "Nothing was undeleted.") {
		return false
	}
	d.d.Hide()
	return true
}
