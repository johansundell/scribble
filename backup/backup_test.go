package backup_test

import (
	"compress/gzip"
	"context"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/johansundell/scribble/backup"
	"github.com/johansundell/scribble/store"
)

var fixedNow = func() time.Time { return time.Date(2026, 10, 19, 3, 0, 0, 0, time.UTC) }

func newLiveStore(t *testing.T) (*store.SQLStore, string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "scribble.db")
	s, err := store.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	_, err = s.CreateNote(context.Background(), "# Project Alpha\nInitial note content")
	if err != nil {
		t.Fatalf("CreateNote: %v", err)
	}
	return s, dbPath
}

// unpack writes the database in archive to a new file and returns its path.
func unpack(t *testing.T, archive string) string {
	t.Helper()
	f, err := os.Open(archive)
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("archive is not gzip: %v", err)
	}
	restored := filepath.Join(t.TempDir(), "restored.db")
	out, err := os.Create(restored)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, zr); err != nil {
		t.Fatalf("decompress: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	return restored
}

func restore(t *testing.T, archive string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", store.FileURI(unpack(t, archive))+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestRunWritesCompressedTimestampedSnapshot(t *testing.T) {
	_, dbPath := newLiveStore(t)
	dir := filepath.Join(t.TempDir(), "backups")

	archive, err := backup.Run(context.Background(), backup.Options{DBPath: dbPath, Dir: dir, Now: fixedNow})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	want := filepath.Join(dir, "scribble_20261019T030000Z.db.gz")
	if archive != want {
		t.Errorf("archive = %q, want %q", archive, want)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("backup dir should hold only the archive, has %v", names)
	}

	db := restore(t, archive)
	var title, body string
	if err := db.QueryRow(`SELECT title, body FROM notes WHERE id = 1`).Scan(&title, &body); err != nil {
		t.Fatalf("read restored note: %v", err)
	}
	if title != "Project Alpha" || body != "# Project Alpha\nInitial note content" {
		t.Errorf("restored note: title=%q body=%q", title, body)
	}

	var integrity string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		t.Fatalf("integrity_check: %v", err)
	}
	if integrity != "ok" {
		t.Errorf("integrity_check = %q, want ok", integrity)
	}
}

