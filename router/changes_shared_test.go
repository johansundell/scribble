package router_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/notes"
)

// changesShared is the "shared" list GET /changes?since=since answers e, and
// the whole answer.
func (e *webEnv) changesShared(t *testing.T, since int64) ([]notes.ShareMarks, string) {
	t.Helper()
	w := e.apiDo("GET", "/changes?since="+itoa(since))
	if w.Code != http.StatusOK {
		t.Fatalf("changes = %d %q", w.Code, w.Body.String())
	}
	var ch struct {
		Notes  []notes.Note       `json:"notes"`
		Shared []notes.ShareMarks `json:"shared"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &ch); err != nil {
		t.Fatal(err)
	}
	if ch.Shared == nil {
		t.Errorf("no shared list in %s", w.Body)
	}
	if since > 0 && len(ch.Notes) != 0 {
		t.Errorf("sharing changed the seq of %+v", ch.Notes)
	}
	return ch.Shared, w.Body.String()
}

// GET /changes lists every note with a working share link, whatever since
// is, and never the links themselves (#282).
func TestChangesListsSharedNotes(t *testing.T) {
	ctx := context.Background()
	e := newWebEnv(t)
	view, both := e.note(t, "# View"), e.note(t, "# Both")
	expired, revoked, deleted := e.note(t, "# Expired"), e.note(t, "# Revoked"), e.note(t, "# Deleted")
	e.note(t, "# Private")
	later, past := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)

	share := func(n *notes.Note, edit bool, expires *time.Time) string {
		t.Helper()
		f := e.store.ShareNote
		if edit {
			f = e.store.ShareNoteEdit
		}
		tok, err := f(ctx, n.ID, expires, "")
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	share(deleted, false, nil)
	if err := e.store.DeleteNote(ctx, deleted.ID); err != nil {
		t.Fatal(err)
	}
	// Up to date with every write; sharing is not one.
	changes, err := e.store.NoteChanges(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	var latest int64
	for _, n := range changes {
		latest = max(latest, n.Seq)
	}
	tokens := []string{share(view, false, nil), share(both, false, nil), share(both, true, &later)}
	share(expired, false, &past)
	share(expired, true, &past)
	share(revoked, false, nil)
	if err := e.store.UnshareNote(ctx, revoked.ID); err != nil {
		t.Fatal(err)
	}

	for _, since := range []int64{0, latest} {
		got, body := e.changesShared(t, since)
		if len(got) != 2 {
			t.Fatalf("since %d: shared = %+v, want View and Both", since, got)
		}
		if got[0] != (notes.ShareMarks{ID: view.ID, View: true}) {
			t.Errorf("since %d: View is listed as %+v", since, got[0])
		}
		b := got[1]
		if b.ID != both.ID || !b.View || b.ViewExpiresAt != nil || !b.Edit || b.EditExpiresAt == nil || b.EditExpiresAt.Sub(later).Abs() > time.Second {
			t.Errorf("since %d: Both is listed as %+v, want its edit link to expire %v", since, b, later)
		}
		for _, secret := range append(tokens, "token", "url", "/s/", "/e/") {
			if strings.Contains(body, secret) {
				t.Errorf("since %d: the answer holds %q: %s", since, secret, body)
			}
		}
	}

	// With the web app off the links answer 404, so none is listed.
	off := &webEnv{r: newWebRouter(t, e.store, nil, &testLogger{}, nil), store: e.store}
	if got, _ := off.changesShared(t, latest); len(got) != 0 {
		t.Errorf("with the web app off shared = %+v", got)
	}
}
