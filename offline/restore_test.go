package offline_test

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/johansundell/scribble/backup"
)

// unpack writes the database in a backup archive to a new file, as the
// README's restore steps do, and returns its path.
func unpack(t *testing.T, archive string) string {
	t.Helper()
	f, err := os.Open(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	db, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "restored.db")
	if err := os.WriteFile(file, db, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// Restoring a backup takes the note IDs and the seq counter back, so a new
// note can get the ID of one the copy already has (#311). The copy must
// show the new note, not the old one.
func TestSyncAfterARestoreDropsTheNotesItRemoved(t *testing.T) {
	live := filepath.Join(t.TempDir(), "live.db")
	c, _, serve := newServerOn(t, live)
	create(t, c, "# Kept")
	archive, err := backup.Run(t.Context(), backup.Options{DBPath: live, Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	old := create(t, c, "# Old one")
	create(t, c, "# Old two")
	s := open(t, filepath.Join(t.TempDir(), "cache.json"))
	syncNow(t, s, c)
	assertTitles(t, s.List("", ""), "Old two", "Old one", "Kept")

	serve(unpack(t, archive))
	fresh := create(t, c, "# New")
	if fresh.ID != old.ID {
		t.Fatalf("the new note has ID %d, want %d reused", fresh.ID, old.ID)
	}
	r := syncNow(t, s, c)

	assertTitles(t, s.List("", ""), "New", "Kept")
	if n, _ := s.Get(fresh.ID); n.Title != "New" {
		t.Errorf("ID %d names %q in the copy, want New", fresh.ID, n.Title)
	}
	if !r.Reset {
		t.Error("sync did not report the reset")
	}
}
