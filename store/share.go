package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/johansundell/scribble/notes"
)

// Share links (ADR 11, ADR 15). A note has two, each with its own token,
// expiry and revoke: the view link (#83) and the edit link (#195). Sharing
// is not an edit: revision and seq stay.

// ErrTitleChanged is why a save through an edit link was refused: renaming
// is RenameNote's job, which rewrites the [[links]] to the note.
var ErrTitleChanged = errors.New("the title can't be changed through an edit link")

// ErrShareExpired is a share link whose token is still set but whose expiry
// has passed (#210). It is also an ErrNoteNotFound. A revoked link, or one
// on a deleted note, has no token left, so it is a plain ErrNoteNotFound.
var ErrShareExpired = fmt.Errorf("share link expired: %w", ErrNoteNotFound)

// reasonShareEdit is the history reason of a save through an edit link.
const reasonShareEdit = "share-edit"

// Share is a note's share link: its token, when it stops working (nil for
// never), the style its pages are shown in ("" for the default, #323) and,
// for an edit link, when it was made.
type Share struct {
	Token     string
	ExpiresAt *time.Time
	Style     string
	CreatedAt time.Time
}

// WorkingLink is a view or edit link that works now, and the note it opens
// (#324).
type WorkingLink struct {
	NoteID int64
	Title  string
	// Edit is true for an edit link, false for a view link.
	Edit      bool
	Token     string
	ExpiresAt *time.Time
}

// shareLink names the columns of one kind of share link.
type shareLink struct {
	token, expires, style string
	// created is "" for the view link, which keeps no creation time.
	created string
}

var (
	viewLink = shareLink{token: "share_token", expires: "share_expires_at", style: "share_style"}
	editLink = shareLink{token: "share_edit_token", expires: "share_edit_expires_at", style: "share_edit_style", created: "share_edit_created_at"}
)

// live is the SQL condition of a link that has not expired; it takes the
// current time as its one argument.
func (l shareLink) live() string {
	return `(` + l.expires + ` IS NULL OR ` + l.expires + ` > ?)`
}

// working is the SQL condition of a link that is set and has not expired;
// it takes the current time as its one argument.
func (l shareLink) working() string {
	return l.token + ` IS NOT NULL AND ` + l.live()
}

// createdCol is the column read back as the creation time: NULL for the view
// link.
func (l shareLink) createdCol() string {
	if l.created == "" {
		return "NULL"
	}
	return l.created
}

// clear is the SET clause that revokes the link.
func (l shareLink) clear() string {
	set := l.token + ` = NULL, ` + l.expires + ` = NULL, ` + l.style + ` = NULL`
	if l.created != "" {
		set += `, ` + l.created + ` = NULL`
	}
	return set
}

// clearShares is the SET clause that revokes both links, for a delete.
var clearShares = viewLink.clear() + `, ` + editLink.clear()

// newShareToken returns 128 random bits as hex.
func newShareToken() string {
	b := make([]byte, 16)
	rand.Read(b) // never fails (crypto/rand)
	return hex.EncodeToString(b)
}

// expiryArg is the driver argument for an expiry column: NULL for never.
func expiryArg(t *time.Time) any {
	if t == nil {
		return nil
	}
	return timeArg(*t)
}

// parseExpiry reads an expiry column back; NULL is never.
func parseExpiry(v sql.NullString) *time.Time {
	if !v.Valid {
		return nil
	}
	t, _ := time.Parse(sqliteTimeLayout, v.String)
	return &t
}

// share gives note id link l, keeping a live token (with its style and
// creation time), sets its expiry and returns the token.
func (s *SQLStore) share(ctx context.Context, l shareLink, id int64, expires *time.Time, style string) (string, error) {
	now := timeArg(time.Now())
	keep := l.working()
	set := l.token + ` = CASE WHEN ` + keep + ` THEN ` + l.token + ` ELSE ? END, ` + l.expires + ` = ?, ` +
		l.style + ` = CASE WHEN ` + keep + ` THEN ` + l.style + ` ELSE ? END`
	// SET reads the row as it was, so keep sees the old token and expiry.
	args := []any{now, newShareToken(), expiryArg(expires), now, sql.NullString{String: style, Valid: style != ""}}
	if l.created != "" {
		set = l.created + ` = CASE WHEN ` + keep + ` THEN ` + l.created + ` ELSE ? END, ` + set
		args = append([]any{now, now}, args...)
	}
	var tok string
	err := s.db.QueryRowContext(ctx, `UPDATE notes SET `+set+` WHERE id = ? AND deleted = 0 RETURNING `+l.token,
		append(args, id)...).Scan(&tok)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoteNotFound
	}
	return tok, err
}

// unshare revokes note id's link l.
func (s *SQLStore) unshare(ctx context.Context, l shareLink, id int64) error {
	res, err := s.db.ExecContext(ctx, `UPDATE notes SET `+l.clear()+` WHERE id = ? AND deleted = 0`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoteNotFound
	}
	return nil
}

// noteShare is note id's live link l, or the zero Share.
func (s *SQLStore) noteShare(ctx context.Context, l shareLink, id int64) (Share, error) {
	var tok, exp, style, created sql.NullString
	var live bool
	err := s.db.QueryRowContext(ctx, `SELECT `+l.token+`, `+l.expires+`, `+l.style+`, `+l.createdCol()+`, `+l.live()+`
		FROM notes WHERE id = ? AND deleted = 0`, timeArg(time.Now()), id).Scan(&tok, &exp, &style, &created, &live)
	if errors.Is(err, sql.ErrNoRows) {
		return Share{}, ErrNoteNotFound
	}
	if err != nil || !tok.Valid || !live {
		return Share{}, err
	}
	return shareOf(tok.String, exp, style, created), nil
}

