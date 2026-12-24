package gui

import (
	"fmt"

	"github.com/johansundell/scribble/client"
)

// Auto-link (#241) turns bare mentions of other notes' titles in the open
// note into [[links]], on the server and without asking first, as the web
// app does. The new version is labelled "Auto-linked" in the note's
// history, which is the undo.

// canAutoLink reports whether the open note can be auto-linked now: the
// server has the text on screen, and is reachable. History goes by the same
// rule.
func (ui *UI) canAutoLink() bool { return ui.canRewrite() && !ui.offline }

// autoLink links the mentions in the open note and shows the result in
// view mode, also when there was nothing to link.
func (ui *UI) autoLink() {
	if !ui.canAutoLink() {
		return
	}
	id, base := ui.current.ID, ui.current.Revision
	if n, ok := ui.store.Get(id); ok && n.Body == ui.current.Body {
		// The editor keeps the revision an edit started from, which our
		// own save, sent later by a sync, has moved past.
		base = n.Revision
	}
	ctx, cancel := requestContext()
	defer cancel()
	n, linked, err := ui.c.AutoLink(ctx, id, base)
	if client.IsStale(err) || client.IsNotFound(err) {
		ui.autoLinkRefused(id)
		return
	}
	if ui.reportOnline(err) {
		return
	}
	ui.openFromServer(*n)
	if ui.Status.Text != "" {
		return // the sync's trouble matters more
	}
	if linked == 0 {
		ui.Status.SetText(fmt.Sprintf("No mentions to link in \"%s\".", n.Title))
		return
	}
	ui.Status.SetText(fmt.Sprintf("Linked %d mention(s) in \"%s\".", linked, n.Title))
}

// autoLinkRefused syncs after the server refused to auto-link note id,
// which was changed or deleted elsewhere, and opens the latest version. If
// the sync fails, the open note stays as it is.
func (ui *UI) autoLinkRefused(id int64) {
	ui.Status.SetText("")
	if ui.syncNow() != nil {
		return
	}
	if ui.current == nil {
		if ui.Status.Text != resetNotice {
			ui.Status.SetText("The note was deleted elsewhere. Nothing was linked.")
		}
		return
	}
	// The sync leaves a note in edit mode on its old revision, which would
	// make every retry stale too.
	if n, ok := ui.store.Get(id); ok {
		ui.open(n)
	}
	ui.Status.SetText("The note was changed elsewhere. Nothing was linked; try Auto-link again.")
}
