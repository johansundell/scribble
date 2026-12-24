package gui_test

import (
	"errors"
	"image/color"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/alecthomas/chroma/v2"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/styles"
)

// openAppearance opens View > Appearance… and returns its theme choice.
func openAppearance(t *testing.T, w fyne.Window) *widget.RadioGroup {
	t.Helper()
	menuItem(t, w, "View", "Appearance…").Action()
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("no dialog is showing")
	}
	for _, o := range test.LaidOutObjects(top) {
		if r, ok := o.(*widget.RadioGroup); ok {
			return r
		}
	}
	t.Fatal("the dialog has no theme choice")
	return nil
}

func styleCards(w fyne.Window) []gui.StyleCardForTest {
	return gui.StyleCardsForTest(test.LaidOutObjects(w.Canvas().Overlays().Top()))
}

// tapStyle clicks the card of style id.
func tapStyle(t *testing.T, w fyne.Window, id string) {
	t.Helper()
	for _, c := range styleCards(w) {
		if c.ID == id {
			test.Tap(c.Widget.(fyne.Tappable))
			return
		}
	}
	t.Fatalf("the dialog has no card for %s", id)
}

// currentStyles are the styles the dialog marks as the current one.
func currentStyles(w fyne.Window) []string {
	var out []string
	for _, c := range styleCards(w) {
		if c.Current {
			out = append(out, c.ID)
		}
	}
	return out
}

func background() string { return hexOf(theme.Color(theme.ColorNameBackground)) }

func TestAppearanceDialogAppliesAndSavesAtOnce(t *testing.T) {
	ui, w := open(t, newServer(t))
	var saved []gui.Appearance
	ui.SaveAppearance = func(ap gui.Appearance) error { saved = append(saved, ap); return nil }

	themes := openAppearance(t, w)
	if !slices.Equal(themes.Options, []string{"System", "Light", "Dark"}) || themes.Selected != "System" {
		t.Errorf("the themes are %v with %q picked, want System of System, Light, Dark", themes.Options, themes.Selected)
	}
	var ids []string
	for _, c := range styleCards(w) {
		ids = append(ids, c.ID)
	}
	if !slices.Equal(ids, styles.IDs()) {
		t.Errorf("the cards are %v, want %v", ids, styles.IDs())
	}
	if got := currentStyles(w); !slices.Equal(got, []string{"scribble"}) {
		t.Errorf("marked as current: %v, want scribble", got)
	}

	dialog := w.Canvas().Overlays().Top()
	themes.SetSelected("Light")
	if got := background(); got != "#f8fafc" {
		t.Errorf("after Light the background is %s, want Scribble's light one", got)
	}
	tapStyle(t, w, "rose")
	if got := background(); got != "#fdf0f5" {
		t.Errorf("after Rose the background is %s, want Rose's light one", got)
	}
	if got := currentStyles(w); !slices.Equal(got, []string{"rose"}) {
		t.Errorf("marked as current: %v, want rose", got)
	}
	themes.SetSelected("Dark")
	if got := background(); got != "#25121b" {
		t.Errorf("after Dark the background is %s, want Rose's dark one", got)
	}
	if w.Canvas().Overlays().Top() != dialog {
		t.Error("a choice closed the dialog or opened another")
	}
	want := []gui.Appearance{{Theme: gui.ThemeLight, Style: "scribble"}, {Theme: gui.ThemeLight, Style: "rose"}, {Theme: gui.ThemeDark, Style: "rose"}}
	if !slices.Equal(saved, want) {
		t.Errorf("saved %+v, want %+v", saved, want)
	}
	tapDialogButton(t, w, "Close")

	if themes := openAppearance(t, w); themes.Selected != "Dark" || !slices.Equal(currentStyles(w), []string{"rose"}) {
		t.Errorf("opened again, the dialog marks %s and %v", themes.Selected, currentStyles(w))
	}
}

// The cards can be picked without a mouse.
func TestStyleCardKeyboard(t *testing.T) {
	ui, w := open(t, newServer(t))
	openAppearance(t, w)
	card := styleCards(w)[3].Widget.(fyne.Focusable)
	w.Canvas().Focus(card)
	card.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
	if ui.Appearance.Style != "lavender" {
		t.Errorf("Space on the Lavender card gave %s", ui.Appearance.Style)
	}
}

// Each card has its name in its own font, on its own background, and a dot
// in its accent colour, light or dark as the app is.
func TestStyleCardsPreviewTheirStyle(t *testing.T) {
	_, w := open(t, newServer(t))
	themes := openAppearance(t, w)
	for _, tc := range []struct{ choice, variant string }{{"Light", gui.ThemeLight}, {"Dark", gui.ThemeDark}} {
		themes.SetSelected(tc.choice)
		for i, c := range styleCards(w) {
			l := lookOf(tc.variant, c.ID)
			var name *canvas.Text
			var bg, dot color.Color
			for _, o := range test.WidgetRenderer(c.Widget).Objects() {
				switch o := o.(type) {
				case *canvas.Text:
					name = o
				case *canvas.Circle:
					dot = o.FillColor
				case *canvas.Rectangle:
					if bg == nil && o.FillColor != nil {
						bg = o.FillColor
					}
				}
			}
			if name.Text != styles.All[i].Name || name.FontSource != l.Font(fyne.TextStyle{}) {
				t.Errorf("%s: the card says %q in %s", c.ID, name.Text, name.FontSource.Name())
			}
			if bg != l.Color(theme.ColorNameBackground, 0) || dot != l.Color(theme.ColorNamePrimary, 0) || name.Color != l.Color(theme.ColorNameForeground, 0) {
				t.Errorf("%s %s: the card is not in its own colours", c.ID, tc.variant)
			}
		}
	}
}