// shareOf is the Share read back from a link's columns.
func shareOf(tok string, exp, style, created sql.NullString) Share {
	sh := Share{Token: tok, ExpiresAt: parseExpiry(exp), Style: style.String}
	if created.Valid {
		sh.CreatedAt, _ = time.Parse(sqliteTimeLayout, created.String)
	}
	return sh
}

// sharedNote is the live note whose live link l has token, read in x. A
// token whose link has expired is ErrShareExpired.
func (s *SQLStore) sharedNote(ctx context.Context, x dbx, l shareLink, token string) (*notes.Note, Share, error) {
	if token == "" {
		return nil, Share{}, ErrNoteNotFound
	}
	var exp, style, created sql.NullString
	var live bool
	// live() is in the SELECT, so its time comes before the token.
	r := x.QueryRowContext(ctx, `SELECT `+noteCols+`, `+l.expires+`, `+l.style+`, `+l.createdCol()+`, `+l.live()+` FROM notes
		WHERE `+l.token+` = ? AND deleted = 0`, timeArg(time.Now()), token)
	n, err := scanNote(scanFunc(func(dest ...any) error { return r.Scan(append(dest, &exp, &style, &created, &live)...) }))
	if err != nil {
		return nil, Share{}, err
	}
	if !live {
		return nil, Share{}, ErrShareExpired
	}
	return n, shareOf(token, exp, style, created), nil
}

func (s *SQLStore) ShareNote(ctx context.Context, id int64, expires *time.Time, style string) (string, error) {
	return s.share(ctx, viewLink, id, expires, style)
}

func (s *SQLStore) UnshareNote(ctx context.Context, id int64) error {
	return s.unshare(ctx, viewLink, id)
}

func (s *SQLStore) NoteShare(ctx context.Context, id int64) (Share, error) {
	return s.noteShare(ctx, viewLink, id)
}

func (s *SQLStore) GetSharedNote(ctx context.Context, token string) (*notes.Note, Share, error) {
	return s.sharedNote(ctx, s.db, viewLink, token)
}

func (s *SQLStore) ShareNoteEdit(ctx context.Context, id int64, expires *time.Time, style string) (string, error) {
	return s.share(ctx, editLink, id, expires, style)
}

func (s *SQLStore) UnshareNoteEdit(ctx context.Context, id int64) error {
	return s.unshare(ctx, editLink, id)
}

func (s *SQLStore) NoteEditShare(ctx context.Context, id int64) (Share, error) {
	return s.noteShare(ctx, editLink, id)
}

func (s *SQLStore) GetEditSharedNote(ctx context.Context, token string) (*notes.Note, Share, error) {
	return s.sharedNote(ctx, s.db, editLink, token)
}

func (s *SQLStore) UpdateEditSharedNote(ctx context.Context, token, body string, baseRev int64) (*notes.Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cur, _, err := s.sharedNote(ctx, tx, editLink, token)
	if err != nil {
		return nil, err
	}
	if baseRev > 0 && cur.Revision != baseRev {
		return nil, ErrStaleRevision
	}
	if notes.TitleOf(body) != cur.Title {
		return nil, ErrTitleChanged
	}
	if err := s.writeNote(ctx, tx, time.Now(), cur.ID, body, reasonShareEdit); err != nil {
		return nil, err
	}
	n, err := getNote(ctx, tx, cur.ID)
	if err != nil {
		return nil, err
	}
	return n, tx.Commit()
}

func (s *SQLStore) WorkingLinks(ctx context.Context) ([]WorkingLink, error) {
	now := timeArg(time.Now())
	links := func(l shareLink, edit string) string {
		return `SELECT id, title, title_key, ` + edit + ` AS edit, ` + l.token + `, ` + l.expires + ` FROM notes
			WHERE deleted = 0 AND ` + l.working()
	}
	rows, err := s.db.QueryContext(ctx, links(editLink, `1`)+` UNION ALL `+links(viewLink, `0`)+`
		ORDER BY edit DESC, title_key`, now, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorkingLink
	for rows.Next() {
		var l WorkingLink
		var key string // title_key, selected only because a UNION sorts by its columns
		var exp sql.NullString
		if err := rows.Scan(&l.NoteID, &l.Title, &key, &l.Edit, &l.Token, &exp); err != nil {
			return nil, err
		}
		l.ExpiresAt = parseExpiry(exp)
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *SQLStore) SharedNotes(ctx context.Context) (map[int64]notes.ShareMarks, error) {
	now := timeArg(time.Now())
	view, edit := viewLink.working(), editLink.working()
	rows, err := s.db.QueryContext(ctx, `SELECT id, `+view+`, `+viewLink.expires+`, `+edit+`, `+editLink.expires+` FROM notes
		WHERE deleted = 0 AND ((`+view+`) OR (`+edit+`))`, now, now, now, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]notes.ShareMarks{}
	for rows.Next() {
		var m notes.ShareMarks
		var viewExp, editExp sql.NullString
		if err := rows.Scan(&m.ID, &m.View, &viewExp, &m.Edit, &editExp); err != nil {
			return nil, err
		}
		if m.View {
			m.ViewExpiresAt = parseExpiry(viewExp)
		}
		if m.Edit {
			m.EditExpiresAt = parseExpiry(editExp)
		}
		out[m.ID] = m
	}
	return out, rows.Err()
}
