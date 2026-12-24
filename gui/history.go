package gui

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
)

// Note history (#277, ADR 7), as in the web app: the open note's kept
// versions, one of them rendered, and Restore. Versions are not in the
// local copy, so all of it needs the server.

// historyDialog is the open history dialog of note id.
type historyDialog struct {
	ui     *UI
	id     int64
	resets int // ui.resets when the dialog opened

	versions []notes.Version // newest first, as on show; never empty
	shown    notes.Version   // the selected one, with its body

	list    *widget.List
	viewer  *Viewer
	scroll  *container.Scroll // scrolls viewer
	restore *widget.Button    // hidden on the current version
	problem *widget.Label     // what went wrong last, if anything
	content *fyne.Container
	d       dialog.Dialog
}

// showHistory opens the history dialog of the open note, on the version
// before the current one, so what changed last shows straight away.
func (ui *UI) showHistory() {
	if !ui.canAutoLink() {
		return
	}
	h := &historyDialog{ui: ui, id: ui.current.ID, resets: ui.resets, viewer: newViewer(ui)}
	h.list = widget.NewList(
		func() int { return len(h.versions) },
		// A row is as wide as this text.
		func() fyne.CanvasObject { return widget.NewLabel("r1000 · Edited via link · Current\n") },
		func(i widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(h.row(i)) })
	h.list.OnSelected = h.choose
	h.scroll = container.NewVScroll(h.viewer)
	h.restore = widget.NewButton("Restore this version", h.askRestore)
	h.problem = widget.NewLabel("")
	h.problem.Wrapping = fyne.TextWrapWord
	split := container.NewHSplit(h.list, h.scroll)
	split.Offset = 0 // the list as narrow as its rows allow
	h.content = container.NewBorder(nil,
		container.NewBorder(nil, nil, nil, container.NewCenter(h.restore), h.problem), nil, nil, split)
	if ui.reportOnline(h.load(0)) {
		return
	}

	h.d = dialog.NewCustom("History of "+h.versions[0].Title, "Close", h.content, ui.w)
	// The Edit menu must not go on acting on the closed dialog's viewer.
	lastFocus := ui.lastFocus
	h.d.SetOnClosed(func() { ui.lastFocus = lastFocus })
	window := ui.w.Canvas().Size()
	h.d.Resize(fyne.NewSize(window.Width*0.9, window.Height*0.9))
	h.d.Show()
	h.list.ScrollToTop() // load selected a row before the list had a height
}

// row is the text of the list's row i: "r4 · Edited · Current" above the
// time.
func (h *historyDialog) row(i int) string {
	v := h.versions[i]
	s := fmt.Sprintf("r%d · %s", v.Revision, notes.ReasonLabel(v.Reason))
	if i == 0 {
		s += " · Current"
	}
	return s + "\n" + historyTime(time.Now(), v.UpdatedAt)
}

// historyTime is at in local time, seen at now: "Dec 24, 14:30", with the
// year when it is not this one.
func historyTime(now, at time.Time) string {
	at = at.Local()
	if at.Year() != now.Local().Year() {
		return at.Format("Jan 2, 2006, 15:04")
	}
	return at.Format("Jan 2, 15:04")
}

// load fetches the versions and shows the one at revision rev, or if it is
// not kept, the one before the current. On an error the dialog stays as it
// was.
func (h *historyDialog) load(rev int64) error {
	ctx, cancel := requestContext()
	defer cancel()
	versions, err := h.ui.c.Versions(ctx, h.id)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return errors.New("the server has no history of this note")
	}
	if !slices.ContainsFunc(versions, func(v notes.Version) bool { return v.Revision == rev }) {
		rev = versions[min(1, len(versions)-1)].Revision
	}
	v, err := h.ui.c.GetVersion(ctx, h.id, rev)
	if err != nil {
		return err
	}
	h.versions = versions
	h.show(*v)
	return nil
}

// choose shows version i of the list, after a click on it.
func (h *historyDialog) choose(i widget.ListItemID) {
	rev := h.versions[i].Revision
	if rev == h.shown.Revision {
		return
	}
	ctx, cancel := requestContext()
	defer cancel()
	v, err := h.ui.c.GetVersion(ctx, h.id, rev)
	if err != nil {
		h.say(h.trouble(err))
		h.selectShown()
		return
	}
	h.say("")
	h.show(*v)
}

