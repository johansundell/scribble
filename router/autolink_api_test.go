package router_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/johansundell/scribble/notes"
)

func TestAutoLinkAPI(t *testing.T) {
	e := newWebEnv(t)
	a := e.note(t, "# Alpha\nSee Beta and beta.")
	e.note(t, "# Beta")
	type answer struct {
		Note   notes.Note `json:"note"`
		Linked int        `json:"linked"`
	}
	autolink := func(id int64, body string, status int) answer {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/notes/%d/autolink", id), strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer secret-token")
		req.Header.Set("Content-Type", "application/json")
		w := e.do(req)
		if w.Code != status {
			t.Fatalf("POST autolink %q: status %d, want %d (body %q)", body, w.Code, status, w.Body.String())
		}
		var got answer
		if status == http.StatusOK {
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("bad JSON %q: %v", w.Body.String(), err)
			}
		}
		return got
	}
	base := func(rev int64) string { return fmt.Sprintf(`{"base_revision":%d}`, rev) }

	// A stale revision or a bad request links nothing.
	autolink(a.ID, base(a.Revision+1), http.StatusPreconditionFailed)
	autolink(a.ID, `{nope`, http.StatusBadRequest)
	if n := e.get(t, a.ID); n.Revision != a.Revision {
		t.Fatalf("a refused auto-link saved: %+v", n)
	}

	got := autolink(a.ID, base(a.Revision), http.StatusOK)
	if got.Linked != 2 || got.Note.Body != "# Alpha\nSee [[Beta]] and [[beta]]." || got.Note.Revision <= a.Revision {
		t.Fatalf("auto-link answered %+v", got)
	}
	if n := e.get(t, a.ID); n.Body != got.Note.Body || n.Revision != got.Note.Revision {
		t.Errorf("stored note %+v, want the answer's %+v", n, got.Note)
	}

	// Nothing left to link: the count is 0 and there is no new revision.
	again := autolink(a.ID, base(got.Note.Revision), http.StatusOK)
	if again.Linked != 0 || again.Note.ID != a.ID || again.Note.Revision != got.Note.Revision {
		t.Errorf("second auto-link answered %+v", again)
	}

	autolink(999, base(1), http.StatusNotFound)
}
