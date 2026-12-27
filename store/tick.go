package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/johansundell/scribble/notes"
)

// Ticking a task on a note's page (#329), without sending the whole note.

func (s *SQLStore) TickNote(ctx context.Context, id int64, task int, done bool, baseRev int64) (*notes.Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cur, err := getNote(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return tick(ctx, tx, cur, task, done, baseRev, reasonEdit)
}

func (s *SQLStore) TickEditSharedNote(ctx context.Context, token string, task int, done bool, baseRev int64) (*notes.Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	cur, _, err := s.sharedNote(ctx, tx, editLink, token)
	if err != nil {
		return nil, err
	}
	return tick(ctx, tx, cur, task, done, baseRev, reasonShareEdit)
}

// tick sets a task of cur, which was read in tx, and commits. There is no
// overwrite: on another revision the index may stand for another task.
func tick(ctx context.Context, tx *sql.Tx, cur *notes.Note, task int, done bool, baseRev int64, reason string) (*notes.Note, error) {
	if cur.Revision != baseRev {
		return nil, ErrStaleRevision
	}
	body, ok := notes.SetTask(cur.Body, task, done)
	if !ok {
		return nil, ErrNoTask
	}
	if body == cur.Body {
		return cur, nil
	}
	now := time.Now()
	if err := setBody(ctx, tx, now, cur.ID, body); err != nil {
		return nil, err
	}
	if err := mergeVersion(ctx, tx, now, cur.ID, reason); err != nil {
		return nil, err
	}
	n, err := getNote(ctx, tx, cur.ID)
	if err != nil {
		return nil, err
	}
	return n, tx.Commit()
}
