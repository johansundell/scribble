package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/johansundell/scribble/notes"
)

// Errors returned by NoteStore. Handlers map them to HTTP statuses.
var (
	ErrNoteNotFound  = errors.New("note not found")
	ErrStaleRevision = errors.New("note was changed by someone else")
	ErrTitleTaken    = errors.New("a note with that title already exists")
	ErrNoTitle       = errors.New("a note needs a title (first line)")
	ErrNoTask        = errors.New("the note has no such task to tick")
)

// NoteStore is the notes contract, which SQLStore implements.
type NoteStore interface {
	CreateNote(ctx context.Context, body string) (*notes.Note, error)
	GetNote(ctx context.Context, id int64) (*notes.Note, error)
	GetNoteByTitle(ctx context.Context, title string) (*notes.Note, error)
	// ListNotes returns live notes, newest first; q filters on title/body
	// and a non-empty project keeps only notes tagged #project.
	ListNotes(ctx context.Context, q, project string) ([]notes.Note, error)
	// Projects returns the distinct #project names across live notes, sorted.
	Projects(ctx context.Context) ([]string, error)
	// NoteChanges returns every note, tombstones included, with Seq > since.
	NoteChanges(ctx context.Context, since int64) ([]notes.Note, error)
	// UpdateNote replaces the body. baseRev > 0 must match the stored
	// revision or ErrStaleRevision is returned.
	UpdateNote(ctx context.Context, id int64, body string, baseRev int64) (*notes.Note, error)
	DeleteNote(ctx context.Context, id int64) error
	NoteBacklinks(ctx context.Context, id int64) ([]notes.Note, error)
	// RenameNote changes the title and rewrites [[links]] in other notes.
	RenameNote(ctx context.Context, id int64, newTitle string) (*notes.Note, error)
	// ShareNote gives the note a public share link token, keeping a live
	// one, sets when it stops working (expires, nil for never) and returns
	// it. An expired token is replaced. A new link's pages are shown in
	// style ("" for the default, #323); a live one keeps its own. Sharing
	// is not an edit: revision and seq stay.
	ShareNote(ctx context.Context, id int64, expires *time.Time, style string) (string, error)
	// PinNote pins or unpins a live note and returns it. A change takes the
	// next seq, so synced clients learn of it, but is not an edit: revision,
	// updated_at and history stay. Setting the state it already has changes
	// nothing.
	PinNote(ctx context.Context, id int64, pinned bool) (*notes.Note, error)
	// UnshareNote clears the token, so its link stops working.
	UnshareNote(ctx context.Context, id int64) error
	// NoteShare returns the note's live share link, or the zero Share when
	// it isn't shared or its link has expired.
	NoteShare(ctx context.Context, id int64) (Share, error)
	// GetSharedNote returns the live note with an unexpired token and its
	// link, ErrShareExpired when the link has expired (#210), or
	// ErrNoteNotFound.
	GetSharedNote(ctx context.Context, token string) (*notes.Note, Share, error)
	// The edit link (#195, ADR 15) works like the view link above, on its
	// own token and expiry. A new one records when it was made
	// (Share.CreatedAt), which starts the history its holder may see.
	ShareNoteEdit(ctx context.Context, id int64, expires *time.Time, style string) (string, error)
	UnshareNoteEdit(ctx context.Context, id int64) error
	NoteEditShare(ctx context.Context, id int64) (Share, error)
	// GetEditSharedNote returns the live note with an unexpired edit token
	// and its link, ErrShareExpired when the link has expired (#210), or
	// ErrNoteNotFound.
	GetEditSharedNote(ctx context.Context, token string) (*notes.Note, Share, error)
	// UpdateEditSharedNote saves body to the note of a live edit token, as
	// a version of its own with reason share-edit. baseRev works as in
	// UpdateNote; a body with another title gives ErrTitleChanged.
	UpdateEditSharedNote(ctx context.Context, token, body string, baseRev int64) (*notes.Note, error)
	// TickNote ticks or unticks a task of note id, by its index in
	// notes.Tasks (#329), as an edit. baseRev must be the stored revision,
	// or ErrStaleRevision is returned; ErrNoTask says the task can't be
	// ticked. A task that is already so saves nothing.
	TickNote(ctx context.Context, id int64, task int, done bool, baseRev int64) (*notes.Note, error)
	// TickEditSharedNote is TickNote for the note of a live edit token,
	// with reason share-edit. Unlike UpdateEditSharedNote's, its version is
	// merged into a share-edit version made within the merge window.
	TickEditSharedNote(ctx context.Context, token string, task int, done bool, baseRev int64) (*notes.Note, error)
	// SharedNotes returns, by note id, which live notes have a working view
	// or edit link (#208), and when each expires. Notes with neither are
	// left out.
	SharedNotes(ctx context.Context) (map[int64]notes.ShareMarks, error)
	// WorkingLinks returns every working view and edit link of the live
	// notes (#324), edit links first, then by title. It holds the tokens,
	// so it is only for the logged-in web app, never for /changes.
	WorkingLinks(ctx context.Context) ([]WorkingLink, error)

	// History (#55, ADR 7). Every write above records a version.
	// NoteVersions lists note id's versions, newest first, without bodies.
	NoteVersions(ctx context.Context, id int64) ([]notes.Version, error)
	// NoteVersion returns one version with its body, or ErrVersionNotFound.
	NoteVersion(ctx context.Context, id, rev int64) (*notes.Version, error)
	// RestoreVersion makes version rev the note's text again, as a new
	// revision; baseRev works as in UpdateNote.
	RestoreVersion(ctx context.Context, id, rev, baseRev int64) (*notes.Note, error)
	// AutoLinkNote links bare mentions of other notes' titles in note id
	// (#239) and returns it with how many it linked. A new revision, with
	// reason autolink, is written only when that is more than 0; baseRev
	// works as in UpdateNote.
	AutoLinkNote(ctx context.Context, id, baseRev int64) (*notes.Note, int, error)
	// DeletedNotes lists deleted notes, most recently deleted first.
	DeletedNotes(ctx context.Context) ([]notes.DeletedNote, error)
	// UndeleteNote brings a deleted note back with its last text, and with
	// " (revived)" after its title when a live note has that title.
	UndeleteNote(ctx context.Context, id int64) (*notes.Note, error)
}

