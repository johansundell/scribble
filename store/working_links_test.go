package store

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"
)

// WorkingLinks (#324) is every working link with its note's title and its
// token, edit links first and then by title, ignoring case.
func TestWorkingLinks(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	mk := func(body string) int64 {
		t.Helper()
		n, err := s.CreateNote(ctx, body)
		if err != nil {
			t.Fatal(err)
		}
		return n.ID
	}
	if got, err := s.WorkingLinks(ctx); err != nil || len(got) != 0 {
		t.Fatalf("WorkingLinks with nothing shared = %+v, %v", got, err)
	}

	later, past := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)
	tokens := map[string]string{}
	share := func(name string, id int64, edit bool, expires *time.Time) {
		t.Helper()
		f := s.ShareNote
		if edit {
			f = s.ShareNoteEdit
		}
		tok, err := f(ctx, id, expires, "")
		if err != nil {
			t.Fatal(err)
		}
		tokens[name] = tok
	}
	mk("# Private")
	zebra, apple, mango := mk("# Zebra"), mk("# apple"), mk("# Mango")
	share("zebra view", zebra, false, nil)
	share("zebra edit", zebra, true, &later)
	share("apple view", apple, false, &later)
	share("apple edit", apple, true, &past) // expired, beside a working one
	share("mango edit", mango, true, nil)
	share("mango view", mango, false, nil)

	expired, revoked, deleted := mk("# Expired"), mk("# Revoked"), mk("# Deleted")
	for _, edit := range []bool{false, true} {
		share("expired", expired, edit, &past)
		share("revoked", revoked, edit, nil)
		share("deleted", deleted, edit, nil)
	}
	for _, err := range []error{s.UnshareNote(ctx, revoked), s.UnshareNoteEdit(ctx, revoked), s.DeleteNote(ctx, deleted)} {
		if err != nil {
			t.Fatal(err)
		}
	}

	links, err := s.WorkingLinks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range links {
		got = append(got, fmt.Sprintf("%d %s edit=%v expires=%v %s", l.NoteID, l.Title, l.Edit, l.ExpiresAt != nil, l.Token))
		if l.ExpiresAt != nil && l.ExpiresAt.Sub(later).Abs() > time.Second {
			t.Errorf("%s expires %v, want %v", l.Title, l.ExpiresAt, later)
		}
	}
	want := []string{
		fmt.Sprintf("%d Mango edit=true expires=false %s", mango, tokens["mango edit"]),
		fmt.Sprintf("%d Zebra edit=true expires=true %s", zebra, tokens["zebra edit"]),
		fmt.Sprintf("%d apple edit=false expires=true %s", apple, tokens["apple view"]),
		fmt.Sprintf("%d Mango edit=false expires=false %s", mango, tokens["mango view"]),
		fmt.Sprintf("%d Zebra edit=false expires=false %s", zebra, tokens["zebra view"]),
	}
	if !slices.Equal(got, want) {
		t.Errorf("WorkingLinks =\n%q\nwant\n%q", got, want)
	}
}
