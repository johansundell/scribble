package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// remind sets a reminder for note id and returns its ID.
func remind(t *testing.T, s *SQLStore, id int64, due time.Time) int64 {
	t.Helper()
	ctx := context.Background()
	if err := s.AddReminder(ctx, id, due); err != nil {
		t.Fatal(err)
	}
	rs, err := s.NoteReminders(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rs {
		if r.Due.Equal(due.Truncate(time.Microsecond)) {
			return r.ID
		}
	}
	t.Fatalf("no reminder due %v in %+v", due, rs)
	return 0
}

// wantDue checks which reminder is the next to send at now; 0 is none.
func wantDue(t *testing.T, s *SQLStore, now time.Time, id int64) *Reminder {
	t.Helper()
	r, err := s.DueReminder(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	var got int64
	if r != nil {
		got = r.ID
	}
	if got != id {
		t.Fatalf("due at %v: reminder %d, want %d", now, got, id)
	}
	return r
}

func newNote(t *testing.T, s *SQLStore, body string) int64 {
	t.Helper()
	n, err := s.CreateNote(context.Background(), body)
	if err != nil {
		t.Fatal(err)
	}
	return n.ID
}

func TestReminders(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	id := newNote(t, s, "# Alpha\nsecret text")
	before, _ := s.GetNote(ctx, id)
	now := time.Now()
	later := remind(t, s, id, now.Add(2*time.Hour))
	sooner := remind(t, s, id, now.Add(time.Hour))

	rs, _ := s.NoteReminders(ctx, id)
	if len(rs) != 2 || rs[0].ID != sooner || rs[1].ID != later {
		t.Fatalf("reminders = %+v, want the soonest first", rs)
	}
	if m, _ := s.RemindedNotes(ctx); len(m) != 1 || !m[id] {
		t.Errorf("reminded notes = %v", m)
	}

	// The title is the one at the time of sending.
	if _, err := s.RenameNote(ctx, id, "Beta"); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, now, 0)
	if r := wantDue(t, s, now.Add(3*time.Hour), sooner); r.Title != "Beta" || r.NoteID != id {
		t.Errorf("due = %+v", r)
	}
	if err := s.ReminderSent(ctx, sooner, now); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, now.Add(3*time.Hour), later)

	// Another note's reminder can't be removed through this one.
	other := newNote(t, s, "# Other")
	if err := s.RemoveReminder(ctx, other, later); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, now.Add(3*time.Hour), later)
	if err := s.RemoveReminder(ctx, id, later); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, now.Add(3*time.Hour), 0)
	if rs, _ := s.NoteReminders(ctx, id); len(rs) != 0 {
		t.Errorf("reminders left = %+v", rs)
	}
	if m, _ := s.RemindedNotes(ctx); len(m) != 0 {
		t.Errorf("reminded notes = %v", m)
	}

	if err := s.AddReminder(ctx, 999, now); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("reminder on an unknown note: %v", err)
	}

	// A reminder is not an edit; only the rename was.
	after, _ := s.GetNote(ctx, id)
	if after.Revision != before.Revision+1 || after.Seq != before.Seq+1 {
		t.Errorf("revision %d→%d, seq %d→%d: reminders changed the note", before.Revision, after.Revision, before.Seq, after.Seq)
	}
	if vs, _ := s.NoteVersions(ctx, id); len(vs) != 2 {
		t.Errorf("%d versions, want create and rename", len(vs))
	}
}

func TestReminders_DeletedNote(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	id := newNote(t, s, "# Alpha")
	now := time.Now()
	passed := remind(t, s, id, now.Add(-time.Minute))
	future := remind(t, s, id, now.Add(time.Hour))
	if err := s.RetryReminder(ctx, passed, now, "no device"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteNote(ctx, id); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, now.Add(2*time.Hour), 0)
	if n, _, _ := s.FailedReminders(ctx); n != 0 {
		t.Errorf("%d failed reminders on a deleted note", n)
	}
	if err := s.AddReminder(ctx, id, now); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("reminder on a deleted note: %v", err)
	}
	if _, err := s.UndeleteNote(ctx, id); err != nil {
		t.Fatal(err)
	}
	rs, _ := s.NoteReminders(ctx, id)
	if len(rs) != 1 || rs[0].ID != future {
		t.Errorf("after undelete: %+v, want only the future one (%d)", rs, future)
	}
}

func TestReminders_Retry(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	id := newNote(t, s, "# Alpha")
	now := time.Now()
	r := remind(t, s, id, now)
	if n, _, _ := s.FailedReminders(ctx); n != 0 {
		t.Errorf("%d failed before any try", n)
	}
	if err := s.RetryReminder(ctx, r, now.Add(time.Hour), "no device"); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, now.Add(59*time.Minute), 0)
	got := wantDue(t, s, now.Add(time.Hour), r)
	if got.Attempts != 1 || got.LastError != "no device" {
		t.Errorf("after a failure: %+v", got)
	}
	if n, note, err := s.FailedReminders(ctx); n != 1 || note != id || err != nil {
		t.Errorf("failed = %d on note %d (%v)", n, note, err)
	}

	// A device turned on gets it at once.
	if err := s.SaveDevice(ctx, Device{ID: "a", Endpoint: "https://push.test/a", P256dh: "p", Auth: "s"}); err != nil {
		t.Fatal(err)
	}
	// Until then it has not failed, so the banner doesn't come back.
	if got := wantDue(t, s, now, r); got.Attempts != 0 || got.LastError != "" {
		t.Errorf("after a device was turned on: %+v", got)
	}
	if n, _, _ := s.FailedReminders(ctx); n != 0 {
		t.Errorf("%d failed after a device was turned on", n)
	}
	if err := s.ReminderSent(ctx, r, now); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := s.FailedReminders(ctx); n != 0 {
		t.Errorf("%d failed after it was sent", n)
	}
}

func TestDevicesAndPushKeys(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "notes.db")
	s, err := NewSQLite(file)
	if err != nil {
		t.Fatal(err)
	}
	a := Device{ID: "a", Endpoint: "https://push.test/a", P256dh: "p1", Auth: "s1"}
	b := Device{ID: "b", Endpoint: "https://push.test/b", P256dh: "p2", Auth: "s2"}
	for _, d := range []Device{a, b, a} { // saving one again changes nothing
		if err := s.SaveDevice(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.RemoveDevice(ctx, "b"); err != nil {
		t.Fatal(err)
	}
	first := PushKeys{Public: "pub", Private: "priv"}
	if got, err := s.KeepPushKeys(ctx, first); err != nil || got != first {
		t.Fatalf("keys = %+v, %v", got, err)
	}
	s.Close()

	// Both survive a restart, and the keys are never replaced.
	if s, err = NewSQLite(file); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, err := s.KeepPushKeys(ctx, PushKeys{Public: "new", Private: "new"}); err != nil || got != first {
		t.Errorf("keys after a restart = %+v, %v", got, err)
	}
	if ds, err := s.Devices(ctx); err != nil || len(ds) != 1 || ds[0] != a {
		t.Errorf("devices = %+v, %v", ds, err)
	}
}
