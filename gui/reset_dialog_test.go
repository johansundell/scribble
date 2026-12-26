package gui_test

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/notes"
)

// A sync that finds the server's database replaced while a dialog about a
// note is open (#311): the note's ID now names another note, which
// confirming the dialog must leave alone.
func TestDialogsChangeNothingAfterAReset(t *testing.T) {
	for _, tc := range []struct {
		name   string
		shared bool // both notes have a view link
		open   func(*gui.UI)
		button string
		want   string
	}{
		{"rename", false, func(ui *gui.UI) { test.Tap(ui.Rename) }, "Rename", "Nothing was renamed."},
		{"delete", false, func(ui *gui.UI) { test.Tap(ui.Delete) }, "Delete", "Nothing was deleted."},
		{"share", false, func(ui *gui.UI) { test.Tap(ui.Share) }, "Create public link", "No link was created."},
		{"revoke", true, func(ui *gui.UI) { test.Tap(ui.Share) }, "Revoke link", "No link was revoked."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newSharingServer(t)
			create(t, c, "# Ideas\nfly")
			fresh := newSharingServer(t)
			create(t, fresh, "# Other\nstuff")
			old, other := byTitle(t, c, "Ideas"), byTitle(t, fresh, "Other")
			if old.ID != other.ID {
				t.Fatalf("IDs %d and %d, want the same", old.ID, other.ID)
			}
			var link notes.Share
			if tc.shared {
				if _, err := c.ShareNote(t.Context(), old.ID, ""); err != nil {
					t.Fatal(err)
				}
				var err error
				if link, err = fresh.ShareNote(t.Context(), other.ID, ""); err != nil {
					t.Fatal(err)
				}
			}
			ui, w := open(t, c)
			ui.List.Select(0)
			tc.open(ui)

			c.BaseURL = fresh.BaseURL
			ui.Sync()
			tapDialogButton(t, w, tc.button)

			assertNoDialog(t, w)
			// byTitle fails if the note was renamed or deleted.
			if got := byTitle(t, fresh, "Other"); got.Revision != other.Revision {
				t.Errorf("the new database's note was changed: %+v", got)
			}
			if got := serverShare(t, fresh, "Other"); got.URL != link.URL {
				t.Errorf("the new database's note has link %q, want %q", got.URL, link.URL)
			}
			if !strings.Contains(ui.Status.Text, "replaced") || !strings.Contains(ui.Status.Text, tc.want) {
				t.Errorf("status says %q, want %q", ui.Status.Text, tc.want)
			}
		})
	}
}
