package gui_test

import (
	"context"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
)

// The list marks shared notes as the web app's does, before the pin, and
// still does when it starts without the server (#282).
func TestListMarksSharedNotes(t *testing.T) {
	ctx := context.Background()
	c := newSharingServer(t)
	cb := plug(c)
	for _, title := range []string{"Private", "Viewed", "Edited", "Everything"} {
		create(t, c, "# "+title)
	}
	id := func(title string) int64 { return byTitle(t, c, title).ID }
	for _, title := range []string{"Viewed", "Everything"} {
		if _, err := c.ShareNote(ctx, id(title), "never", ""); err != nil {
			t.Fatal(err)
		}
	}
	for _, title := range []string{"Edited", "Everything"} {
		if _, err := c.ShareEditNote(ctx, id(title), "1d", ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Pin(ctx, id("Everything"), true); err != nil {
		t.Fatal(err)
	}
	want := []string{"🔗 ✏️ 📌 Everything", "✏️ Edited", "🔗 Viewed", "Private"}

	path := filepath.Join(t.TempDir(), "cache.json")
	first, _ := openCached(t, c, path)
	assertTitles(t, first, want...)
	first.CloseStore()

	cb.unplugged.Store(true)
	ui, _ := openCached(t, c, path)
	assertTitles(t, ui, want...)

	// Revoked elsewhere: the next sync takes the mark away.
	cb.unplugged.Store(false)
	if err := c.UnshareNote(ctx, id("Viewed")); err != nil {
		t.Fatal(err)
	}
	ui.Sync()
	assertTitles(t, ui, "🔗 ✏️ 📌 Everything", "✏️ Edited", "Viewed", "Private")
}

// Making or revoking a link in the Share dialog changes the mark at once,
// with no sync.
func TestShareDialogChangesTheMarksAtOnce(t *testing.T) {
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)
	assertTitles(t, ui, "Ideas")

	test.Tap(ui.Share)
	tapDialogButton(t, w, "Create public link")
	assertTitles(t, ui, "🔗 Ideas")
	selectTab(t, w, "Edit link")
	tapDialogButton(t, w, "Create edit link")
	assertTitles(t, ui, "🔗 ✏️ Ideas")

	selectTab(t, w, "View link")
	tapDialogButton(t, w, "Revoke link")
	assertTitles(t, ui, "✏️ Ideas")
	selectTab(t, w, "Edit link")
	tapDialogButton(t, w, "Revoke link")
	assertTitles(t, ui, "Ideas")
}

// Revoking one link leaves the other's mark as the last sync had it, not as
// it was when the dialog opened.
func TestRevokeLeavesTheOtherLinksMark(t *testing.T) {
	ctx := context.Background()
	c := newSharingServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.Share)
	tapDialogButton(t, w, "Create public link")
	selectTab(t, w, "Edit link")
	tapDialogButton(t, w, "Create edit link")

	// Revoked in the web app while the dialog is open.
	if err := c.UnshareEditNote(ctx, byTitle(t, c, "Ideas").ID); err != nil {
		t.Fatal(err)
	}
	ui.Sync()
	assertTitles(t, ui, "🔗 Ideas")

	selectTab(t, w, "View link")
	tapDialogButton(t, w, "Revoke link")
	assertTitles(t, ui, "Ideas")
}

// A failed revoke leaves the mark: the link still works.
func TestFailedRevokeKeepsTheMark(t *testing.T) {
	c := newSharingServer(t)
	cb := plug(c)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	ui.List.Select(0)
	test.Tap(ui.Share)
	tapDialogButton(t, w, "Create public link")

	cb.unplugged.Store(true)
	tapDialogButton(t, w, "Revoke link")
	assertTitles(t, ui, "🔗 Ideas")
}