func TestAppearanceSaysWhatTheEnvironmentOverrides(t *testing.T) {
	for _, tc := range []struct {
		overridden     gui.Overridden
		notes, without string
	}{
		{gui.Overridden{}, "", "environment"},
		{gui.Overridden{Theme: true}, "FYNE_THEME", "SCRIBBLE_STYLE"},
		{gui.Overridden{Style: true}, "SCRIBBLE_STYLE", "FYNE_THEME"},
	} {
		ui, w := open(t, newServer(t))
		ui.Overridden = tc.overridden
		themes := openAppearance(t, w)
		if themes.Disabled() != tc.overridden.Theme {
			t.Errorf("%+v: the theme choice is greyed out: %v", tc.overridden, themes.Disabled())
		}
		for _, c := range styleCards(w) {
			if c.Disabled != tc.overridden.Style {
				t.Errorf("%+v: %s is greyed out: %v", tc.overridden, c.ID, c.Disabled)
			}
		}
		text := strings.Join(dialogTexts(t, w), "\n")
		if !strings.Contains(text, tc.notes) || strings.Contains(text, tc.without) {
			t.Errorf("%+v: the dialog says %q", tc.overridden, text)
		}
		tapStyle(t, w, "mint")
		if picked := ui.Appearance.Style == "mint"; picked == tc.overridden.Style {
			t.Errorf("%+v: a click on Mint picked it: %v", tc.overridden, picked)
		}
	}
}

func TestAppearanceStaysWhenSavingFails(t *testing.T) {
	ui, w := open(t, newServer(t))
	ui.SaveAppearance = func(gui.Appearance) error { return errors.New("disk is full") }
	openAppearance(t, w)
	tapStyle(t, w, "rose")

	if text := strings.Join(dialogTexts(t, w), "\n"); !strings.Contains(text, "disk is full") || !strings.Contains(text, "not saved") {
		t.Errorf("after a failed save, the dialog says %q", text)
	}
	if ui.Appearance.Style != "rose" || lookOf(ui.Appearance.Theme, "rose").Font(fyne.TextStyle{}) != theme.TextFont() {
		t.Error("a failed save undid the choice")
	}
}

// What an open note and the window show follows a theme change at once.
func TestOpenNoteFollowsTheTheme(t *testing.T) {
	ui, _ := openNote(t, goNote+"\n\n| Head | Two |\n|---|---|\n| cell | 2 |\n\n- item\n")
	for _, v := range variants {
		gui.NewAppearance(v, "ocean").Apply(fyne.CurrentApp())
		l := lookOf(v, "ocean")

		kw, _ := gui.CodeColorForTest(chroma.Keyword, v == gui.ThemeDark)
		if got := colorOf(t, ui, "func"); !sameColor(got, kw) {
			t.Errorf("%s: code is drawn in %v, want %v", v, got, kw)
		}
		if got, want := colorOf(t, ui, "item"), l.Color(theme.ColorNameForeground, 0); !sameColor(got, want) {
			t.Errorf("%s: text is drawn in %v, want %v", v, got, want)
		}
		// A table's cells and lines.
		found := map[string]bool{}
		for _, o := range objectsIn(ui.Viewer) {
			if r, ok := o.(*canvas.Rectangle); ok && r.FillColor != nil {
				found[hexOf(r.FillColor)] = true
			}
		}
		for _, n := range []fyne.ThemeColorName{theme.ColorNameBackground, theme.ColorNameHeaderBackground, theme.ColorNameInputBorder} {
			if !found[hexOf(l.Color(n, 0))] {
				t.Errorf("%s: the table has no %s in the theme's colour", v, n)
			}
		}
		if other := variants[1-slices.Index(variants, v)]; found[hexOf(lookOf(other, "ocean").Color(theme.ColorNameBackground, 0))] {
			t.Errorf("%s: the table still has the %s theme's cells", v, other)
		}
		if got, want := ui.ConnDot.FillColor, l.Color(theme.ColorNameSuccess, 0); got != want {
			t.Errorf("%s: the connection dot is %v, want %v", v, got, want)
		}
	}
}

// The toolbar's icons are drawn in the theme's text colour.
func TestToolbarIconsFollowTheTheme(t *testing.T) {
	ui, _ := openNote(t, "# Note")
	test.Tap(ui.EditToggle)
	for _, v := range variants {
		gui.NewAppearance(v, "ocean").Apply(fyne.CurrentApp())
		icon := ui.Format.Items[0].(*widget.ToolbarAction).Icon
		want := hexOf(lookOf(v, "ocean").Color(theme.ColorNameForeground, 0))
		if svg := string(icon.Content()); !strings.Contains(svg, want) {
			t.Errorf("%s: the icon is not in %s: %s", v, want, svg)
		}
	}
}

// The Markdown editor measures its text in the font it draws it in, so the
// cursor stays in place, whatever the style's font.
func TestEditorKeepsItsFont(t *testing.T) {
	ui, _ := openNote(t, "# Note")
	width := func() float32 {
		return fyne.MeasureText("The quick brown fox", theme.TextSize(), ui.Editor.TextStyle).Width
	}
	want := fyne.MeasureText("The quick brown fox", theme.TextSize(), fyne.TextStyle{}).Width
	for _, id := range []string{"rose", "paper", "terminal"} {
		gui.NewAppearance("", id).Apply(fyne.CurrentApp())
		if got := width(); got != want {
			t.Errorf("%s: the editor's text is %v wide, want %v as in Fyne's font", id, got, want)
		}
		if got := fyne.MeasureText("The quick brown fox", theme.TextSize(), fyne.TextStyle{}).Width; got == want {
			t.Errorf("%s: other text is still in Fyne's font", id)
		}
	}
}
