package router_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

// tickOf is the form tasks.js posts for a tick on a page at revision rev.
func tickOf(task int, done bool, rev int64) url.Values {
	return url.Values{"task": {strconv.Itoa(task)}, "done": {strconv.FormatBool(done)}, "revision": {strconv.FormatInt(rev, 10)}}
}

func TestWebTick(t *testing.T) {
	e := newWebEnv(t)
	n := e.note(t, "# List\n- [ ] milk\n  - [ ] milk\n\n```\n- [ ] code\n```\n\n- [x] eggs")
	path := notePath(n) + "/task"

	// Session and origin, like every web form.
	wantRedirect(t, e.do(postForm(path, tickOf(0, true, 1))), "/login")
	c := e.login(t)
	req := postForm(path, tickOf(0, true, 1), c)
	req.Header.Set("Origin", "https://evil.test")
	if w := e.do(req); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin tick = %d, want 403", w.Code)
	}
	if got := e.get(t, n.ID); got.Revision != 1 {
		t.Fatalf("a refused request ticked: %+v", got)
	}

	// The page says where to post and which task each box is. The boxes stay
	// read-only without JavaScript.
	wantBody(t, e.do(get(notePath(n), c)), http.StatusOK,
		`data-tasks="`+path+`" data-revision="1"`, "/assets/js/tasks.js",
		`<input disabled="" type="checkbox" data-task="0"> milk`,
		`<input disabled="" type="checkbox" data-task="1"> milk`,
		`<input checked="" disabled="" type="checkbox" data-task="2"> eggs`)

	// The answer is the page, at its new revision and with the list's filter.
	w := e.do(postForm(path+"?project=work", tickOf(1, true, 1), c))
	wantBody(t, w, http.StatusOK, `data-revision="2"`, "Revision 2 (1 edit)", "History (r2)",
		`name="base_revision" value="2"`, notePath(n)+"/history?project=work")
	w = e.do(postForm(path, tickOf(2, false, 2), c))
	wantBody(t, w, http.StatusOK, `data-revision="3"`, "Revision 3 (1 edit)")
	want := "# List\n- [ ] milk\n  - [x] milk\n\n```\n- [ ] code\n```\n\n- [ ] eggs"
	if got := e.get(t, n.ID); got.Body != want {
		t.Fatalf("ticked body %q, want %q", got.Body, want)
	}

	// An outdated page saves nothing and gets the latest version.
	w = e.do(postForm(path, tickOf(0, true, 1), c))
	wantBody(t, w, http.StatusPreconditionFailed, "changed elsewhere", `data-revision="3"`, `data-task="1"> milk`)
	for name, form := range map[string]url.Values{
		"a missing task": tickOf(3, true, 3),
		"no form":        {},
		"no revision":    {"task": {"0"}, "done": {"true"}},
		"revision x":     {"task": {"0"}, "done": {"true"}, "revision": {"x"}},
		"done maybe":     {"task": {"0"}, "done": {"maybe"}, "revision": {"3"}},
	} {
		if w := e.do(postForm(path, form, c)); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d, want 400", name, w.Code)
		}
	}
	if got := e.get(t, n.ID); got.Body != want || got.Revision != 3 {
		t.Errorf("a refused tick changed the note: %+v", got)
	}
	wantBody(t, e.do(postForm("/note/999/task", tickOf(0, true, 1), c)), http.StatusNotFound, "Note not found")
}

// A task on the title line can't be ticked: only a rename changes the title.
func TestWebTick_TitleLine(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "- [ ] buy milk\n- [ ] eggs")
	wantBody(t, e.do(get(notePath(n), c)), http.StatusOK,
		`<input disabled="" type="checkbox"> buy milk`, `<input disabled="" type="checkbox" data-task="1"> eggs`)
	if w := e.do(postForm(notePath(n)+"/task", tickOf(0, true, 1), c)); w.Code != http.StatusBadRequest {
		t.Errorf("tick the title = %d, want 400", w.Code)
	}
	wantBody(t, e.do(postForm(notePath(n)+"/task", tickOf(1, true, 1), c)), http.StatusOK)
	if got := e.get(t, n.ID); got.Body != "- [ ] buy milk\n- [x] eggs" {
		t.Errorf("body %q", got.Body)
	}
}

