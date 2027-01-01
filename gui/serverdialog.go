package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// serverDialog is what the dialogs that need the server share (#368):
// History, Share, Deleted notes and News embed it.
type serverDialog struct {
	ui     *UI
	resets int // ui.resets when the dialog opened
	d      dialog.Dialog
}

// newServerDialog is a serverDialog opened now. The caller makes d.
func newServerDialog(ui *UI) serverDialog {
	return serverDialog{ui: ui, resets: ui.resets}
}

// closeIfReset closes the dialog if the server's database was replaced since
// it opened, and says so with outcome (see refuseAfterReset). It reports whether
// it did.
func (s *serverDialog) closeIfReset(outcome string) bool {
	if !s.ui.refuseAfterReset(s.resets, outcome) {
		return false
	}
	s.d.Hide()
	return true
}

// problemDialog is a serverDialog that says what went wrong, at its bottom
// or, in News, below the text field.
type problemDialog struct {
	serverDialog
	problem *widget.Label // what went wrong last, if anything
	content *fyne.Container
}

// newProblemDialog is a problemDialog opened now, with an empty problem. The
// caller makes content, with problem in it, and d.
func newProblemDialog(ui *UI) problemDialog {
	problem := widget.NewLabel("")
	problem.Wrapping = fyne.TextWrapWord
	return problemDialog{serverDialog: newServerDialog(ui), problem: problem}
}

// say shows msg in the dialog.
func (p *problemDialog) say(msg string) {
	p.problem.SetText(msg)
	p.problem.Show()    // Deleted notes and News hide it until there is something to say
	p.content.Refresh() // makes room for it
}