func TestRunIncludesWALWrites(t *testing.T) {
	s, dbPath := newLiveStore(t)
	dir := filepath.Join(t.TempDir(), "backups")

	// Write more notes that go into the WAL while connection is held open
	for i := 2; i <= 5; i++ {
		_, err := s.CreateNote(context.Background(), "# Note "+string(rune('0'+i))+"\nBody")
		if err != nil {
			t.Fatalf("CreateNote %d: %v", i, err)
		}
	}

	archive, err := backup.Run(context.Background(), backup.Options{DBPath: dbPath, Dir: dir, Now: fixedNow})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	db := restore(t, archive)
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM notes WHERE deleted = 0`).Scan(&count); err != nil {
		t.Fatalf("count notes: %v", err)
	}
	if count != 5 {
		t.Errorf("restored notes count = %d, want 5 (WAL writes must be captured)", count)
	}
}

// openedID is the ID of the database in file once a server has opened it.
func openedID(t *testing.T, file string) string {
	t.Helper()
	s, err := store.NewSQLite(file)
	if err != nil {
		t.Fatalf("NewSQLite: %v", err)
	}
	defer s.Close()
	id, _ := s.DatabaseID()
	if len(id) != 32 {
		t.Fatalf("database ID %q, want 32 characters", id)
	}
	return id
}

// Each restore of an archive is a new database to the clients (#311), and
// then keeps its ID. The live database keeps the one it has.
func TestRestoredArchiveGetsANewDatabaseID(t *testing.T) {
	s, dbPath := newLiveStore(t)
	live, _ := s.DatabaseID()
	archive, err := backup.Run(t.Context(), backup.Options{DBPath: dbPath, Dir: t.TempDir(), Now: fixedNow})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := openedID(t, dbPath); got != live {
		t.Errorf("the backup changed the live database's ID from %q to %q", live, got)
	}

	file := unpack(t, archive)
	first, second := openedID(t, file), openedID(t, unpack(t, archive))
	if first == live || second == live || first == second {
		t.Errorf("IDs: live %q, first restore %q, second restore %q; want three different ones", live, first, second)
	}
	if again := openedID(t, file); again != first {
		t.Errorf("a restart changed the restored database's ID from %q to %q", first, again)
	}
}

// A database upgraded to the title_key column (#15) backs up and restores.
func TestMigratedDatabaseBacksUpAndRestores(t *testing.T) {
	ctx := t.Context()
	s, dbPath := newLiveStore(t)
	if _, err := s.CreateNote(ctx, "# Öl"); err != nil {
		t.Fatal(err)
	}
	s.Close()

	// Take the database back to the schema before title_key, with a title
	// that schema allowed beside "Öl".
	db, err := sql.Open("sqlite3", store.FileURI(dbPath))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`DROP INDEX notes_title_key;
ALTER TABLE notes DROP COLUMN title_key;
ALTER TABLE notes DROP COLUMN share_style;
ALTER TABLE notes DROP COLUMN share_edit_style;
DROP TABLE reminders;
DROP TABLE push_devices;
DROP TABLE push_keys;
CREATE UNIQUE INDEX notes_title ON notes(lower(title)) WHERE deleted = 0;
INSERT INTO notes (title, body, seq, created_at, updated_at) VALUES ('öl', '# öl', 3, 'x', 'x');
PRAGMA user_version = 10;`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	if s, err = store.NewSQLite(dbPath); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	defer s.Close()

	// Run fails when the snapshot's integrity check does.
	archive, err := backup.Run(ctx, backup.Options{DBPath: dbPath, Dir: t.TempDir(), Now: fixedNow})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	restored, err := store.NewSQLite(unpack(t, archive))
	if err != nil {
		t.Fatalf("open the restored database: %v", err)
	}
	defer restored.Close()
	for title, id := range map[string]int64{"öl": 2, "ÖL-2": 3} {
		if n, err := restored.GetNoteByTitle(ctx, title); err != nil || n.ID != id {
			t.Errorf("restored %q = %+v, %v, want note %d", title, n, err, id)
		}
	}
}

// A restored backup still reaches the same devices (#361): it has them, the
// keys they subscribed with and the reminders.
func TestRestoreKeepsReminders(t *testing.T) {
	ctx := t.Context()
	s, dbPath := newLiveStore(t)
	n, err := s.CreateNote(ctx, "# Alpha")
	if err != nil {
		t.Fatal(err)
	}
	keys := store.PushKeys{Public: "public", Private: "private"}
	if _, err := s.KeepPushKeys(ctx, keys); err != nil {
		t.Fatal(err)
	}
	dev := store.Device{ID: "a", Endpoint: "https://push.test/a", P256dh: "p", Auth: "s"}
	if err := s.SaveDevice(ctx, dev); err != nil {
		t.Fatal(err)
	}
	if err := s.AddReminder(ctx, n.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	archive, err := backup.Run(ctx, backup.Options{DBPath: dbPath, Dir: t.TempDir(), Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	restored, err := store.NewSQLite(unpack(t, archive))
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if got, err := restored.KeepPushKeys(ctx, store.PushKeys{Public: "new", Private: "new"}); err != nil || got != keys {
		t.Errorf("keys = %+v, %v", got, err)
	}
	if ds, err := restored.Devices(ctx); err != nil || len(ds) != 1 || ds[0] != dev {
		t.Errorf("devices = %+v, %v", ds, err)
	}
	if rs, err := restored.NoteReminders(ctx, n.ID); err != nil || len(rs) != 1 {
		t.Errorf("reminders = %+v, %v", rs, err)
	}
}

func TestRunFailsForMissingDatabase(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.db")
	_, err := backup.Run(context.Background(), backup.Options{DBPath: missing, Dir: dir})
	if err == nil {
		t.Fatal("expected Run to fail for missing database")
	}
}

func TestRunFailsIfArchiveExists(t *testing.T) {
	_, dbPath := newLiveStore(t)
	dir := filepath.Join(t.TempDir(), "backups")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(dir, "scribble_20261019T030000Z.db.gz")
	if err := os.WriteFile(existing, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := backup.Run(context.Background(), backup.Options{DBPath: dbPath, Dir: dir, Now: fixedNow})
	if err == nil {
		t.Fatal("expected Run to fail if archive exists")
	}
}

func TestRunRejectsCorruptSnapshot(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "garbage.db")
	if err := os.WriteFile(dbPath, []byte("this is not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
	backups := filepath.Join(dir, "backups")
	if _, err := backup.Run(context.Background(), backup.Options{DBPath: dbPath, Dir: backups, Now: fixedNow}); err == nil {
		t.Fatal("Run should fail on a file that isn't a SQLite database")
	}
	if entries, _ := os.ReadDir(backups); len(entries) != 0 {
		t.Errorf("failed Run left files behind: %v", entries)
	}
}
