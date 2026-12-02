package store

import (
	"context"
	"time"

	"github.com/johansundell/scribble/notes"
)

// reasonAutoLink is the history reason of an Auto-link (#239).
const reasonAutoLink = "autolink"

// AutoLinkNote turns bare mentions of other live notes' titles in note id
// into [[links]] (notes.AutoLink) and saves it as a new revision with reason
// autolink, returning the note and how many mentions it linked. With none
// to link nothing is written. baseRev works as in UpdateNote.
func (s *SQLStore) AutoLinkNote(ctx context.Context, id, baseRev int64) (*notes.Note, int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	cur, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, 0, err
	}
	if baseRev > 0 && cur.Revision != baseRev {
		return nil, 0, ErrStaleRevision
	}
	titles, err := otherTitles(ctx, tx, id)
	if err != nil {
		return nil, 0, err
	}
	body, linked := notes.AutoLink(cur.Body, titles)
	if linked == 0 {
		return cur, 0, nil
	}
	if err := s.writeNote(ctx, tx, time.Now(), id, body, reasonAutoLink); err != nil {
		return nil, 0, err
	}
	n, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, 0, err
	}
	return n, linked, tx.Commit()
}

// otherTitles returns the titles of the live notes other than id.
func otherTitles(ctx context.Context, x dbx, id int64) ([]string, error) {
	rows, err := x.QueryContext(ctx, `SELECT title FROM notes WHERE deleted = 0 AND id <> ?`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var titles []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		titles = append(titles, t)
	}
	return titles, rows.Err()
}
