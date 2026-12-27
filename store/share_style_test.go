package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// Each link keeps the style it was made in (#323) for as long as it lives.
func TestShareStyle(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	n, err := s.CreateNote(ctx, "# Styled")
	if err != nil {
		t.Fatal(err)
	}
	type link struct {
		name    string
		share   func(context.Context, int64, *time.Time, string) (string, error)
		unshare func(context.Context, int64) error
		get     func(context.Context, int64) (Share, error)
	}
	view := link{"view", s.ShareNote, s.UnshareNote, s.NoteShare}
	edit := link{"edit", s.ShareNoteEdit, s.UnshareNoteEdit, s.NoteEditShare}
	share := func(l link, exp *time.Time, style string) string {
		t.Helper()
		tok, err := l.share(ctx, n.ID, exp, style)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	want := func(l link, style string) {
		t.Helper()
		if sh, err := l.get(ctx, n.ID); err != nil || sh.Token == "" || sh.Style != style {
			t.Errorf("%s link: %+v %v, want style %q", l.name, sh, err, style)
		}
	}

	// The two links have a style each, which the public pages get too.
	viewTok, editTok := share(view, nil, "rose"), share(edit, nil, "paper")
	want(view, "rose")
	want(edit, "paper")
	if _, sh, err := s.GetSharedNote(ctx, viewTok); err != nil || sh.Style != "rose" {
		t.Errorf("GetSharedNote: %+v %v, want rose", sh, err)
	}
	if _, sh, err := s.GetEditSharedNote(ctx, editTok); err != nil || sh.Style != "paper" {
		t.Errorf("GetEditSharedNote: %+v %v, want paper", sh, err)
	}

	past := time.Now().Add(-time.Minute)
	for _, l := range []link{view, edit} {
		// A live link keeps its style; a new one, after a revoke or an
		// expiry, takes the current one.
		share(l, nil, "ocean")
		want(l, map[string]string{"view": "rose", "edit": "paper"}[l.name])
		if err := l.unshare(ctx, n.ID); err != nil {
			t.Fatal(err)
		}
		share(l, nil, "ocean")
		want(l, "ocean")
		share(l, &past, "ocean")
		share(l, nil, "")
		want(l, "")
		if err := l.unshare(ctx, n.ID); err != nil {
			t.Fatal(err)
		}
		share(l, nil, "mint")
	}

	// Deleting the note leaves no style behind.
	if err := s.DeleteNote(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	var v, e sql.NullString
	if err := s.db.QueryRow(`SELECT share_style, share_edit_style FROM notes WHERE id = ?`, n.ID).Scan(&v, &e); err != nil || v.Valid || e.Valid {
		t.Errorf("tombstone styles %v and %v (%v), want NULL", v, e, err)
	}
}
