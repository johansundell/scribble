package router_test

import (
	"html"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// /help is public (#229): the brand bar and the rendered help.md, with no
// note list.
func TestWebHelp_Public(t *testing.T) {
	e := newWebEnv(t)
	w := e.do(get("/help"))
	body := w.Body.String()
	wantBody(t, w, http.StatusOK,
		"<title>Help – Scribble</title>",
		`<a class="app-home" href="/"`,
		`<main class="shared help">`,
		// The sections, in order.
		"Notes basics", "Formatting", "Links", "Images", "Links to notes",
		"Project tags", "HTML", "Keyboard shortcuts", "Code blocks",
		// Real output from the note renderer.
		"<strong>bold</strong>", "<del>struck</del>", `<a href="https://example.com">https://example.com</a>`,
		`checked="" disabled="" type="checkbox"`, "<table>",
		`<a href="/title/Shopping">Shopping</a>`,
		`class="missing"`,
		`href="/?project=work"`,
		"&lt;b&gt;not bold&lt;/b&gt;",
		`<span class="nx">`, // a highlighted Go example
	)
	wantNot(t, body, `class="note-list"`, `data-shortcut="new"`, "<b>not bold</b>")
	order := []string{"Notes basics", "Formatting", "Links to notes", "Project tags", "Keyboard shortcuts", "Code blocks", "code-languages"}
	last := -1
	for _, s := range order {
		i := strings.Index(body, s)
		if i < last {
			t.Errorf("%q is out of order", s)
		}
		last = i
	}
}

var (
	languageRow = regexp.MustCompile(`<tr><th scope="row">([^<]*)</th><td>(.*?)</td></tr>`)
	codeSpan    = regexp.MustCompile(`<code>([^<]*)</code>`)
)

// The code block languages come from Chroma's registry, sorted by name, with
// their aliases (#229).
func TestWebHelp_Languages(t *testing.T) {
	e := newWebEnv(t)
	w := e.do(get("/help"))
	body := w.Body.String()
	wantBody(t, w, http.StatusOK, `<details class="code-languages" open>`)
	rows := languageRow.FindAllStringSubmatch(body, -1)
	if len(rows) < 200 {
		t.Fatalf("%d languages, want Chroma's 200+", len(rows))
	}
	var names []string
	aliases := map[string]bool{}
	for _, r := range rows {
		names = append(names, html.UnescapeString(r[1]))
		for _, a := range codeSpan.FindAllStringSubmatch(r[2], -1) {
			aliases[html.UnescapeString(a[1])] = true
		}
	}
	if !slices.IsSortedFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }) {
		t.Errorf("languages not sorted: %v", names)
	}
	for _, a := range []string{"go", "bash", "gherkin", "python"} {
		if !aliases[a] {
			t.Errorf("no alias %q", a)
		}
	}
	// File extensions are left out, and aliases differing only in case.
	wantNot(t, body, "*.go", "<code>Cucumber</code>")
}

// The empty pane: the prompt, the cheat-sheet and the link to /help (#229).
// The first-note line shows only with no notes and no filter.
func TestWebHelp_EmptyPane(t *testing.T) {
	e := newWebEnv(t)
	c := e.login(t)
	const first = "Create your first note"
	help := []string{
		"Select a note or press <kbd>n</kbd> to create one.",
		`<div class="md-help">`, "**bold**", "[[Note title]]", "#project",
		`<a class="help-link" href="/help">Full help →</a>`,
	}

	wantBody(t, e.do(get("/", c)), http.StatusOK, append(help, first)...)

	w := e.do(get("/?q=nothing", c))
	wantBody(t, w, http.StatusOK, help...)
	wantNot(t, w.Body.String(), first)

	e.note(t, "# Alpha")
	w = e.do(get("/", c))
	wantBody(t, w, http.StatusOK, help...)
	wantNot(t, w.Body.String(), first)
}