const noteCols = `id, title, body, revision, seq, deleted, created_at, updated_at, pinned`

// liveOrder is how live notes are listed: pinned first, then newest first.
const liveOrder = ` ORDER BY pinned DESC, updated_at DESC, id DESC`

// nextSeq is the global change counter: every write takes the next number.
const nextSeq = `(SELECT COALESCE(MAX(seq), 0) + 1 FROM notes)`

// dbx is what *sql.DB and *sql.Tx have in common, so helpers can run inside
// a transaction.
type dbx interface {
	ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row
}

type rowScanner interface{ Scan(...any) error }

// scanFunc lets a function stand in for a row, e.g. to scan extra columns
// after the ones scanNote reads.
type scanFunc func(...any) error

func (f scanFunc) Scan(dest ...any) error { return f(dest...) }

func scanNote(r rowScanner) (*notes.Note, error) {
	var n notes.Note
	var del, pinned int
	var created, updated string
	if err := r.Scan(&n.ID, &n.Title, &n.Body, &n.Revision, &n.Seq, &del, &created, &updated, &pinned); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoteNotFound
		}
		return nil, err
	}
	n.Deleted, n.Pinned = del == 1, pinned == 1
	n.CreatedAt, _ = time.Parse(sqliteTimeLayout, created)
	n.UpdatedAt, _ = time.Parse(sqliteTimeLayout, updated)
	return &n, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}

