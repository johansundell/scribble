package emoji_test

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/johansundell/scribble/gui/emoji"
	"github.com/johansundell/scribble/gui/emoji/internal/drawn"
)

func texts(list []emoji.Emoji) []string {
	var out []string
	for _, e := range list {
		out = append(out, e.Text)
	}
	return out
}

func TestCategories(t *testing.T) {
	var names, all []string
	for _, c := range emoji.Categories() {
		names = append(names, c.Name)
		all = append(all, texts(c.Emoji)...)
	}
	want := []string{"Smileys & Emotion", "People & Body", "Animals & Nature", "Food & Drink", "Travel & Places", "Activities", "Objects", "Symbols", "Flags"}
	if !slices.Equal(names, want) {
		t.Errorf("categories %q, want %q", names, want)
	}
	if len(all) < 1200 {
		t.Errorf("only %d emoji", len(all))
	}
	for _, e := range []string{"😀", "👍", "🎉", "🍕", "❤️", "🇸🇪"} {
		if !slices.Contains(all, e) {
			t.Errorf("%s is missing", e)
		}
	}
	// 🥳 is not in the font, ⚡ is drawn as nothing, half of 💧 is cut off,
	// and 🏴‍☠️ is drawn as two pictures.
	for _, e := range []string{"🥳", "⚡", "💧", "🏴‍☠️"} {
		if slices.Contains(all, e) {
			t.Errorf("%s is offered, but the app can't draw it", e)
		}
	}
	for i, e := range all {
		if slices.Contains(all[:i], e) {
			t.Errorf("%s is there twice", e)
		}
		if strings.ContainsAny(e, "\U0001F3FB\U0001F3FC\U0001F3FD\U0001F3FE\U0001F3FF") {
			t.Errorf("%s has a skin tone", e)
		}
	}
}

// The font has every emoji in the list, and each is drawn as one whole
// picture. When this fails after an update of Fyne, run the generator.
func TestEveryEmojiIsDrawn(t *testing.T) {
	test.NewTempApp(t)
	for _, c := range emoji.Categories() {
		for _, e := range c.Emoji {
			if p := drawn.Problem(e.Text); p != "" {
				t.Errorf("%s %s: %s", e.Text, e.Name, p)
			}
		}
	}
}

func TestSearch(t *testing.T) {
	for _, tc := range []struct{ query, want string }{
		{"celebrate", "🎉"}, // a keyword
		{"party popper", "🎉"},
		{"POPP", "🎉"},
		{"popper celebrate", "🎉"}, // a name and a keyword
		{"sweden", "🇸🇪"},
		{"thumbs-up", "👍"},
	} {
		if got := texts(emoji.Search(tc.query)); !slices.Contains(got, tc.want) {
			t.Errorf("Search(%q) = %q, without %s", tc.query, got, tc.want)
		}
	}
	for _, query := range []string{"", "  ", "!", "xyzzy", "popper sweden"} {
		if got := texts(emoji.Search(query)); len(got) != 0 {
			t.Errorf("Search(%q) = %q, want none", query, got)
		}
	}
}

func TestPicker(t *testing.T) {
	test.NewTempApp(t)
	var picked []string
	p := emoji.NewPicker(func(e string) { picked = append(picked, e) })
	w := test.NewWindow(p)
	defer w.Close()
	w.Resize(fyne.NewSize(500, 400))

	if got, want := p.Shown(), emoji.Categories()[0].Emoji; !slices.Equal(got, want) {
		t.Fatalf("starts with %q, want the smileys", texts(got))
	}
	// The same one can be picked twice in a row.
	p.Grid.Select(0)
	p.Grid.Select(0)
	p.Grid.Select(1)
	if want := []string{"😀", "😀", "😃"}; !slices.Equal(picked, want) {
		t.Errorf("picked %q, want %q", picked, want)
	}

	for i, c := range emoji.Categories() {
		if icon := p.Tabs[i].Text; !slices.Contains(texts(c.Emoji), icon) {
			t.Errorf("the tab of %s has %s, which is not in it", c.Name, icon)
		}
	}
	test.Tap(p.Tabs[8])
	if got := p.Shown(); !slices.ContainsFunc(got, func(e emoji.Emoji) bool { return e.Text == "🇸🇪" }) || p.Heading.Text != "Flags" {
		t.Errorf("the last tab shows %q under %q, want the flags", texts(got), p.Heading.Text)
	}

	test.Type(p.Search, "celebrate")
	picked = nil
	i := slices.Index(texts(p.Shown()), "🎉")
	if i < 0 {
		t.Fatalf("searching shows %q", texts(p.Shown()))
	}
	p.Grid.Select(i)
	if !slices.Equal(picked, []string{"🎉"}) {
		t.Errorf("picked %q", picked)
	}

	p.Search.SetText("xyzzy")
	if len(p.Shown()) != 0 || p.Heading.Text != "No emoji found" {
		t.Errorf("a search without hits shows %q under %q", texts(p.Shown()), p.Heading.Text)
	}
	p.Search.SetText("")
	if p.Heading.Text != "Flags" {
		t.Errorf("after the search it shows %q, want the flags again", p.Heading.Text)
	}

	// A category ends the search.
	p.Search.SetText("celebrate")
	test.Tap(p.Tabs[3])
	if p.Search.Text != "" || p.Heading.Text != "Food & Drink" || p.Shown()[0].Text != "🍇" {
		t.Errorf("search %q, %q shows %q", p.Search.Text, p.Heading.Text, texts(p.Shown())[:3])
	}
}
