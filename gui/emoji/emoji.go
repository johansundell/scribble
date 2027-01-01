// Package emoji is an emoji picker for Fyne, with the emoji that Fyne draws
// correctly (#377).
package emoji

import (
	_ "embed"
	"slices"
	"strings"
	"sync"
	"unicode"
)

//go:generate go run ./gen

//go:embed list.txt
var list string

// Emoji is one emoji the picker offers.
type Emoji struct {
	Text string
	Name string // in English, as Unicode has it

	search string // the words of the name and the keywords, each after a space
}

// Category is one of Unicode's groups of emoji.
type Category struct {
	Name  string
	Emoji []Emoji
}

// Categories are the emoji, in Unicode's order, which ends with the flags.
// The caller must not change them.
var Categories = sync.OnceValue(func() []Category {
	var out []Category
	for line := range strings.Lines(list) {
		line = strings.TrimSuffix(line, "\n")
		if strings.HasPrefix(line, "# ") {
			continue
		}
		if name, ok := strings.CutPrefix(line, "= "); ok {
			out = append(out, Category{Name: name})
			continue
		}
		text, about, _ := strings.Cut(line, "\t")
		name, _, _ := strings.Cut(about, "\t")
		c := &out[len(out)-1]
		c.Emoji = append(c.Emoji, Emoji{Text: text, Name: name, search: " " + strings.Join(words(about), " ")})
	}
	return out
})

// words are the words in s, in lower case.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Search finds the emoji where each word of query starts a word of the name
// or a keyword.
func Search(query string) []Emoji {
	want := words(query)
	if len(want) == 0 {
		return nil
	}
	var out []Emoji
	for _, c := range Categories() {
		for _, e := range c.Emoji {
			if !slices.ContainsFunc(want, func(w string) bool { return !strings.Contains(e.search, " "+w) }) {
				out = append(out, e)
			}
		}
	}
	return out
}
