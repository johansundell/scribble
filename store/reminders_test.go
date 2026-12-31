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
	if err := s.ReminderSent(ctx, rs[0], now); err != nil {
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
	if err := s.ReminderSent(ctx, *got, now); err != nil {
		t.Fatal(err)
	}
	if n, _, _ := s.FailedReminders(ctx); n != 0 {
		t.Errorf("%d failed after it was sent", n)
	}
}

// repeating sets a reminder for note id that repeats from first, a local time
// in Stockholm.
func repeating(t *testing.T, s *SQLStore, id int64, rep Repeat, first string) {
	t.Helper()
	if err := s.AddScheduled(context.Background(), id, schedule(t, rep, first)); err != nil {
		t.Fatal(err)
	}
}

// only returns note id's one reminder.
func only(t *testing.T, s *SQLStore, id int64) Reminder {
	t.Helper()
	rs, err := s.NoteReminders(context.Background(), id)
	if err != nil || len(rs) != 1 {
		t.Fatalf("reminders = %+v, %v, want one", rs, err)
	}
	return rs[0]
}

func TestReminders_Repeating(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	id := newNote(t, s, "# Alpha")
	repeating(t, s, id, EveryMonth, "2027-01-31 08:00")
	r := only(t, s, id)
	if !r.Repeats() || r.Repeat != EveryMonth {
		t.Fatalf("reminder = %+v", r)
	}

	// Read back from the database each time, it comes back to the 31st.
	for _, day := range []string{"2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30"} {
		due := at(t, day+" 08:00")
		wantDue(t, s, due.Add(-time.Second), 0)
		if err := s.RetryReminder(ctx, r.ID, due, "no device"); err != nil {
			t.Fatal(err)
		}
		got := wantDue(t, s, due, r.ID)
		if !got.Due.Equal(due) {
			t.Errorf("due = %v, want %v", got.Due, due)
		}
		if err := s.ReminderSent(ctx, *got, due); err != nil {
			t.Fatal(err)
		}
		if got := only(t, s, id); got.Attempts != 0 || got.LastError != "" {
			t.Errorf("failures kept for the next time: %+v", got)
		}
	}

	// Of several missed times only the latest is due.
	late := at(t, "2027-08-15 12:00")
	got := wantDue(t, s, late, r.ID)
	if want := at(t, "2027-07-31 08:00"); !got.Due.Equal(want) {
		t.Errorf("after missed times, due = %v, want %v", got.Due, want)
	}
	if err := s.ReminderSent(ctx, *got, late); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, late, 0)
	if got, want := only(t, s, id).Due, at(t, "2027-08-31 08:00"); !got.Equal(want) {
		t.Errorf("next due = %v, want %v", got, want)
	}
	if m, _ := s.RemindedNotes(ctx); !m[id] {
		t.Error("a note with a repeating reminder is not marked")
	}
	if err := s.RemoveReminder(ctx, id, r.ID); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, late.AddDate(1, 0, 0), 0)
	if m, _ := s.RemindedNotes(ctx); m[id] {
		t.Error("still marked after its reminder was removed")
	}
}

func TestReminders_RepeatingOnADeletedNote(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	id := newNote(t, s, "# Alpha")
	repeating(t, s, id, EveryDay, "2020-01-01 08:00")
	repeating(t, s, id, EveryWeek, "2099-01-01 08:00")
	rs, _ := s.NoteReminders(ctx, id)
	if err := s.RetryReminder(ctx, rs[0].ID, time.Now(), "no device"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteNote(ctx, id); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, time.Now(), 0)
	before := time.Now()
	if _, err := s.UndeleteNote(ctx, id); err != nil {
		t.Fatal(err)
	}
	wantDue(t, s, before, 0)
	after, _ := s.NoteReminders(ctx, id)
	if len(after) != 2 || !after[0].Due.Equal(rs[0].Next(before)) || after[0].Attempts != 0 || !after[1].Due.Equal(rs[1].Due) {
		t.Errorf("after undelete: %+v", after)
	}
}

