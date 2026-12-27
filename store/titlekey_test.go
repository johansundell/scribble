package store

import (
	"bytes"
	"context"
	"errors"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/johansundell/scribble/notes"
)

// Titles are the same ignoring the case of all letters (#15).
func TestTitlesIgnoreTheCaseOfAllLetters(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	gone, err := s.CreateNote(ctx, "# öl")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteNote(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	oil, err := s.CreateNote(ctx, "# Öl\nx")
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateNote(ctx, "# Other")
	if err != nil {
		t.Fatal(err)
	}

	for _, title := range []string{"Öl", "öl", "ÖL"} {
		if n, err := s.GetNoteByTitle(ctx, title); err != nil || n.ID != oil.ID {
			t.Errorf("GetNoteByTitle(%q) = %+v, %v", title, n, err)
		}
	}
	if _, err := s.CreateNote(ctx, "# öl"); !errors.Is(err, ErrTitleTaken) {
		t.Errorf("create: want ErrTitleTaken, got %v", err)
	}
	if _, err := s.UpdateNote(ctx, other.ID, "# öl", 0); !errors.Is(err, ErrTitleTaken) {
		t.Errorf("update: want ErrTitleTaken, got %v", err)
	}
	if _, err := s.RenameNote(ctx, other.ID, "öl"); !errors.Is(err, ErrTitleTaken) {
		t.Errorf("rename: want ErrTitleTaken, got %v", err)
	}
	if _, err := s.UndeleteNote(ctx, gone.ID); !errors.Is(err, ErrTitleTaken) {
		t.Errorf("undelete: want ErrTitleTaken, got %v", err)
	}

	// The note itself may change case, and a new title frees the old one.
	if _, err := s.RenameNote(ctx, oil.ID, "öl"); err != nil {
		t.Errorf("rename to another case: %v", err)
	}
	if _, err := s.RenameNote(ctx, oil.ID, "Oil"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UndeleteNote(ctx, gone.ID); err != nil {
		t.Errorf("undelete once the title is free: %v", err)
	}
}

func TestSearchIgnoresTheCaseOfAllLetters(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	for _, body := range []string{"# Öl\n#shop", "# Shopping\nköp ÖL, 100%", "# snake_case\n#shop", "# snakeXcase"} {
		if _, err := s.CreateNote(ctx, body); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		q, project string
		want       []string
	}{
		{"öl", "", []string{"Shopping", "Öl"}},
		{"öl", "shop", []string{"Öl"}},
		{"KÖP", "", []string{"Shopping"}},
		{"%", "", []string{"Shopping"}},
		{"E_C", "", []string{"snake_case"}},
		{"ol", "", nil},
	} {
		list, err := s.ListNotes(ctx, tc.q, tc.project)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, n := range list {
			got = append(got, n.Title)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("search %q in %q = %q, want %q", tc.q, tc.project, got, tc.want)
		}
	}
}

// notes.HasLinkTo decides what a backlink is (#238).
func TestBacklinksAgreeWithHasLinkTo(t *testing.T) {
	ctx := context.Background()
	s := newNoteStore(t)
	titles := []string{"Öl", "Plans", "100% done", "100 done", "snake_case", "snakeXcase", "ΣΟΦΟΣ", `back\slash`}
	links := []string{"[[öl]]", "[[ ÖL ]]", "[[PLANS]]", "[[100% DONE]]", "[[100x done]]", "[[Snake_Case]]", "[[snakexcase]]",
		"[[σοφος]] [[σοφοσ]]", `[[BACK\slash]]`, "[[Öl", "Öl [[x]]"}
	for _, title := range titles {
		if _, err := s.CreateNote(ctx, "# "+title); err != nil {
			t.Fatal(err)
		}
	}
	for i, l := range links {
		if _, err := s.CreateNote(ctx, "# Linking "+string(rune('a'+i))+"\n"+l); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.ListNotes(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range all {
		var want, got []int64
		for _, o := range all {
			if o.ID != n.ID && notes.HasLinkTo(o.Body, n.Title) {
				want = append(want, o.ID)
			}
		}
		bl, err := s.NoteBacklinks(ctx, n.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range bl {
			got = append(got, o.ID)
		}
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("backlinks of %q = %v, HasLinkTo says %v", n.Title, got, want)
		}
	}

	oil, _ := s.GetNoteByTitle(ctx, "Öl")
	if _, err := s.RenameNote(ctx, oil.ID, "Oil"); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.GetNoteByTitle(ctx, "Linking a"); n.Body != "# Linking a\n[[Oil]]" {
		t.Errorf("the rename left %q", n.Body)
	}
}

func TestTitleKeyMigration(t *testing.T) {
	ctx := context.Background()
	file := filepath.Join(t.TempDir(), "old.db")
	at := slices.IndexFunc(migrations, func(m migration) bool { return m.name == "title_key" })
	if at < 0 {
		t.Fatal("no title_key migration")
	}
	old, err := openSQLite(file, migrations[:at])
	if err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		title, body string
		deleted     int
	}{
		{"Öå", "# Öå\noldest", 0},
		{"öå", "#\n\n##  öå\r\n\nsee [[Öå]] and [[öå]]", 0},
		{"öå-2", "# öå-2", 0}, // so the next free number is 3
		{"ÖÅ", "ÖÅ\nplain", 0},
		{"öå", "# öå\ndeleted", 1},
		{"Links", "# Links\n[[öå]]", 0},
	}
	for i, r := range rows {
		if _, err := old.Exec(`INSERT INTO notes (title, body, revision, seq, deleted, created_at, updated_at)
			VALUES (?, ?, 4, ?, ?, '2025-01-02T03:04:05.000000Z', '2025-01-02T03:04:05.000000Z')`, r.title, r.body, i+1, r.deleted); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := old.Exec(`INSERT INTO note_versions (note_id, ` + versionCols + `)
		SELECT id, revision, title, body, deleted, 'create', created_at, updated_at FROM notes`); err != nil {
		t.Fatal(err)
	}
	old.Close()

	var logged bytes.Buffer
	w := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(w)
	s, err := NewSQLite(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	all, err := s.NoteChanges(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int64]notes.Note{}
	for _, n := range all {
		byID[n.ID] = n
		var key string
		if err := s.db.QueryRow(`SELECT title_key FROM notes WHERE id = ?`, n.ID).Scan(&key); err != nil {
			t.Fatal(err)
		}
		if key != notes.FoldKey(n.Title) {
			t.Errorf("note %d: title_key %q, want %q", n.ID, key, notes.FoldKey(n.Title))
		}
	}
	renamed := map[int64]notes.Note{
		2: {Title: "öå-3", Body: "#\n\n## öå-3\n\nsee [[Öå]] and [[öå]]", Seq: 7},
		4: {Title: "ÖÅ-4", Body: "ÖÅ-4\nplain", Seq: 8},
	}
	for i, r := range rows {
		id := int64(i + 1)
		n := byID[id]
		want, ok := renamed[id]
		if !ok {
			if n.Title != r.title || n.Body != r.body || n.Revision != 4 || n.Seq != id {
				t.Errorf("note %d changed: %+v", id, n)
			}
			continue
		}
		if n.Title != want.Title || n.Body != want.Body || n.Seq != want.Seq || n.Revision != 5 || n.UpdatedAt.Year() == 2025 {
			t.Errorf("note %d = %+v, want %+v", id, n, want)
		}
		if got := notes.TitleOf(n.Body); got != n.Title {
			t.Errorf("note %d: title %q but its text says %q", id, n.Title, got)
		}
		wantHistory(t, s, id, "rename", "create")
		if v, err := s.NoteVersion(ctx, id, 5); err != nil || v.Title != want.Title || v.Body != want.Body {
			t.Errorf("note %d version = %+v, %v", id, v, err)
		}
		if !strings.Contains(logged.String(), want.Title) {
			t.Errorf("the rename to %q was not logged: %q", want.Title, logged.String())
		}
	}

	// The links open the oldest, and the deleted note's title is taken.
	if n, err := s.GetNoteByTitle(ctx, "öå"); err != nil || n.ID != 1 {
		t.Errorf("[[öå]] opens %+v, %v", n, err)
	}
	if _, err := s.UndeleteNote(ctx, 5); !errors.Is(err, ErrTitleTaken) {
		t.Errorf("undelete: want ErrTitleTaken, got %v", err)
	}
}
