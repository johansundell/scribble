package notes

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"unicode"

	"fyne.io/fyne/v2/widget"
)

func TestTitleOf(t *testing.T) {
	cases := map[string]string{
		"# Hello\nbody":    "Hello",
		"\n\n## Deep  \nx": "Deep",
		"Plain first line": "Plain first line",
		"":                 "",
		"   \n  \n":        "",
	}
	for in, want := range cases {
		if got := TitleOf(in); got != want {
			t.Errorf("TitleOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSetTitleKeepsHeading(t *testing.T) {
	if got := SetTitle("## Old\ntext", "New"); got != "## New\ntext" {
		t.Errorf("got %q", got)
	}
	if got := SetTitle("Old\ntext", "New"); got != "New\ntext" {
		t.Errorf("got %q", got)
	}
	// A line with only '#' marks is not the title line.
	if got := SetTitle("##\n# Old\ntext", "New"); got != "##\n# New\ntext" {
		t.Errorf("got %q", got)
	}
}

// Two strings have the same FoldKey exactly when strings.EqualFold holds.
func TestFoldKeyAgreesWithEqualFold(t *testing.T) {
	byKey := map[string]rune{}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		s := string(r)
		key := FoldKey(s)
		if !strings.EqualFold(s, key) {
			t.Fatalf("FoldKey(%q) = %q, which is another letter", s, key)
		}
		if next := string(unicode.SimpleFold(r)); FoldKey(next) != key {
			t.Fatalf("%q and %q are the same letter but have the keys %q and %q", s, next, key, FoldKey(next))
		}
		if first, ok := byKey[key]; !ok {
			byKey[key] = r
		} else if !strings.EqualFold(string(first), s) {
			t.Fatalf("%q and %q share the key %q", string(first), s, key)
		}
	}

	for _, tc := range [][2]string{
		{"Öl", "öl"}, {"École", "ÉCOLE"}, {"ΣΟΦΟΣ", "σοφος"}, {"σοφοσ", "σοφος"},
		{"Kilo", "\u212Ailo"}, {"Straße", "STRAẞE"}, {"Straße", "strasse"},
		{"é", "e\u0301"}, {"a\xff", "A\ufffd"}, {"a", "ab"}, {"", ""},
	} {
		if got, want := FoldKey(tc[0]) == FoldKey(tc[1]), strings.EqualFold(tc[0], tc[1]); got != want {
			t.Errorf("same key for %q and %q: %v, want %v", tc[0], tc[1], got, want)
		}
	}
}

func TestMatches(t *testing.T) {
	n := Note{Title: "Öl", Body: "# Öl\nÉcole, 100% ΣΟΦΟΣ"}
	for q, want := range map[string]bool{
		"": true, "öl": true, "éCOLE": true, "σοφος": true, "0%": true,
		"# ol": false, "1%0": false, "É_ole": false,
	} {
		if got := n.Matches(q); got != want {
			t.Errorf("Matches(%q) = %v, want %v", q, got, want)
		}
	}
}

func TestLinks(t *testing.T) {
	body := "see [[Foo]] and [[ bar baz ]] but not [[]] or [x]"
	got := Links(body)
	if len(got) != 2 || got[0] != "Foo" || got[1] != "bar baz" {
		t.Errorf("Links = %v", got)
	}
	if !HasLinkTo(body, "FOO") {
		t.Error("HasLinkTo should be case-insensitive")
	}
	if got := RewriteLinks(body, "foo", "Qux"); got != "see [[Qux]] and [[ bar baz ]] but not [[]] or [x]" {
		t.Errorf("RewriteLinks = %q", got)
	}
}

func TestLinkifyForView(t *testing.T) {
	cases := map[string]string{
		"go [[My Note]]":      "go [My Note](note:///My%20Note)",
		"T\n*see [[ Plan ]]*": "T\n*see [Plan](note:///Plan)*",
		"T\n| [[a/b (c)]] |":  "T\n| [a/b (c)](note:///a%2Fb%20%28c%29) |",
		"T\n[[*a* `b`]]":      "T\n[&#42;a&#42; &#96;b&#96;](note:///%2Aa%2A%20%60b%60)",
		"T\n- [ ] [[task]]":   "T\n- [ ] [task](note:///task)",
	}
	for in, want := range cases {
		if got := LinkifyForView(in); got != want {
			t.Errorf("LinkifyForView(%q)\n got  %q\n want %q", in, got, want)
		}
	}
}

func TestLinkifyForViewLeavesMarkdownIntact(t *testing.T) {
	unchanged := []string{
		"`[[code]]`",
		"``` go\n[[fenced]]\n```",
		"    [[indented]]",
		"[see [[x]]](https://example.com)",
	}
	for _, md := range unchanged {
		body := "T\n\n" + md + "\n\n[[b]]"
		want := "T\n\n" + md + "\n\n[b](note:///b)"
		if got := LinkifyForView(body); got != want {
			t.Errorf("LinkifyForView(%q)\n got  %q\n want %q", body, got, want)
		}
	}
}

func TestLinkTitleReadsBackLinkifiedTitles(t *testing.T) {
	for _, title := range []string{"Plan", "My Note", "a/b (c)", "50% #off?", "Göteborg & co"} {
		md := LinkifyForView("[[" + title + "]]")
		dest := md[strings.Index(md, "](")+2 : len(md)-1]
		u, err := url.Parse(dest)
		if err != nil {
			t.Fatalf("%q: link %q does not parse: %v", title, dest, err)
		}
		if got, ok := LinkTitle(u); !ok || got != title {
			t.Errorf("LinkTitle(%q) = %q, %v; want %q", dest, got, ok, title)
		}
	}
	u, _ := url.Parse("project://home")
	if _, ok := LinkTitle(u); ok {
		t.Error("LinkTitle accepted a project:// link")
	}
}

func TestProjects(t *testing.T) {
	cases := map[string][]string{
		"# Title\nwork on #Scribble and #home-lab today":   {"home-lab", "scribble"},
		"#Title line is skipped\n#work\n#WORK again #work": {"work"},
		"\n\n  #notitle here\nbody":                        nil,
		"T\nissue #42, url http://x.y/#anchor, a#b":        nil,
		"T\n## Heading\n# Heading\nend #a_1.":              {"a_1"},
		"T\n\t#tabbed\n#first-col":                         {"first-col", "tabbed"},
		"##\n#title-after-bare-hashes\n#tag":               {"tag"},
		"":                                                 nil,
	}
	for in, want := range cases {
		if got := Projects(in); !slices.Equal(got, want) {
			t.Errorf("Projects(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHasProject(t *testing.T) {
	body := "# Plans\nsee #Scribble"
	for _, p := range []string{"scribble", "SCRIBBLE", "#scribble"} {
		if !HasProject(body, p) {
			t.Errorf("HasProject(%q) = false", p)
		}
	}
	for _, p := range []string{"scrib", "plans", ""} {
		if HasProject(body, p) {
			t.Errorf("HasProject(%q) = true", p)
		}
	}
}

func TestLinkifyProjectsForView(t *testing.T) {
	got := LinkifyProjectsForView("# Title #x\nsee #Scribble, #42 and a#b\n#home-lab")
	want := "# Title #x\nsee [#Scribble](project://scribble), #42 and a#b\n[#home-lab](project://home-lab)"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTitleLine(t *testing.T) {
	cases := map[string]string{
		"\n\n#scribble\n":        "#scribble",
		"  #home-lab  \nbody":    "#home-lab",
		"Roadmap\n\n#scribble\n": "Roadmap",
		"##\n# Roadmap\n#x":      "# Roadmap",
		"":                       "",
	}
	for in, want := range cases {
		if got := TitleLine(in); got != want {
			t.Errorf("TitleLine(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLinkifyProjectsForViewLeavesMarkdownIntact(t *testing.T) {
	// Tags inside links, link destinations, reference definitions, code and
	// HTML stay as they are; only the plain #b is linked.
	unchanged := []string{
		"[See #home](https://example.com)",
		"[docs]( #overview)",
		"[docs](\n#overview\n)",
		"![pic #x](img.png)",
		"[ref #x][r]\n\n[r]: https://example.com",
		"[See #home]\n\n[See #home]: https://example.com",
		"[See\n#home](https://example.com)",
		"[docs]: #overview",
		"[target]:\n  #overview",
		"   [docs]: <#overview> \"title\"",
		"`#code`",
		"``` go\n#fenced\n```",
		"~~~\n#fenced\n~~~",
		"    #indented code",
		`<span title=" #x">hi</span>`,
		"_see #home_", // the regex would take the closing '_' too
	}
	for _, md := range unchanged {
		// Blank lines: definitions and indented code cannot interrupt a
		// paragraph, so right after "T" they would be plain text.
		body := "T\n\n" + md + "\n\n#b"
		want := "T\n\n" + md + "\n\n[#b](project://b)"
		if got := LinkifyProjectsForView(body); got != want {
			t.Errorf("LinkifyProjectsForView(%q)\n got  %q\n want %q", body, got, want)
		}
	}
}

func TestLinkifyProjectsForViewLinksTagsInPlainText(t *testing.T) {
	cases := map[string]string{
		// Brackets without a matching definition are plain text.
		"T\n[TODO #home]":         "T\n[TODO [#home](project://home)]",
		"T\n*see #home*":          "T\n*see [#home](project://home)*",
		"T\n## Part #home":        "T\n## Part [#home](project://home)",
		"T\n| a |\n| - |\n| #x |": "T\n| a |\n| - |\n| [#x](project://x) |",
		"T\n- [ ] #home":          "T\n- [ ] [#home](project://home)",
		"T\n- [x] do #home more":  "T\n- [x] do [#home](project://home) more",
	}
	for in, want := range cases {
		if got := LinkifyProjectsForView(in); got != want {
			t.Errorf("LinkifyProjectsForView(%q)\n got  %q\n want %q", in, got, want)
		}
	}
}

func TestLinkifyAddressesForViewLeavesTheRestAlone(t *testing.T) {
	for _, body := range []string{
		"",
		"T\nno address, a@b or #home",
		"T\n`https://example.com`",
		"T\n\n```\nhttps://example.com\n```",
		"T\n\n    https://example.com",
		"T\n[https://example.com](https://example.org)",
		"T\n[<me@example.com>](https://example.org)",
		"T\n![https://example.com](/images/a.png) ![b](https://example.com/b.png)",
		"T\n\n[a]: https://example.com",
		"T\n<https://example.com>",
		"T\nftp://example.com",
		"T\n[https://example.com](note:///https:%2F%2Fexample.com)",
		// Fyne can't show a link in a task item.
		"T\n- [ ] see https://example.com/a_b\n- [x] <me@example.com>",
	} {
		if got := LinkifyAddressesForView(body); got != body {
			t.Errorf("LinkifyAddressesForView(%q) = %q, want it unchanged", body, got)
		}
	}
}

func TestAutoLink(t *testing.T) {
	titles := []string{"Go", "Go Tips", "Shopping", "C++", "Self"}
	cases := map[string]struct{ in, want string }{
		"plain mention":       {"# T\nbuy from Shopping list", "# T\nbuy from [[Shopping]] list"},
		"longest match wins":  {"# T\nread Go Tips now", "# T\nread [[Go Tips]] now"},
		"falls back to short": {"# T\nGo Tipsy", "# T\n[[Go]] Tipsy"},
		"case-insensitive":    {"# T\nsee go tips and SHOPPING", "# T\nsee [[go tips]] and [[SHOPPING]]"},
		"word boundaries":     {"# T\nGoogle, Gopher, ago, Go_x, Go2", "# T\nGoogle, Gopher, ago, Go_x, Go2"},
		"unicode boundary":    {"# T\nGoä and Go!", "# T\nGoä and [[Go]]!"},
		"punctuated title":    {"# T\nI like C++.", "# T\nI like [[C++]]."},
		"every mention":       {"# T\nGo, then Go", "# T\n[[Go]], then [[Go]]"},
		"existing links":      {"# T\n[[Go Tips]] and [[go]] and [[Shopping list]]", "# T\n[[Go Tips]] and [[go]] and [[Shopping list]]"},
		"self link":           {"# Self\nSelf reference to Go", "# Self\nSelf reference to [[Go]]"},
		"title line":          {"# Go Tips\nnothing", "# Go Tips\nnothing"},
		"urls":                {"# T\nhttps://example.com/Go and www.go.dev/Go", "# T\nhttps://example.com/Go and www.go.dev/Go"},
		"code":                {"# T\n`Go` and\n\n```\nGo\n```\n", "# T\n`Go` and\n\n```\nGo\n```\n"},
		"markdown links":      {"# T\n[Go](http://x) and <http://go>", "# T\n[Go](http://x) and <http://go>"},
		"emphasis":            {"# T\n*Go* and **Shopping**", "# T\n*[[Go]]* and **[[Shopping]]**"},
		"task item":           {"# T\n- [ ] Shopping\n- [x] Go", "# T\n- [ ] [[Shopping]]\n- [x] [[Go]]"},
		"project tag":         {"# T\n#go and #shopping-list", "# T\n#go and #shopping-list"},
		"email":               {"# T\nmail go@example.com or me@go.dev", "# T\nmail go@example.com or me@go.dev"},
		"bracketed":           {"# T\n[Go] and [Shopping]: x", "# T\n[Go] and [Shopping]: x"},
		"inside brackets":     {"# T\n[Learn Go today] then Go", "# T\n[Learn Go today] then [[Go]]"},
		"combining mark":      {"# T\nGöteborg", "# T\nGöteborg"},
		"html text":           {"# T\n<b>Go</b>", "# T\n<b>[[Go]]</b>"},
		"heading & table":     {"# T\n## Go\n| Go |\n| - |", "# T\n## [[Go]]\n| [[Go]] |\n| - |"},
	}
	for name, tc := range cases {
		if got, _ := AutoLink(tc.in, titles); got != tc.want {
			t.Errorf("%s: AutoLink(%q)\n got  %q\n want %q", name, tc.in, got, tc.want)
		}
	}
	// Email addresses with punctuation or non-ASCII text (#14).
	emailTitles := []string{"John", "École", "A", "Example", "Éric"}
	emails := map[string]struct{ in, want string }{
		"apostrophe":       {"# T\njohn.o'connor@example.com", "# T\njohn.o'connor@example.com"},
		"non-ASCII domain": {"# T\nme@école.fr", "# T\nme@école.fr"},
		"RFC 5322 punct":   {"# T\na!b@example.com", "# T\na!b@example.com"},
		"non-ASCII ending": {"# T\nx@example.рф", "# T\nx@example.рф"},
		"non-ASCII local":  {"# T\néric@example.com", "# T\néric@example.com"},
		"underscore label": {"# T\nx@foo_bar.example.com", "# T\nx@foo_bar.example.com"},
		// Quoted addresses are deliberately not protected at all.
		"quoted local": {`# T` + "\n" + `"John Doe"@example.com`, `# T` + "\n" + `"[[John]] Doe"@[[example]].com`},
	}
	for name, tc := range emails {
		if got, _ := AutoLink(tc.in, emailTitles); got != tc.want {
			t.Errorf("%s: AutoLink(%q)\n got  %q\n want %q", name, tc.in, got, tc.want)
		}
	}
	if got, n := AutoLink("# T\nGo", nil); got != "# T\nGo" || n != 0 {
		t.Errorf("no titles: got %q, %d", got, n)
	}
}

func TestAutoLinkOverlaps(t *testing.T) {
	cases := []struct {
		titles   []string
		in, want string
		n        int
	}{
		// The longest title wins even when a shorter one starts earlier.
		{[]string{"New York", "York City Hall"}, "T\nNew York City Hall", "T\nNew [[York City Hall]]", 1},
		{[]string{"A B", "B C D"}, "T\nA B C D", "T\nA [[B C D]]", 1},
		// Equal lengths: the earlier one wins; what is left can still match.
		{[]string{"A B", "B C", "C"}, "T\nA B C", "T\n[[A B]] [[C]]", 2},
		// Length is counted in characters: the Kelvin sign is 3 bytes.
		{[]string{"K A", "A BC"}, "T\nK A BC", "T\nK [[A BC]]", 1},
	}
	for _, tc := range cases {
		got, n := AutoLink(tc.in, tc.titles)
		if got != tc.want || n != tc.n {
			t.Errorf("AutoLink(%q, %q) = %q, %d; want %q, %d", tc.in, tc.titles, got, n, tc.want, tc.n)
		}
	}
}

func TestAutoLinkFoldsCase(t *testing.T) {
	// Links resolve ignoring the case of all letters, so a link keeps the
	// mention's own spelling.
	cases := map[string]struct{ title, in, want string }{
		"ascii case":   {"Straße", "T\nSTRAßE", "T\n[[STRAßE]]"},
		"sharp s":      {"Straße", "T\nSTRAẞE", "T\n[[STRAẞE]]"},
		"kelvin sign":  {"kilo", "T\nKilo", "T\n[[\u212Ailo]]"},
		"accents":      {"École", "T\nsee école", "T\nsee [[école]]"},
		"own title":    {"École", "# École\nsee École, école", "# École\nsee École, école"},
		"bad title":    {"a]]b", "T\na]]b", "T\na]]b"},
		"newline only": {"\n", "T\nx", "T\nx"},
	}
	for name, tc := range cases {
		if got, _ := AutoLink(tc.in, []string{tc.title}); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

func TestFlattenTaskItemsForView(t *testing.T) {
	cases := map[string]string{
		// Untouched cases
		"plain text without tasks": "T\n- regular bullet\n- another bullet",
		"code block with task":     "T\n```\n- [ ] **not a task**\n```",

		// Issue #11 cases
		"bold item":          "T\n- [ ] **bold** item",
		"link item":          "T\n- [ ] [a link](https://example.com) item",
		"code item":          "T\n- [ ] ``  code  `` item",
		"plain then bold":    "T\n- [ ] plain then **bold**",
		"checked bold":       "T\n- [x] **bold** item",
		"nested task":        "T\n- item\n  - [ ] **nested** task",
		"multiline task":     "T\n- [ ] first line\n  second line",
		"mixed formatting":   "T\n- [ ] *italic* and `code` and ~~strike~~",
		"autolink":           "T\n- [ ] <https://example.com> rest",
		"special characters": "T\n- [ ] *a* & <b> [c]",
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			out := FlattenTaskItemsForView(in)
			// Must never panic in Fyne's markdown renderer
			rt := widget.NewRichTextFromMarkdown(out)
			if rt == nil {
				t.Fatal("NewRichTextFromMarkdown returned nil")
			}
		})
	}

	// Verify the exact text extracted on checkboxes, including links the
	// GUI pipeline adds before flattening (#181).
	body := "# Notes\n\n- [ ] **bold** item\n- [ ] [a link](https://example.com) item\n- [ ] ``  code  `` item\n- [ ] plain then **bold**\n- [ ] see [[Brim]] #home\n"
	rewritten := FlattenTaskItemsForView(LinkifyProjectsForView(LinkifyForView(body)))
	rt := widget.NewRichTextFromMarkdown(rewritten)
	list, ok := rt.Segments[2].(*widget.ListSegment)
	if !ok {
		t.Fatalf("expected ListSegment at segment 2, got %T", rt.Segments[2])
	}
	wants := []string{
		"bold item",
		"a link item",
		"code item",
		"plain then bold",
		"see Brim #home",
	}
	for i, want := range wants {
		p := list.Items[i].(*widget.ParagraphSegment)
		cb := p.Texts[0].(*widget.CheckBoxSegment)
		if cb.Text != want {
			t.Errorf("item %d = %q, want %q", i, cb.Text, want)
		}
	}
}
