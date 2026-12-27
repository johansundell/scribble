package offline_test

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/johansundell/scribble/client"
	"github.com/johansundell/scribble/notes"
	"github.com/johansundell/scribble/offline"
)

// share gives note id a view link that never expires, or an edit link for a
// day, on the server.
func share(t *testing.T, c *client.Client, id int64, edit bool) {
	t.Helper()
	var err error
	if edit {
		_, err = c.ShareEditNote(context.Background(), id, "1d", "")
	} else {
		_, err = c.ShareNote(context.Background(), id, "never", "")
	}
	if err != nil {
		t.Fatal(err)
	}
}

func assertMarks(t *testing.T, s *offline.Store, id int64, view, edit bool) {
	t.Helper()
	if m := s.ShareMarks(id); m.View != view || m.Edit != edit {
		t.Fatalf("marks of note %d: view %v, edit %v; want %v, %v", id, m.View, m.Edit, view, edit)
	}
}

// Every sync replaces the marks, though sharing changes no note, and they
// are there after a restart without the server.
func TestShareMarksFollowTheServerAndAreSaved(t *testing.T) {
	ctx := context.Background()
	c, net := newServer(t)
	g, i := create(t, c, "# Groceries"), create(t, c, "# Ideas")
	path := filepath.Join(t.TempDir(), "cache.json")
	s := open(t, path)
	syncNow(t, s, c)
	assertMarks(t, s, g.ID, false, false)

	share(t, c, g.ID, false)
	share(t, c, i.ID, false)
	share(t, c, i.ID, true)
	syncNow(t, s, c)
	assertMarks(t, s, g.ID, true, false)
	assertMarks(t, s, i.ID, true, true)

	net.down.Store(true)
	s.Close()
	s = open(t, path)
	assertMarks(t, s, g.ID, true, false)
	assertMarks(t, s, i.ID, true, true)
	if exp := s.ShareMarks(i.ID).EditExpiresAt; exp == nil || time.Until(*exp).Round(time.Minute) != 24*time.Hour {
		t.Errorf("the edit link's saved expiry is %v, want in a day", exp)
	}
	if _, err := s.Sync(ctx, c); err == nil {
		t.Fatal("sync while offline did not fail")
	}
	assertMarks(t, s, g.ID, true, false)

	net.down.Store(false)
	if err := c.UnshareNote(ctx, g.ID); err != nil {
		t.Fatal(err)
	}
	if err := c.UnshareNote(ctx, i.ID); err != nil {
		t.Fatal(err)
	}
	syncNow(t, s, c)
	assertMarks(t, s, g.ID, false, false)
	assertMarks(t, s, i.ID, false, true)
}

// An expired link has no mark, with no sync needed.
func TestShareMarksDropOnExpiry(t *testing.T) {
	s := open(t, "")
	past, later := time.Now().Add(-time.Second), time.Now().Add(time.Hour)
	if err := s.SetShareMarks(notes.ShareMarks{ID: 1, View: true, ViewExpiresAt: &past, Edit: true, EditExpiresAt: &later}); err != nil {
		t.Fatal(err)
	}
	assertMarks(t, s, 1, false, true)
	if err := s.SetShareMarks(notes.ShareMarks{ID: 1, View: true, ViewExpiresAt: &later, Edit: true, EditExpiresAt: &past}); err != nil {
		t.Fatal(err)
	}
	assertMarks(t, s, 1, true, false)
}

// A share or a revoke made while a sync is under way is not undone by the
// answer the server gave the sync before it; the sync after it decides.
func TestShareMarksSetDuringASyncSurviveIt(t *testing.T) {
	c, net := newServer(t)
	g, i := create(t, c, "# Groceries"), create(t, c, "# Ideas")
	other := create(t, c, "# Other")
	share(t, c, g.ID, false)
	path := filepath.Join(t.TempDir(), "cache.json")
	s := open(t, path)
	syncNow(t, s, c)
	share(t, c, other.ID, false)

	// The server never hears of these two, so its answer is the older one.
	net.onRequest = func(r *http.Request) {
		if r.URL.Path != "/changes" {
			return
		}
		if err := s.SetShareMarks(notes.ShareMarks{ID: g.ID}); err != nil {
			t.Error(err)
		}
		if err := s.SetShareMarks(notes.ShareMarks{ID: i.ID, Edit: true}); err != nil {
			t.Error(err)
		}
	}
	syncNow(t, s, c)
	assertMarks(t, s, g.ID, false, false)
	assertMarks(t, s, i.ID, false, true)
	assertMarks(t, s, other.ID, true, false) // the rest of the answer counts

	net.onRequest = nil
	syncNow(t, s, c)
	assertMarks(t, s, g.ID, true, false)
	assertMarks(t, s, i.ID, false, false)
}

func TestDeletingANoteRemovesItsShareMarks(t *testing.T) {
	ctx := context.Background()
	c, net := newServer(t)
	g, i := create(t, c, "# Groceries"), create(t, c, "# Ideas")
	share(t, c, g.ID, false)
	share(t, c, i.ID, true)
	s := open(t, "")
	syncNow(t, s, c)

	// Deleted here, also with a sync under way that still has it shared.
	net.onRequest = func(r *http.Request) {
		if r.URL.Path == "/changes" {
			if err := s.Remove(g.ID); err != nil {
				t.Error(err)
			}
		}
	}
	syncNow(t, s, c)
	net.onRequest = nil
	assertMarks(t, s, g.ID, false, false)

	// Deleted elsewhere, even with its marks set during the sync.
	if err := c.Delete(ctx, i.ID); err != nil {
		t.Fatal(err)
	}
	net.onRequest = func(r *http.Request) {
		if err := s.SetShareMarks(notes.ShareMarks{ID: i.ID, View: true}); err != nil {
			t.Error(err)
		}
	}
	syncNow(t, s, c)
	assertMarks(t, s, i.ID, false, false)
}

// A replaced database's marks are not carried over to the new one's notes,
// which reuse the IDs.
func TestShareMarksAreReplacedAfterAReset(t *testing.T) {
	c, _, reset := newResettableServer(t)
	g, i := create(t, c, "# Groceries"), create(t, c, "# Ideas")
	share(t, c, g.ID, false)
	s := open(t, filepath.Join(t.TempDir(), "cache.json"))
	syncNow(t, s, c)
	assertMarks(t, s, g.ID, true, false)

	reset()
	create(t, c, "# New one")
	create(t, c, "# New two")
	share(t, c, i.ID, true)
	if r := syncNow(t, s, c); !r.Reset {
		t.Fatal("no reset")
	}
	assertMarks(t, s, g.ID, false, false)
	assertMarks(t, s, i.ID, false, true)
}
