package store

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/johansundell/scribble/logging"
	"github.com/johansundell/scribble/notes"
)

// migration is one forward-only step of the SQLite schema. sql runs first,
// then fn (for backfills that need Go), both inside one transaction.
type migration struct {
	name string
	sql  string
	fn   func(tx *sql.Tx) error
}

// migrations is the SQLite schema history. Migration i brings the database to
// PRAGMA user_version i+1. Never edit or reorder a released migration; append
// a new one instead. Rollback is restoring a backup archive.
var migrations = []migration{
	{
		// Databases from before migrations already have these tables, so
		// every statement must stay idempotent.
		name: "baseline",
		sql: `
CREATE TABLE IF NOT EXISTS request_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	status INTEGER,
	method TEXT,
	error TEXT,
	endpoint TEXT,
	created_at DATETIME,
	response TEXT,
	request TEXT
);
CREATE TABLE IF NOT EXISTS notes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	body TEXT NOT NULL,
	revision INTEGER NOT NULL DEFAULT 1,
	seq INTEGER NOT NULL,
	deleted INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS notes_title ON notes(lower(title)) WHERE deleted = 0;
CREATE INDEX IF NOT EXISTS notes_seq ON notes(seq);
`,
	},
	{
		// A note's public share link (#83); NULL while it is not shared.
		// ALTER TABLE cannot add a UNIQUE column, so the index enforces it.
		name: "share_token",
		sql: `
ALTER TABLE notes ADD COLUMN share_token TEXT;
CREATE UNIQUE INDEX notes_share_token ON notes(share_token);
`,
	},
	{
		// Note history (#55, ADR 7): a full copy of every kept version.
		// Existing notes, deleted ones included, start with their current
		// text; INSERT OR IGNORE keeps a rerun from duplicating it.
		name: "note_versions",
		sql: `
CREATE TABLE IF NOT EXISTS note_versions (
	note_id INTEGER NOT NULL REFERENCES notes(id),
	revision INTEGER NOT NULL,
	title TEXT NOT NULL,
	body TEXT NOT NULL,
	deleted INTEGER NOT NULL DEFAULT 0,
	reason TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (note_id, revision)
);
INSERT OR IGNORE INTO note_versions (note_id, revision, title, body, deleted, reason, created_at, updated_at)
	SELECT id, revision, title, body, deleted, 'create', created_at, created_at FROM notes;
`,
	},
	{
		// The FileMaker replica's sync state (#66, ADR 10): one row with how
		// far the push got and the last PendingEdits row applied, plus the
		// outcome of each applied row until FileMaker has been cleaned up.
		name: "replica_state",
		sql: `
CREATE TABLE replica_state (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	last_pushed_seq INTEGER NOT NULL DEFAULT 0,
	last_applied_pending_id INTEGER NOT NULL DEFAULT 0
);
INSERT INTO replica_state (id) VALUES (1);
CREATE TABLE replica_pending_results (
	id INTEGER PRIMARY KEY,
	status TEXT NOT NULL,
	message TEXT NOT NULL,
	note_id INTEGER NOT NULL
);
`,
	},
	{
		// When a share link stops working (#145); NULL for never.
		name: "share_expires_at",
		sql:  `ALTER TABLE notes ADD COLUMN share_expires_at TEXT;`,
	},
	{
		// Pinned notes are listed first (#140).
		name: "pinned",
		sql: `
ALTER TABLE notes ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0;
CREATE INDEX notes_pinned ON notes(pinned, updated_at DESC);
`,
	},
	{
		// The database ID (#167, ADR 2): random, made once when the
		// database is created (or upgraded to this version), so clients
		// can tell a replaced database from the one they synced with.
		name: "database_id",
		sql: `
CREATE TABLE database_info (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	database_id TEXT NOT NULL
);
INSERT INTO database_info (id, database_id) VALUES (1, lower(hex(randomblob(16))));
`,
	},
	{
		// OAuth2 tokens of API clients (#184, ADR 14), one row per access
		// token and its refresh token ('' for none). data is the token's
		// details as the oauth package encodes them; expires_at is when the
		// row is of no more use, so it can be dropped.
		name: "oauth_tokens",
		sql: `
CREATE TABLE oauth_tokens (
	access TEXT NOT NULL PRIMARY KEY,
	refresh TEXT NOT NULL DEFAULT '',
	data TEXT NOT NULL,
	expires_at TEXT NOT NULL
);
CREATE UNIQUE INDEX oauth_tokens_refresh ON oauth_tokens(refresh) WHERE refresh <> '';
CREATE INDEX oauth_tokens_expires_at ON oauth_tokens(expires_at);
`,
	},
	{
		// A note's edit link (#195, ADR 15), beside its view link: the
		// token, when it stops working (NULL for never) and when it was
		// made, which starts the history its holder may see.
		name: "share_edit",
		sql: `
ALTER TABLE notes ADD COLUMN share_edit_token TEXT;
CREATE UNIQUE INDEX notes_share_edit_token ON notes(share_edit_token);
ALTER TABLE notes ADD COLUMN share_edit_expires_at TEXT;
ALTER TABLE notes ADD COLUMN share_edit_created_at TEXT;
`,
	},
	{
		// Images in notes (#201, ADR 16), kept once each under the
		// SHA-256 of their bytes. Nothing deletes them.
		name: "images",
		sql: `
CREATE TABLE images (
	id TEXT NOT NULL PRIMARY KEY,
	mime TEXT NOT NULL,
	data BLOB NOT NULL,
	created_at TEXT NOT NULL
);
`,
	},
	{
		// Titles are unique ignoring the case of all letters, not only A-Z
		// (#15, ADR 1): title_key is notes.FoldKey(title).
		name: "title_key",
		sql: `
ALTER TABLE notes ADD COLUMN title_key TEXT NOT NULL DEFAULT '';
DROP INDEX notes_title;
`,
		fn: fillTitleKeys,
	},
	{
		// The style each share link's pages are shown in (#323): the one its
		// maker used, NULL for the default.
		name: "share_style",
		sql: `
ALTER TABLE notes ADD COLUMN share_style TEXT;
ALTER TABLE notes ADD COLUMN share_edit_style TEXT;
`,
	},
	{
		// Note reminders (#361, ADR 20), the browsers they are pushed to and
		// the keys that sign the messages. sent_at is NULL until a push
		// service took the reminder; retry_at is when to try a failed one
		// again.
		name: "reminders",
		sql: `
CREATE TABLE reminders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	note_id INTEGER NOT NULL REFERENCES notes(id),
	due_at TEXT NOT NULL,
	sent_at TEXT,
	attempts INTEGER NOT NULL DEFAULT 0,
	retry_at TEXT,
	last_error TEXT NOT NULL DEFAULT ''
);
CREATE INDEX reminders_unsent ON reminders(due_at) WHERE sent_at IS NULL;
CREATE TABLE push_devices (
	id TEXT NOT NULL PRIMARY KEY,
	endpoint TEXT NOT NULL,
	p256dh TEXT NOT NULL,
	auth TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE TABLE push_keys (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	public TEXT NOT NULL,
	private TEXT NOT NULL
);
`,
	},
	{
		// Repeating reminders (#363). repeat is '' for a one-time reminder;
		// a repeating one is never sent_at, as its due_at moves on instead.
		// zone and first_at give its later times. done_at is when it was
		// last ticked as done, and prev_done_at the time before that, for
		// taking a tick back.
		name: "reminder_repeat",
		sql: `
ALTER TABLE reminders ADD COLUMN repeat TEXT NOT NULL DEFAULT '';
ALTER TABLE reminders ADD COLUMN zone TEXT NOT NULL DEFAULT '';
ALTER TABLE reminders ADD COLUMN first_at TEXT NOT NULL DEFAULT '';
UPDATE reminders SET first_at = due_at;
ALTER TABLE reminders ADD COLUMN done_at TEXT;
ALTER TABLE reminders ADD COLUMN prev_done_at TEXT;
`,
	},
}

