package store

import (
	"context"
	"errors"
	"testing"
)

func TestAutoLinkNote(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	mergeWindow(t, 0)

	a, _ := s.CreateNote(ctx, "# Alpha\nSee Beta and Gamma.")
	s.CreateNote(ctx, "# Beta")
	g, _ := s.CreateNote(ctx, "# Gamma")
	s.DeleteNote(ctx, g.ID)

	if _, _, err := s.AutoLinkNote(ctx, a.ID, a.Revision+1); !errors.Is(err, ErrStaleRevision) {
		t.Errorf("stale base: want ErrStaleRevision, got %v", err)
	}
	if _, _, err := s.AutoLinkNote(ctx, 99, 0); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("missing note: want ErrNoteNotFound, got %v", err)
	}

	// A deleted note's title is not linked.
	n, linked, err := s.AutoLinkNote(ctx, a.ID, a.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if linked != 1 || n.Body != "# Alpha\nSee [[Beta]] and Gamma." || n.Revision != a.Revision+1 {
		t.Errorf("linked %d, note %+v", linked, n)
	}
	wantHistory(t, s, a.ID, "autolink", "create")

	// Nothing left to link: no new revision.
	n2, linked, err := s.AutoLinkNote(ctx, a.ID, n.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if linked != 0 || n2.Revision != n.Revision || n2.Body != n.Body {
		t.Errorf("no mentions: linked %d, note %+v", linked, n2)
	}
	wantHistory(t, s, a.ID, "autolink", "create")

	// A deleted note can't be auto-linked.
	s.DeleteNote(ctx, a.ID)
	if _, _, err := s.AutoLinkNote(ctx, a.ID, 0); !errors.Is(err, ErrNoteNotFound) {
		t.Errorf("deleted note: want ErrNoteNotFound, got %v", err)
	}
}
