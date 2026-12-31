package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Reminders (#361, ADR 20) and what sends them: the devices with
// notifications on, and the server's Web Push keys. A reminder is not an
// edit: revision, seq and history stay.

// Reminder is a reminder that has not been sent yet.
type Reminder struct {
	ID     int64
	NoteID int64
	Title  string // the note's title now
	Due    time.Time
	// Attempts is how many times sending it has failed, and LastError why
	// it did the last time, for the reminders pane.
	Attempts  int
	LastError string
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

// unsentReminders selects the unsent reminders of live notes.
const unsentReminders = `SELECT r.id, r.note_id, n.title, r.due_at, r.attempts, r.last_error
	FROM reminders r JOIN notes n ON n.id = r.note_id
	WHERE r.sent_at IS NULL AND n.deleted = 0`

func scanReminder(r rowScanner) (Reminder, error) {
	var rem Reminder
	var due string
	err := r.Scan(&rem.ID, &rem.NoteID, &rem.Title, &due, &rem.Attempts, &rem.LastError)
	rem.Due, _ = time.Parse(sqliteTimeLayout, due)
	return rem, err
}

// AddReminder adds a reminder of live note noteID at due.
func (s *SQLStore) AddReminder(ctx context.Context, noteID int64, due time.Time) error {
	res, err := s.db.ExecContext(ctx, `INSERT INTO reminders (note_id, due_at)
		SELECT id, ? FROM notes WHERE id = ? AND deleted = 0`, timeArg(due), noteID)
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
	rows, err := s.db.QueryContext(ctx, unsentReminders+` AND r.note_id = ? ORDER BY r.due_at, r.id`, noteID)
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
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT r.note_id FROM reminders r JOIN notes n ON n.id = r.note_id
		WHERE r.sent_at IS NULL AND n.deleted = 0`)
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
// is none: due, not waiting for a retry, and on a live note.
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
	return &r, nil
}

// ReminderSent records that reminder id was sent at at.
func (s *SQLStore) ReminderSent(ctx context.Context, id int64, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE reminders SET sent_at = ? WHERE id = ?`, timeArg(at), id)
	return err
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
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*), MIN(r.due_at), r.note_id FROM reminders r JOIN notes n ON n.id = r.note_id
		WHERE r.sent_at IS NULL AND r.attempts > 0 AND n.deleted = 0`).Scan(&n, &first, &note)
	return n, note.Int64, err
}

// SaveDevice turns notifications on for d, or replaces its subscription.
// Reminders waiting for a retry become due again, so that d gets them.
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
	if _, err := tx.ExecContext(ctx, `UPDATE reminders SET retry_at = NULL WHERE sent_at IS NULL`); err != nil {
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
