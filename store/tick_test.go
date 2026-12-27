package store

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/johansundell/scribble/notes"
)

// wantReasons checks the reasons of note id's versions, newest first.
func wantReasons(t *testing.T, s *SQLStore, id int64, step string, want ...string) {
	t.Helper()
	vs, err := s.NoteVersions(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range vs {
		got = append(got, v.Reason)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s: versions %v, want %v", step, got, want)
	}
}

func TestTickNote(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	n, _ := s.CreateNote(ctx, "# List\n- [ ] a\n- [ ] b")

	up, err := s.TickNote(ctx, n.ID, 1, true, n.Revision)
	if err != nil || up.Body != "# List\n- [ ] a\n- [x] b" || up.Revision != n.Revision+1 || up.Seq <= n.Seq {
		t.Fatalf("tick: %+v %v", up, err)
	}
	// A normal edit, merged as edits are.
	wantReasons(t, s, n.ID, "tick", "edit", "create")
	up, err = s.TickNote(ctx, n.ID, 0, true, up.Revision)
	if err != nil || up.Body != "# List\n- [x] a\n- [x] b" {
		t.Fatalf("second tick: %+v %v", up, err)
	}
	wantReasons(t, s, n.ID, "second tick", "edit", "create")

	// A task that is already so is no new revision.
	if same, err := s.TickNote(ctx, n.ID, 0, true, up.Revision); err != nil || same.Revision != up.Revision {
		t.Errorf("tick a done task: %+v %v", same, err)
	}
	// Never on another revision, 0 included.
	for _, rev := range []int64{0, n.Revision, up.Revision + 1} {
		if _, err := s.TickNote(ctx, n.ID, 0, false, rev); !errors.Is(err, ErrStaleRevision) {
			t.Errorf("tick at revision %d: %v, want ErrStaleRevision", rev, err)
		}
	}
	if _, err := s.TickNote(ctx, n.ID, 2, true, up.Revision); !errors.Is(err, ErrNoTask) {
		t.Errorf("tick a missing task: %v", err)
	}
	if _, err := s.TickNote(ctx, 99, 0, true, 1); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("tick a missing note: %v", err)
	}
	if got, _ := s.GetNote(ctx, n.ID); got.Body != up.Body || got.Revision != up.Revision {
		t.Errorf("a refused tick changed the note: %+v", got)
	}
}

func TestTickEditSharedNote(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	n, _ := s.CreateNote(ctx, "# List\n- [ ] a\n- [ ] b\n- [ ] c")
	tok, err := s.ShareNoteEdit(ctx, n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	tick := func(task int, done bool) *notes.Note {
		t.Helper()
		cur, _ := s.GetNote(ctx, n.ID)
		up, err := s.TickEditSharedNote(ctx, tok, task, done, cur.Revision)
		if err != nil {
			t.Fatal(err)
		}
		return up
	}

	// Ticks in a row are one version.
	tick(0, true)
	up := tick(1, true)
	if up.Body != "# List\n- [x] a\n- [x] b\n- [ ] c" || up.Revision != 3 {
		t.Fatalf("ticks: %+v", up)
	}
	wantReasons(t, s, n.ID, "ticks", "share-edit", "create")

	// A save makes its own, and a tick after it goes into that.
	if _, err := s.UpdateEditSharedNote(ctx, tok, up.Body+"\n- [ ] d", up.Revision); err != nil {
		t.Fatal(err)
	}
	wantReasons(t, s, n.ID, "save", "share-edit", "share-edit", "create")
	up = tick(3, true)
	wantReasons(t, s, n.ID, "tick after a save", "share-edit", "share-edit", "create")

	// The owner's edit is never merged into, nor into a share-edit.
	if up, err = s.TickNote(ctx, n.ID, 3, false, up.Revision); err != nil {
		t.Fatal(err)
	}
	wantReasons(t, s, n.ID, "the owner's tick", "edit", "share-edit", "share-edit", "create")
	tick(3, true)
	wantReasons(t, s, n.ID, "tick after the owner's", "share-edit", "edit", "share-edit", "share-edit", "create")

	// After the window it is a version of its own.
	mergeWindow(t, 0)
	up = tick(2, true)
	wantReasons(t, s, n.ID, "tick later", "share-edit", "share-edit", "edit", "share-edit", "share-edit", "create")

	if _, err := s.TickEditSharedNote(ctx, tok, 0, false, up.Revision-1); !errors.Is(err, ErrStaleRevision) {
		t.Errorf("stale tick: %v", err)
	}
	past := time.Now().Add(-time.Minute)
	if _, err := s.ShareNoteEdit(ctx, n.ID, &past, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TickEditSharedNote(ctx, tok, 0, false, up.Revision); !errors.Is(err, ErrShareExpired) {
		t.Errorf("tick through an expired link: %v", err)
	}
	if err := s.UnshareNoteEdit(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TickEditSharedNote(ctx, tok, 0, false, up.Revision); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("tick through a stopped link: %v", err)
	}
	if got, _ := s.GetNote(ctx, n.ID); got.Body != up.Body || got.Revision != up.Revision {
		t.Errorf("a refused tick changed the note: %+v", got)
	}
}
