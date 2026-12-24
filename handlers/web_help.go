package handlers

import (
	"cmp"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/gin-gonic/gin"
	"github.com/johansundell/scribble/httperror"
)

// HelpPath is the help page (#229). It needs no login: it shows no notes,
// and an edit link's editor links to it.
const HelpPath = "/help"

// helpMissingTitle is the [[link]] help.md shows as one to a missing note.
const helpMissingTitle = "No such note"

// codeLanguage is a language a fenced code block can be highlighted in:
// Chroma's name for it and the aliases to type after the opening fence.
type codeLanguage struct {
	Name    string
	Aliases []string
}

// codeLanguages are the languages Chroma knows, sorted by name ignoring
// case, so the list always matches the Chroma version built in.
func codeLanguages() []codeLanguage {
	var langs []codeLanguage
	for _, l := range lexers.GlobalLexerRegistry.Lexers {
		cfg := l.Config()
		// Chroma looks aliases up ignoring case, so "Cucumber" after
		// "cucumber" is noise.
		var aliases []string
		for _, a := range cfg.Aliases {
			if !slices.ContainsFunc(aliases, func(b string) bool { return strings.EqualFold(a, b) }) {
				aliases = append(aliases, a)
			}
		}
		langs = append(langs, codeLanguage{Name: cfg.Name, Aliases: aliases})
	}
	slices.SortFunc(langs, func(a, b codeLanguage) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Name, b.Name))
	})
	return langs
}

// helpPage is the help page's data.
type helpPage struct {
	HTML      template.HTML
	Languages []codeLanguage
}

// Help shows help.md, rendered as a note is, and the code block languages.
// Its [[links]] go where a note's do; only helpMissingTitle is missing.
func (h *Handler) Help(c *gin.Context) error {
	src, err := fs.ReadFile(h.templates, "tmpl/help.md")
	if err != nil {
		return httperror.ReturnWithHTTPStatus(fmt.Errorf("help: %w", err), http.StatusInternalServerError)
	}
	exists := func(title string) bool { return title != helpMissingTitle }
	out, err := renderMarkdown(string(src), exists, func(path string) string { return path })
	if err != nil {
		return httperror.ReturnWithHTTPStatus(err, http.StatusInternalServerError)
	}
	return h.renderPublic(c, http.StatusOK, helpPage{HTML: out, Languages: codeLanguages()}, "tmpl/help.html", "tmpl/look.html")
}