// show puts version v on show.
func (h *historyDialog) show(v notes.Version) {
	h.shown = v
	segs, err := renderNote(v.Body, &codeHooks{scrolled: h.scroll.Scrolled})
	if err != nil {
		h.say(renderFailed)
	}
	eachLink(segs, func(l *widget.HyperlinkSegment) {
		_, isNote := notes.LinkTitle(l.URL)
		if isNote || isProjectLink(l.URL) {
			// They would act on the notes as they are now, and a link to
			// a missing note creates it.
			l.OnTapped = func() {}
		}
	})
	h.viewer.Segments = segs
	h.viewer.Refresh()
	h.scroll.ScrollToTop()
	if v.Revision == h.versions[0].Revision {
		h.restore.Hide()
	} else {
		h.restore.Show()
	}
	h.list.Refresh()
	h.selectShown()
	h.content.Refresh()
}

// selectShown marks the version on show in the list.
func (h *historyDialog) selectShown() {
	h.list.Select(slices.IndexFunc(h.versions, func(v notes.Version) bool { return v.Revision == h.shown.Revision }))
}

// say puts msg at the bottom of the dialog.
func (h *historyDialog) say(msg string) {
	h.problem.SetText(msg)
	h.content.Refresh() // makes room for it
}

// trouble says why a request failed, for the dialog, after noting what err
// says about the server (see serverTrouble).
func (h *historyDialog) trouble(err error) string {
	if client.IsNotFound(err) {
		return "That version of the note was not kept."
	}
	return h.ui.serverTrouble(err, "The server is unreachable. The history needs it; try again when it is back.")
}

// askRestore asks before restoring the version on show.
func (h *historyDialog) askRestore() {
	if h.lostNote() {
		return
	}
	d := dialog.NewConfirm("Restore version", h.describe("Restore revision r%d of \"%s\"?"), func(ok bool) {
		if ok {
			h.restoreShown()
		}
	}, h.ui.w)
	d.SetConfirmText("Restore")
	d.SetDismissText("Cancel")
	d.Show()
}

// describe fills in format with the revision on show and the note's title
// as of the list on show.
func (h *historyDialog) describe(format string) string {
	return fmt.Sprintf(format, h.shown.Revision, h.versions[0].Title)
}

// restoreShown makes the version on show the note's text again and opens
// the note. It goes by the newest version in the list, which is what the
// user saw; the open note can be behind the server.
func (h *historyDialog) restoreShown() {
	if h.lostNote() { // a sync may have run while the question was open
		return
	}
	rev := h.shown.Revision
	ctx, cancel := requestContext()
	defer cancel()
	n, err := h.ui.c.Restore(ctx, h.id, rev, h.versions[0].Revision)
	switch {
	case err == nil:
		h.d.Hide()
		h.ui.openFromServer(*n)
		if h.ui.Status.Text == "" { // else the sync's trouble matters more
			h.ui.Status.SetText(h.describe("Restored revision r%d of \"%s\"."))
		}
	case client.IsStale(err):
		msg := "The note was changed elsewhere. Nothing was restored; look at its history again."
		if err := h.load(rev); err != nil {
			msg += " " + h.trouble(err)
		}
		h.say(msg)
	case client.IsTitleTaken(err), client.IsNotFound(err):
		// Or the note is deleted, or the database replaced: a sync tells.
		if syncErr := h.ui.syncNow(); syncErr != nil {
			err = syncErr
		} else if h.lostNote() {
			return
		}
		h.say(h.trouble(err))
	default:
		h.say(h.trouble(err))
	}
}

// lostNote reports whether a sync has closed the note the dialog was opened
// for: it was deleted, or its ID now names a note of another database. It
// then closes the dialog and says so.
func (h *historyDialog) lostNote() bool {
	replaced := h.ui.resets != h.resets
	if !replaced && h.ui.current != nil && h.ui.current.ID == h.id {
		return false
	}
	h.d.Hide()
	msg := "The note was deleted elsewhere."
	if replaced {
		msg = resetNotice
	}
	h.ui.Status.SetText(msg + " Nothing was restored.")
	return true
}
