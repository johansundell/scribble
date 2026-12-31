package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Reminders (#361, ADR 20) and what sends them: the devices with
// notifications on, and the server's Web Push keys. A reminder is not an
// edit: revision, seq and history stay.

// Reminder is a reminder that has not been sent yet, or one that repeats.
type Reminder struct {
	Schedule
	ID     int64
	NoteID int64
	Title  string // the note's title now
	Due    time.Time
	// DoneAt is when a repeating reminder was last ticked as done, zero for
	// never.
	DoneAt time.Time
	// Attempts is how many times sending it has failed, and LastError why
	// it did the last time, for the reminders pane.
	Attempts  int
	LastError string
}

// Done reports whether repeating reminder r is ticked as done at now. The
// tick lasts until the reminder next comes round, sent or not.
func (r Reminder) Done(now time.Time) bool {
	return !r.DoneAt.IsZero() && r.Next(r.DoneAt).After(now)
}

// Device is a browser with notifications on: its push subscription, under
// an ID that its cookie holds.
type Device struct {
	ID       string
	Endpoint string
	P256dh   string
	Auth     string
}

// PushKeys are the server's Web Push signing keys (VAPID), in base64url.
type PushKeys struct {
	Public  string
	Private string
}

// fromUnsent is the unsent reminders of live notes, and unsentReminders
// selects them for scanReminder.
const (
	fromUnsent = ` FROM reminders r JOIN notes n ON n.id = r.note_id
	WHERE r.sent_at IS NULL AND n.deleted = 0`
	unsentReminders = `SELECT ` + reminderCols + fromUnsent
	reminderCols    = `r.id, r.note_id, n.title, r.due_at, r.attempts, r.last_error, r.repeat, r.zone, r.first_at, r.done_at`
)

func scanReminder(r rowScanner) (Reminder, error) {
	var rem Reminder
	var rep Repeat
	var due, zone string
	var first, done sql.NullString
	if err := r.Scan(&rem.ID, &rem.NoteID, &rem.Title, &due, &rem.Attempts, &rem.LastError, &rep, &zone, &first, &done); err != nil {
		return rem, err
	}
	rem.Due, _ = time.Parse(sqliteTimeLayout, due)
	rem.DoneAt, _ = time.Parse(sqliteTimeLayout, done.String)
	firstAt := rem.Due
	if first.Valid {
		firstAt, _ = time.Parse(sqliteTimeLayout, first.String)
	}
	var err error
	if rem.Schedule, err = NewSchedule(rep, zone, firstAt); err != nil {
		return rem, fmt.Errorf("reminder %d: %w", rem.ID, err)
	}
	return rem, nil
}

// AddReminder adds a one-time reminder of live note noteID at due.
func (s *SQLStore) AddReminder(ctx context.Context, noteID int64, due time.Time) error {
	return s.AddScheduled(ctx, noteID, Schedule{first: due})
}

// AddScheduled adds a reminder of live note noteID that follows sched.
func (s *SQLStore) AddScheduled(ctx context.Context, noteID int64, sched Schedule) error {
	first, zone := timeArg(sched.first), ""
	if sched.Repeats() {
		zone = sched.first.Location().String()
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO reminders (note_id, due_at, first_at, repeat, zone)
		SELECT id, ?, ?, ?, ? FROM notes WHERE id = ? AND deleted = 0`, first, first, sched.Repeat, zone, noteID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoteNotFound
	}
	return nil
}

// RemoveReminder removes note noteID's unsent reminder id. One that is
// already gone is no error.
func (s *SQLStore) RemoveReminder(ctx context.Context, noteID, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM reminders WHERE id = ? AND note_id = ? AND sent_at IS NULL`, id, noteID)
	return err
}

// NoteReminders returns live note noteID's unsent reminders, soonest first.
func (s *SQLStore) NoteReminders(ctx context.Context, noteID int64) ([]Reminder, error) {
	return queryReminders(ctx, s.db, ` AND r.note_id = ? ORDER BY r.due_at, r.id`, noteID)
}

// queryReminders returns the unsent reminders that match where, which goes
// after unsentReminders.
func queryReminders(ctx context.Context, x dbx, where string, args ...any) ([]Reminder, error) {
	rows, err := x.QueryContext(ctx, unsentReminders+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Reminder
	for rows.Next() {
		r, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RemindedNotes returns which live notes have an unsent reminder.
func (s *SQLStore) RemindedNotes(ctx context.Context) (map[int64]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT r.note_id`+fromUnsent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// DueReminder returns the first reminder to send at now, or nil when there
// is none: due, not waiting for a retry, and on a live note. Of a repeating
// one that missed several times it is the latest.
func (s *SQLStore) DueReminder(ctx context.Context, now time.Time) (*Reminder, error) {
	at := timeArg(now)
	r, err := scanReminder(s.db.QueryRowContext(ctx, unsentReminders+` AND r.due_at <= ?
		AND (r.retry_at IS NULL OR r.retry_at <= ?) ORDER BY r.due_at, r.id LIMIT 1`, at, at))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if r.Repeats() {
		r.Due = r.latest(now)
	}
	return &r, nil
}

// ReminderSent records that r was sent at at. A repeating one moves on to
// its next time.
func (s *SQLStore) ReminderSent(ctx context.Context, r Reminder, at time.Time) error {
	if r.Repeats() {
		return moveOn(ctx, s.db, r, at)
	}
	_, err := s.db.ExecContext(ctx, `UPDATE reminders SET sent_at = ? WHERE id = ?`, timeArg(at), r.ID)
	return err
}

// moveOn makes repeating reminder r due at its first time after now.
func moveOn(ctx context.Context, x dbx, r Reminder, now time.Time) error {
	_, err := x.ExecContext(ctx, `UPDATE reminders SET due_at = ?, attempts = 0, retry_at = NULL, last_error = ''
		WHERE id = ?`, timeArg(r.Next(now)), r.ID)
	return err
}

// dropMissed passes over the reminders of live note noteID that came due by
// now: one-time reminders are removed and repeating ones move on.
func dropMissed(ctx context.Context, x dbx, noteID int64, now time.Time) error {
	if _, err := x.ExecContext(ctx, `DELETE FROM reminders
		WHERE note_id = ? AND sent_at IS NULL AND due_at <= ? AND repeat = ''`, noteID, timeArg(now)); err != nil {
		return err
	}
	missed, err := queryReminders(ctx, x, ` AND r.note_id = ? AND r.due_at <= ?`, noteID, timeArg(now))
	if err != nil {
		return err
	}
	for _, r := range missed {
		if err := moveOn(ctx, x, r, now); err != nil {
			return err
		}
	}
	return nil
}

// SetReminderDone ticks note noteID's repeating reminder id as done at now,
// or takes the tick back, which brings back the done time before it. Nothing
// changes when it already is as asked, as on a page from before it last came
// round, or when the reminder is gone.
func (s *SQLStore) SetReminderDone(ctx context.Context, noteID, id int64, done bool, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	r, err := scanReminder(tx.QueryRowContext(ctx, unsentReminders+` AND r.id = ? AND r.note_id = ? AND r.repeat <> ''`, id, noteID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if r.Done(now) == done {
		return nil
	}
	if done {
		_, err = tx.ExecContext(ctx, `UPDATE reminders SET prev_done_at = done_at, done_at = ? WHERE id = ?`, timeArg(now), id)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE reminders SET done_at = prev_done_at, prev_done_at = NULL WHERE id = ?`, id)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// RetryReminder records that sending reminder id failed for reason, and
// that it is to be tried again at at.
func (s *SQLStore) RetryReminder(ctx context.Context, id int64, at time.Time, reason string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE reminders SET attempts = attempts + 1, retry_at = ?, last_error = ?
		WHERE id = ?`, timeArg(at), reason, id)
	return err
}

// FailedReminders returns how many reminders of live notes could not be
// sent so far, and the note of the first one.
func (s *SQLStore) FailedReminders(ctx context.Context) (n int, noteID int64, err error) {
	// With MIN, SQLite takes note_id from the row that has it.
	var first sql.NullString
	var note sql.NullInt64
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*), MIN(r.due_at), r.note_id`+fromUnsent+` AND r.attempts > 0`).Scan(&n, &first, &note)
	return n, note.Int64, err
}

// SaveDevice turns notifications on for d, or replaces its subscription.
// Reminders that could not be sent start afresh, so that d gets them at once.
func (s *SQLStore) SaveDevice(ctx context.Context, d Device) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO push_devices (id, endpoint, p256dh, auth, created_at)
		VALUES (?, ?, ?, ?, ?)`, d.ID, d.Endpoint, d.P256dh, d.Auth, timeArg(time.Now())); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE reminders SET retry_at = NULL, attempts = 0, last_error = '' WHERE sent_at IS NULL`); err != nil {
		return err
	}
	return tx.Commit()
}

// RemoveDevice turns notifications off for the device with id. One that is
// already gone is no error.
func (s *SQLStore) RemoveDevice(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM push_devices WHERE id = ?`, id)
	return err
}

// Devices returns the devices with notifications on.
func (s *SQLStore) Devices(ctx context.Context) ([]Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, endpoint, p256dh, auth FROM push_devices ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.Endpoint, &d.P256dh, &d.Auth); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// KeepPushKeys stores k as the server's push keys, unless it has some
// already, and returns the ones it has. Devices only accept messages signed
// with the keys they subscribed with, so the keys never change.
func (s *SQLStore) KeepPushKeys(ctx context.Context, k PushKeys) (PushKeys, error) {
	if _, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO push_keys (id, public, private) VALUES (1, ?, ?)`, k.Public, k.Private); err != nil {
		return PushKeys{}, err
	}
	err := s.db.QueryRowContext(ctx, `SELECT public, private FROM push_keys WHERE id = 1`).Scan(&k.Public, &k.Private)
	return k, err
}