func queryNotes(ctx context.Context, x dbx, q string, args ...any) ([]notes.Note, error) {
	rows, err := x.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []notes.Note{}
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

func getNote(ctx context.Context, x dbx, id int64) (*notes.Note, error) {
	return scanNote(x.QueryRowContext(ctx, `SELECT `+noteCols+` FROM notes WHERE id = ? AND deleted = 0`, id))
}

func (s *SQLStore) CreateNote(ctx context.Context, body string) (*notes.Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	id, err := s.createNote(ctx, tx, body)
	if err != nil {
		return nil, err
	}
	n, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return n, tx.Commit()
}

// createNote adds a note with body and its first version, and returns its id.
func (s *SQLStore) createNote(ctx context.Context, x dbx, body string) (int64, error) {
	title := notes.TitleOf(body)
	if title == "" {
		return 0, ErrNoTitle
	}
	now := time.Now()
	res, err := x.ExecContext(ctx, `INSERT INTO notes (title, title_key, body, seq, created_at, updated_at)
		VALUES (?, ?, ?, `+nextSeq+`, ?, ?)`, title, notes.FoldKey(title), body, timeArg(now), timeArg(now))
	if isUniqueViolation(err) {
		return 0, ErrTitleTaken
	}
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, addVersion(ctx, x, now, id, reasonCreate)
}

func (s *SQLStore) GetNote(ctx context.Context, id int64) (*notes.Note, error) {
	return getNote(ctx, s.db, id)
}

func (s *SQLStore) GetNoteByTitle(ctx context.Context, title string) (*notes.Note, error) {
	return scanNote(s.db.QueryRowContext(ctx,
		`SELECT `+noteCols+` FROM notes WHERE title_key = ? AND deleted = 0`, notes.FoldKey(title)))
}

func (s *SQLStore) ListNotes(ctx context.Context, q, project string) ([]notes.Note, error) {
	query := `SELECT ` + noteCols + ` FROM notes WHERE deleted = 0`
	var args []any
	project = notes.NormalizeProject(project)
	if project != "" {
		// LIKE (case-insensitive for ASCII) only narrows the candidates;
		// HasProject does the exact match.
		query += ` AND body LIKE ? ESCAPE '\'`
		args = append(args, "%#"+escapeLike(project)+"%")
	}
	query += liveOrder
	list, err := queryNotes(ctx, s.db, query, args...)
	if err != nil {
		return nil, err
	}
	// Go does the search: LIKE ignores the case of A-Z only.
	return slices.DeleteFunc(list, func(n notes.Note) bool {
		return project != "" && !notes.HasProject(n.Body, project) || q != "" && !n.Matches(q)
	}), nil
}

func (s *SQLStore) Projects(ctx context.Context) ([]string, error) {
	list, err := queryNotes(ctx, s.db, `SELECT `+noteCols+` FROM notes WHERE deleted = 0 AND body LIKE '%#%'`)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, n := range list {
		out = append(out, notes.Projects(n.Body)...)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// escapeLike makes user text match literally inside a LIKE pattern.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (s *SQLStore) NoteChanges(ctx context.Context, since int64) ([]notes.Note, error) {
	return queryNotes(ctx, s.db, `SELECT `+noteCols+` FROM notes WHERE seq > ? ORDER BY seq`, since)
}

// writeNote replaces live note id's body and records the new version with
// reason. An edit is merged into the edit before it (mergeVersion).
func (s *SQLStore) writeNote(ctx context.Context, x dbx, now time.Time, id int64, body, reason string) error {
	if err := setBody(ctx, x, now, id, body); err != nil {
		return err
	}
	if reason == reasonEdit {
		return mergeVersion(ctx, x, now, id, reason)
	}
	return addVersion(ctx, x, now, id, reason)
}

// setBody replaces live note id's body, as a new revision. The caller records
// the version.
func setBody(ctx context.Context, x dbx, now time.Time, id int64, body string) error {
	title := notes.TitleOf(body)
	if title == "" {
		return ErrNoTitle
	}
	_, err := x.ExecContext(ctx, `UPDATE notes SET title = ?, title_key = ?, body = ?, revision = revision + 1,
		seq = `+nextSeq+`, updated_at = ? WHERE id = ? AND deleted = 0`, title, notes.FoldKey(title), body, timeArg(now), id)
	if isUniqueViolation(err) {
		return ErrTitleTaken
	}
	return err
}

func (s *SQLStore) UpdateNote(ctx context.Context, id int64, body string, baseRev int64) (*notes.Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cur, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if baseRev > 0 && cur.Revision != baseRev {
		return nil, ErrStaleRevision
	}
	if err := s.writeNote(ctx, tx, time.Now(), id, body, reasonEdit); err != nil {
		return nil, err
	}
	n, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return n, tx.Commit()
}

// DeleteNote soft-deletes, leaving a tombstone so synced clients learn of it.
// Both share links go with the note.
func (s *SQLStore) DeleteNote(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.deleteNote(ctx, tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLStore) deleteNote(ctx context.Context, x dbx, id int64) error {
	now := time.Now()
	res, err := x.ExecContext(ctx, `UPDATE notes SET deleted = 1, `+clearShares+`, revision = revision + 1,
		seq = `+nextSeq+`, updated_at = ? WHERE id = ? AND deleted = 0`, timeArg(now), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoteNotFound
	}
	return addVersion(ctx, x, now, id, reasonDelete)
}

func backlinks(ctx context.Context, x dbx, n *notes.Note) ([]notes.Note, error) {
	// SQL only leaves out notes without links; HasLinkTo decides (#238).
	cands, err := queryNotes(ctx, x,
		`SELECT `+noteCols+` FROM notes WHERE deleted = 0 AND id <> ? AND instr(body, '[[') > 0`, n.ID)
	if err != nil {
		return nil, err
	}
	out := []notes.Note{}
	for _, c := range cands {
		if notes.HasLinkTo(c.Body, n.Title) {
			out = append(out, c)
		}
	}
	return out, nil
}

func (s *SQLStore) NoteBacklinks(ctx context.Context, id int64) ([]notes.Note, error) {
	n, err := getNote(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	return backlinks(ctx, s.db, n)
}

func (s *SQLStore) RenameNote(ctx context.Context, id int64, newTitle string) (*notes.Note, error) {
	newTitle = strings.TrimSpace(newTitle)
	if newTitle == "" || strings.ContainsAny(newTitle, "\n[]") {
		return nil, ErrNoTitle
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	n, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	linking, err := backlinks(ctx, tx, n)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if err := s.writeNote(ctx, tx, now, id, notes.SetTitle(n.Body, newTitle), reasonRename); err != nil {
		return nil, err
	}
	for _, other := range linking {
		if err := s.writeNote(ctx, tx, now, other.ID, notes.RewriteLinks(other.Body, n.Title, newTitle), reasonLinkRewrite); err != nil {
			return nil, err
		}
	}
	renamed, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return renamed, tx.Commit()
}

func (s *SQLStore) PinNote(ctx context.Context, id int64, pinned bool) (*notes.Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE notes SET pinned = ?, seq = `+nextSeq+`
		WHERE id = ? AND deleted = 0 AND pinned <> ?`, pinned, id, pinned); err != nil {
		return nil, err
	}
	n, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return n, tx.Commit()
}