func TestWebTick_EditLink(t *testing.T) {
	e := newWebEnv(t)
	ctx := context.Background()
	n := e.note(t, "# List\n- [ ] a\n- [ ] b")
	tok := e.shareEdit(t, n)
	path := "/e/" + tok + "/task"

	wantBody(t, e.do(get("/e/"+tok)), http.StatusOK,
		`data-tasks="`+path+`" data-revision="1"`, "/assets/js/tasks.js", `data-task="0"> a`)

	// No session and no Origin needed: the token is the key.
	req := postForm(path, tickOf(0, true, 1))
	req.Header.Del("Origin")
	w := e.do(req)
	wantBody(t, w, http.StatusOK, `data-revision="2"`)
	wantPublicHeaders(t, w)
	wantBody(t, e.do(postForm(path, tickOf(1, true, 2))), http.StatusOK, `data-revision="3"`)
	want := "# List\n- [x] a\n- [x] b"
	if got := e.get(t, n.ID); got.Body != want {
		t.Fatalf("ticked body %q, want %q", got.Body, want)
	}
	// Both are one version.
	vs, err := e.store.NoteVersions(ctx, n.ID)
	if err != nil || len(vs) != 2 || vs[0].Reason != "share-edit" {
		t.Errorf("versions %+v %v, want one share-edit", vs, err)
	}

	w = e.do(postForm(path, tickOf(0, false, 1)))
	wantBody(t, w, http.StatusPreconditionFailed, "changed elsewhere", `data-revision="3"`)
	wantPublicHeaders(t, w)

	// A link that expired or was stopped saves nothing.
	past := time.Now().Add(-time.Minute)
	if _, err := e.store.ShareNoteEdit(ctx, n.ID, &past, ""); err != nil {
		t.Fatal(err)
	}
	if w := e.do(postForm(path, tickOf(0, false, 3))); w.Code != http.StatusGone {
		t.Errorf("tick through an expired link = %d, want 410", w.Code)
	}
	if err := e.store.UnshareNoteEdit(ctx, n.ID); err != nil {
		t.Fatal(err)
	}
	if w := e.do(postForm(path, tickOf(0, false, 3))); w.Code != http.StatusNotFound {
		t.Errorf("tick through a stopped link = %d, want 404", w.Code)
	}
	if got := e.get(t, n.ID); got.Body != want || got.Revision != 3 {
		t.Errorf("a refused tick changed the note: %+v", got)
	}
}

// Only the note page and an edit link's page let tasks be ticked.
func TestWebTick_ReadOnlyElsewhere(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	n := e.note(t, "# List\n- [ ] a")
	view, err := e.store.ShareNote(context.Background(), n.ID, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	tok := e.shareEdit(t, n)
	if _, err := e.store.UpdateEditSharedNote(context.Background(), tok, "# List\n- [ ] a\n- [ ] b", 1); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/s/" + view, historyPath(n), "/e/" + tok + "/history", "/help"} {
		w := e.do(get(p, c))
		wantBody(t, w, http.StatusOK, `disabled="" type="checkbox"`)
		wantNot(t, w.Body.String(), "data-tasks", "tasks.js")
	}
	w := e.do(postForm("/preview", url.Values{"body": {"T\n- [ ] a"}}, c))
	wantBody(t, w, http.StatusOK, `disabled="" type="checkbox"`)
	wantNot(t, w.Body.String(), "data-tasks")
	if w := e.do(postForm(fmt.Sprintf("/s/%s/task", view), tickOf(0, true, 2), c)); w.Code != http.StatusNotFound {
		t.Errorf("tick through a view link = %d, want 404", w.Code)
	}
	if w := e.do(postForm("/e/"+view+"/task", tickOf(0, true, 2))); w.Code != http.StatusNotFound {
		t.Errorf("tick with a view token = %d, want 404", w.Code)
	}
	if got := e.get(t, n.ID); strings.Contains(got.Body, "[x]") {
		t.Errorf("a view link ticked: %q", got.Body)
	}
}
