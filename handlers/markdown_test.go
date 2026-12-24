package handlers

import (
	"html"
	"net/url"
	"regexp"
	"slices"
	"testing"

	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/notes"
)

// address is a link as either app shows it: its text and where it leads.
type address struct{ text, target string }

var (
	anchorRe = regexp.MustCompile(`(?s)<a href="([^"]*)"[^>]*>(.*?)</a>`)
	tagRe    = regexp.MustCompile(`<[^>]*>`)
)

// webAddresses is the links to other sites and mail addresses the web app
// makes of body.
func webAddresses(t *testing.T, body string) []address {
	t.Helper()
	out, err := renderNote(body, func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	var found []address
	for _, m := range anchorRe.FindAllStringSubmatch(string(out), -1) {
		target := html.UnescapeString(m[1])
		if u, err := url.Parse(target); err == nil && u.Scheme != "" {
			found = append(found, address{html.UnescapeString(tagRe.ReplaceAllString(m[2], "")), target})
		}
	}
	return found
}

// desktopAddresses is the same for the desktop app.
func desktopAddresses(body string) []address {
	md := notes.LinkifyAddressesForView(notes.LinkifyProjectsForView(notes.LinkifyForView(body)))
	var found []address
	var walk func([]widget.RichTextSegment)
	walk = func(segs []widget.RichTextSegment) {
		for _, s := range segs {
			switch s := s.(type) {
			case *widget.HyperlinkSegment:
				if s.URL == nil {
					found = append(found, address{s.Text, "nowhere"})
				} else if s.URL.Scheme != "note" && s.URL.Scheme != "project" {
					found = append(found, address{s.Text, s.URL.String()})
				}
			case *widget.TableSegment:
				for _, row := range append([][][]widget.RichTextSegment{s.Headers}, s.Rows...) {
					for _, cell := range row {
						walk(cell)
					}
				}
			case interface {
				Segments() []widget.RichTextSegment
			}:
				walk(s.Segments())
			}
		}
	}
	walk(widget.NewRichTextFromMarkdown(md).Segments)
	return found
}

// The desktop app links the bare addresses the web app does (#284).
func TestDesktopLinksTheAddressesTheWebAppDoes(t *testing.T) {
	site := address{"https://example.com", "https://example.com"}
	www := address{"www.example.com", "http://www.example.com"}
	mail := address{"me@example.com", "mailto:me@example.com"}
	cases := map[string]struct {
		body string
		want []address
	}{
		"https":           {"see https://example.com now", []address{site}},
		"http":            {"http://example.com", []address{{"http://example.com", "http://example.com"}}},
		"www":             {"see www.example.com!", []address{www}},
		"email":           {"mail me@example.com.", []address{mail}},
		"email in <>":     {"mail <me@example.com>", []address{mail}},
		"email after !":   {"Hi!<me@example.com> \\!<me@example.com> \\\\!<me@example.com>", []address{mail, mail, mail}},
		"address in <>":   {"see <https://example.com>", []address{site}},
		"several":         {"https://example.com, me@example.com\nwww.example.com", []address{site, mail, www}},
		"twice":           {"<https://example.com> https://example.com https://example.com", []address{site, site, site}},
		"title":           {"# https://example.com", []address{site}},
		"heading":         {"T\n\n## See https://example.com", []address{site}},
		"table":           {"| https://example.com | b |\n| - | - |\n| a | me@example.com |", []address{site, mail}},
		"quote":           {"> see https://example.com\n> www.example.com", []address{site, www}},
		"list":            {"- a\n\t- https://example.com", []address{site}},
		"bold":            {"**https://example.com** and **see www.example.com**", []address{site, www}},
		"italic, struck":  {"_https://example.com_ ~~www.example.com~~", []address{site, www}},
		"in parentheses":  {"(https://x.com/a_(b))", []address{{"https://x.com/a_(b)", "https://x.com/a_(b)"}}},
		"as written":      {"https://x.com/a_b_c?a=1&copy=2", []address{{"https://x.com/a_b_c?a=1&copy=2", "https://x.com/a_b_c?a=1&copy=2"}}},
		"entity-like end": {"https://x.com/?a&copy;", []address{{"https://x.com/?a", "https://x.com/?a"}}},
		"odd characters":  {"https://x.com/~a~b~[c]!{d}^`>\"'%41;e", []address{{"https://x.com/~a~b~[c]!{d}^`>\"'%41;e", "https://x.com/~a~b~%5Bc%5D!%7Bd%7D%5E%60%3E%22'%41;e"}}},
		"odd email":       {"a_b*c`d|e&amp@example.com", []address{{"a_b*c`d|e&amp@example.com", "mailto:a_b*c%60d%7Ce&amp@example.com"}}},
		"fragment":        {"https://x.com/#home #home", []address{{"https://x.com/#home", "https://x.com/#home"}}},
		"beside a link":   {"[[Plan]] https://example.com", []address{site}},
		"after CRLF":      {"a\r\nhttps://example.com\r\nb", []address{site}},

		"ftp":           {"ftp://example.com/a", nil},
		"bad escape":    {"https://example.com/100%", nil},
		"not linked":    {"http://localhost:8080 http://127.0.0.1 HTTPS://Example.com", nil},
		"code":          {"`https://example.com`\n\n```\nhttps://example.com\n```\n\n    me@example.com", nil},
		"Markdown link": {"[https://example.com](https://example.org)", []address{{"https://example.com", "https://example.org"}}},
		"reference":     {"[a]\n\n[a]: https://example.com", []address{{"a", "https://example.com"}}},
		"[[link]]":      {"T\n\n[[https://example.com]] [[me@example.com]]", nil},
		"HTML":          {"<div>\nhttps://example.com\n</div>", nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := webAddresses(t, tc.body); !slices.Equal(got, tc.want) {
				t.Errorf("web app\n got  %q\n want %q", got, tc.want)
			}
			if got := desktopAddresses(tc.body); !slices.Equal(got, tc.want) {
				t.Errorf("desktop app\n got  %q\n want %q", got, tc.want)
			}
		})
	}
}