// fillTitleKeys gives every note its title_key and adds the unique index on
// it. Of live notes with the same key the oldest keeps its title; the others
// get "-2", "-3", ... in a new version. [[links]] to them are not rewritten.
// It has its own SQL, since the store's functions follow the newest schema.
func fillTitleKeys(tx *sql.Tx) error {
	type row struct {
		id    int64
		title string
		live  bool
	}
	rows, err := tx.Query(`SELECT id, title, deleted = 0 FROM notes ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var all []row
	taken := map[string]bool{} // the keys of live notes
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.title, &r.live); err != nil {
			return err
		}
		all = append(all, r)
		if r.live {
			taken[notes.FoldKey(r.title)] = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	kept := map[string]bool{} // the keys an older live note has kept
	for _, r := range all {
		key := notes.FoldKey(r.title)
		if r.live && kept[key] {
			title := r.title
			for i := 2; taken[key]; i++ {
				title = r.title + "-" + strconv.Itoa(i)
				key = notes.FoldKey(title)
			}
			taken[key] = true
			if err := renameForTitleKey(tx, r.id, title); err != nil {
				return err
			}
			logging.Std{}.Warningf("note %d renamed from %q to %q: an older note has the same title, ignoring case", r.id, r.title, title)
		}
		if r.live {
			kept[key] = true
		}
		if _, err := tx.Exec(`UPDATE notes SET title_key = ? WHERE id = ?`, key, r.id); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`CREATE UNIQUE INDEX notes_title_key ON notes(title_key) WHERE deleted = 0`)
	return err
}

// renameForTitleKey gives note id a new title as a normal rename does: a new
// revision and seq, so clients sync it, and a version.
func renameForTitleKey(tx *sql.Tx, id int64, title string) error {
	var body string
	if err := tx.QueryRow(`SELECT body FROM notes WHERE id = ?`, id).Scan(&body); err != nil {
		return err
	}
	now := timeArg(time.Now())
	if _, err := tx.Exec(`UPDATE notes SET title = ?, body = ?, revision = revision + 1,
		seq = (SELECT MAX(seq) + 1 FROM notes), updated_at = ? WHERE id = ?`,
		title, notes.SetTitle(body, title), now, id); err != nil {
		return err
	}
	_, err := tx.Exec(`INSERT INTO note_versions (note_id, revision, title, body, deleted, reason, created_at, updated_at)
		SELECT id, revision, title, body, deleted, 'rename', ?, ? FROM notes WHERE id = ?`, now, now, id)
	return err
}

// migrate applies the migrations the database's user_version has not yet
// seen, in order, each in its own transaction. It stops at the first failure;
// that migration is rolled back and user_version stays at the last success.
// A user_version above len(ms) means a newer release migrated the database;
// migrate refuses it rather than run this binary against an unknown schema.
func migrate(db *sql.DB, ms []migration) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version > len(ms) {
		return fmt.Errorf("database schema version %d is newer than this binary (%d); run a newer scribble-server, or restore an archive taken before the upgrade", version, len(ms))
	}
	for i := version; i < len(ms); i++ {
		if err := apply(db, ms[i], i+1); err != nil {
			return fmt.Errorf("migration %d (%s): %w", i+1, ms[i].name, err)
		}
	}
	return nil
}

// apply runs m and sets user_version to version in one transaction.
func apply(db *sql.DB, m migration, version int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if m.sql != "" {
		if _, err := tx.Exec(m.sql); err != nil {
			return err
		}
	}
	if m.fn != nil {
		if err := m.fn(tx); err != nil {
			return err
		}
	}
	// PRAGMA takes no bound parameters; version is an int we computed.
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}