func TestReminders_Done(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	id := newNote(t, s, "# Alpha")
	note, _ := s.GetNote(ctx, id)
	repeating(t, s, id, EveryWeek, "2027-01-04 08:00") // a Monday
	r := only(t, s, id)

	tick := func(done bool, when string) {
		t.Helper()
		if err := s.SetReminderDone(ctx, id, r.ID, done, at(t, when)); err != nil {
			t.Fatal(err)
		}
	}
	// want checks the box at when and the last done time, "" for none.
	want := func(when string, done bool, last string) {
		t.Helper()
		got := only(t, s, id)
		if got.Done(at(t, when)) != done {
			t.Errorf("done at %s = %v, want %v", when, !done, done)
		}
		if last == "" {
			if !got.DoneAt.IsZero() {
				t.Errorf("last done = %v, want never", got.DoneAt)
			}
		} else if !got.DoneAt.Equal(at(t, last)) {
			t.Errorf("last done = %v, want %s", got.DoneAt, last)
		}
	}

	want("2027-01-02 09:00", false, "")
	tick(true, "2027-01-02 09:00") // before the first time
	want("2027-01-04 07:59", true, "2027-01-02 09:00")
	want("2027-01-04 08:00", false, "2027-01-02 09:00")

	tick(true, "2027-01-05 10:00")
	tick(true, "2027-01-06 10:00") // already ticked, on another page
	want("2027-01-06 10:00", true, "2027-01-05 10:00")
	tick(false, "2027-01-06 11:00")
	want("2027-01-06 11:00", false, "2027-01-02 09:00")

	tick(true, "2027-01-07 10:00")
	tick(false, "2027-01-12 10:00") // it came round, so there is no tick to take back
	want("2027-01-12 10:00", false, "2027-01-07 10:00")

	// The schedule stays, and the note is not edited.
	if got := only(t, s, id); !got.Due.Equal(r.Due) {
		t.Errorf("due = %v, want %v", got.Due, r.Due)
	}
	if n, _ := s.GetNote(ctx, id); n.Revision != note.Revision || n.Seq != note.Seq || !n.UpdatedAt.Equal(note.UpdatedAt) {
		t.Errorf("Done changed the note: %+v", n)
	}
	if vs, _ := s.NoteVersions(ctx, id); len(vs) != 1 {
		t.Errorf("%d versions, want 1", len(vs))
	}

	// Not through another note, and not on a one-time reminder.
	other := newNote(t, s, "# Other")
	if err := s.SetReminderDone(ctx, other, r.ID, true, at(t, "2027-01-12 10:00")); err != nil {
		t.Fatal(err)
	}
	want("2027-01-12 10:00", false, "2027-01-07 10:00")
	once := remind(t, s, other, time.Now().Add(time.Hour))
	if err := s.SetReminderDone(ctx, other, once, true, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := only(t, s, other); !got.DoneAt.IsZero() {
		t.Errorf("a one-time reminder was ticked: %+v", got)
	}
}

// One-time reminders from before repeats still work.
func TestReminderRepeatMigration(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "notes.db")
	before := 0
	for migrations[before].name != "reminder_repeat" {
		before++
	}
	old, err := openSQLite(file, migrations[:before])
	if err != nil {
		t.Fatal(err)
	}
	id := newNote(t, &SQLStore{db: old}, "# Alpha")
	due := at(t, "2027-01-04 08:00")
	if _, err := old.Exec(`INSERT INTO reminders (note_id, due_at) VALUES (?, ?)`, id, timeArg(due)); err != nil {
		t.Fatal(err)
	}
	old.Close()
	s, err := NewSQLite(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r := only(t, s, id)
	if r.Repeats() || !r.Due.Equal(due) {
		t.Errorf("reminder = %+v", r)
	}
	if err := s.ReminderSent(ctx, r, due); err != nil {
		t.Fatal(err)
	}
	if rs, _ := s.NoteReminders(ctx, id); len(rs) != 0 {
		t.Errorf("left after it was sent: %+v", rs)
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
