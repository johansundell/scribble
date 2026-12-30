package router_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/johansundell/scribble/notes"
)

// deleted makes a note with body and deletes it.
func (e *webEnv) deleted(t *testing.T, body string) *notes.Note {
	t.Helper()
	n := e.note(t, body)
	if err := e.store.DeleteNote(context.Background(), n.ID); err != nil {
		t.Fatal(err)
	}
	return n
}

// deletedRows are the rows of the Deleted notes page in body.
func deletedRows(body string) []string {
	var rows []string
	for _, part := range strings.Split(body, `<li class="deleted-row">`)[1:] {
		row, _, _ := strings.Cut(part, "</li>")
		rows = append(rows, row)
	}
	return rows
}

func undeleteForm(n *notes.Note) url.Values {
	return url.Values{"id": {fmt.Sprint(n.ID)}}
}

func TestWebDeleted_RequireSessionAndOrigin(t *testing.T) {
	e := newWebEnv(t)
	n := e.deleted(t, "# Alpha")
	w := e.do(get("/deleted"))
	wantRedirect(t, w, "/login?next=/deleted")
	wantNot(t, w.Body.String(), "Alpha")
	wantRedirect(t, e.do(postForm("/deleted", undeleteForm(n))), "/login")

	c := e.login(t)
	req := postForm("/deleted", undeleteForm(n), c)
	req.Header.Set("Origin", "https://evil.test")
	if w := e.do(req); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin undelete = %d, want 403", w.Code)
	}
	if _, err := e.store.GetNote(context.Background(), n.ID); err == nil {
		t.Error("a refused post undeleted the note")
	}
	// The login goes on to the page.
	wantRedirect(t, e.do(get("/login?next=/deleted", c)), "/deleted")
}

func TestWebDeleted_Page(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	const empty = "No deleted notes."
	wantBody(t, e.do(get("/?project=work", c)), http.StatusOK, `href="/deleted?project=work"`, ">Deleted notes</a>")
	wantBody(t, e.do(get("/deleted", c)), http.StatusOK, "<title>Deleted notes – Scribble</title>", empty, "has-note")

	e.note(t, "# Alive")
	first, second := e.deleted(t, "# Same"), e.deleted(t, "# Same")
	last := e.deleted(t, "# <last>")
	// Every deleted note is listed whatever the filter, which the list keeps.
	for _, filter := range []string{"", "?project=work", "?q=nothing"} {
		w := e.do(get("/deleted"+filter, c))
		wantBody(t, w, http.StatusOK, "/assets/js/note.js", `action="/deleted`+filter+`"`)
		wantNot(t, w.Body.String(), empty)
		rows := deletedRows(w.Body.String())
		if len(rows) != 3 {
			t.Fatalf("%q: %d rows, want 3", filter, len(rows))
		}
		for i, n := range []*notes.Note{last, second, first} {
			title := strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(n.Title)
			for _, s := range []string{title, fmt.Sprintf(`name="id" value="%d"`, n.ID), "Deleted <time datetime=", ">Undelete</button>"} {
				if !strings.Contains(rows[i], s) {
					t.Errorf("%q: row %d lacks %q: %s", filter, i, s, rows[i])
				}
			}
		}
	}
}

func TestWebDeleted_Undelete(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	first, second := e.deleted(t, "# Alpha\nfirst"), e.deleted(t, "# Alpha\nsecond")
	undelete := func(n *notes.Note, notice, text string) {
		t.Helper()
		back := notePath(n) + "?project=work&undeleted=1"
		wantRedirect(t, e.do(postForm("/deleted?project=work", undeleteForm(n), c)), back)
		wantBody(t, e.do(get(back, c)), http.StatusOK, notice, text)
	}
	// The older of two with the same title can be chosen; the other one then
	// finds the title taken.
	undelete(first, "Undeleted &#34;Alpha&#34;.", "first")
	undelete(second, "Undeleted &#34;Alpha&#34; (now titled &#34;Alpha (revived)&#34;).", "second")
	wantNot(t, e.do(get(notePath(second), c)).Body.String(), "Undeleted")

	// Once the note has changed, or if it was never deleted, no notice.
	if _, err := e.store.UpdateNote(context.Background(), first.ID, "# Alpha\nchanged", 0); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*notes.Note{first, e.note(t, "# Beta")} {
		w := e.do(get(notePath(n)+"?undeleted=1", c))
		wantBody(t, w, http.StatusOK, n.Title)
		wantNot(t, w.Body.String(), "Undeleted")
	}

	// A live note and an unknown one.
	for _, id := range []string{fmt.Sprint(first.ID), "999"} {
		w := e.do(postForm("/deleted", url.Values{"id": {id}}, c))
		wantBody(t, w, http.StatusNotFound, "That note is no longer deleted.", "<h1>Deleted notes</h1>")
	}
	for _, form := range []url.Values{{"id": {"x"}}, {}} {
		if w := e.do(postForm("/deleted", form, c)); w.Code != http.StatusBadRequest {
			t.Errorf("POST %v = %d, want 400", form, w.Code)
		}
	}
}

// The Deleted notes page in Chrome: it fits a phone, and Undelete opens the
// note.
func TestWebDeletedBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	title := "A deleted note with a very long title that cannot fit on one phone line " + strings.Repeat("x", 60)
	for _, size := range []struct {
		name string
		w, h int
	}{{"phone", 375, 667}, {"wide", 1024, 768}} {
		t.Run(size.name, func(t *testing.T) {
			srv, ns := newBrowserServer(t, "# "+title, "# Beta")
			d := newDriver(t, wd, size.w, size.h, 1, false)
			d.login(srv)
			d.open(srv + notePath(ns[0]) + "/delete")
			d.click(`.note-form button.danger`)
			d.waitPath("/")
			d.checkPage("list")
			d.click(`[data-filtered="deleted"]`)
			d.waitPath("/deleted")
			d.checkPage("deleted notes")
			if got := d.visible(".note-list"); got != (size.name == "wide") {
				t.Errorf("note list visible = %v", got)
			}
			d.click(".deleted-row button")
			d.waitPath(notePath(ns[0]) + "?undeleted=1")
			d.wantText(".note-notice", `Undeleted "A deleted note`)
			d.checkPage("undeleted note")
		})
	}
}
