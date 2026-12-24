package gui_test

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/alecthomas/chroma/v2"
	"github.com/johansundell/scribble/gui"
	"github.com/johansundell/scribble/styles"
)

// variants are the light and dark theme, in the order of light-dark().
var variants = []string{gui.ThemeLight, gui.ThemeDark}

// lookOf is the Fyne theme of style, pinned to variant.
func lookOf(variant, style string) fyne.Theme {
	return gui.LookForTest(gui.NewAppearance(variant, style))
}

func hexOf(c color.Color) string {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	return fmt.Sprintf("#%02x%02x%02x", n.R, n.G, n.B)
}

// cssStyles are the custom properties of each style in styles.css.
func cssStyles(t *testing.T) map[string]map[string]string {
	t.Helper()
	css, err := os.ReadFile("../assets/css/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^:root\[data-style="(\w+)"\],\n\[data-style="\w+"\] \{([^}]*)\}`).FindAllStringSubmatch(string(css), -1) {
		set := map[string]string{}
		for _, d := range regexp.MustCompile(`(--[\w-]+):\s*([^;]+);`).FindAllStringSubmatch(m[2], -1) {
			set[d[1]] = d[2]
		}
		out[m[1]] = set
	}
	return out
}

// The desktop app has the web app's styles, with the same colours, corners
// and kind of font.
func TestStylesMatchTheWeb(t *testing.T) {
	test.NewTempApp(t)
	css := cssStyles(t)
	if got, want := slices.Sorted(maps.Keys(css)), slices.Sorted(slices.Values(styles.IDs())); !slices.Equal(got, want) {
		t.Fatalf("styles.css has %v, the dialogs %v", got, want)
	}
	// Where each colour of a style shows in the desktop app.
	names := map[string]fyne.ThemeColorName{
		"--bg":          theme.ColorNameBackground,
		"--surface":     theme.ColorNameInputBackground,
		"--text":        theme.ColorNameForeground,
		"--muted":       theme.ColorNamePlaceHolder,
		"--border":      theme.ColorNameInputBorder,
		"--hover":       theme.ColorNameButton,
		"--accent":      theme.ColorNamePrimary,
		"--accent-text": theme.ColorNameForegroundOnPrimary,
		"--error":       theme.ColorNameError,
	}
	fonts := map[string]string{
		"var(--font-system)":  theme.DefaultTheme().Font(fyne.TextStyle{}).Name(),
		"var(--font-mono)":    theme.DefaultTheme().Font(fyne.TextStyle{Monospace: true}).Name(),
		"var(--font-rounded)": "Nunito-Regular.ttf",
		"var(--font-serif)":   "SourceSerif4-Regular.ttf",
	}
	pair := regexp.MustCompile(`^light-dark\((#[0-9a-f]{6}), (#[0-9a-f]{6})\)$`)
	for id, set := range css {
		for prop, value := range set {
			switch {
			case prop == "--font":
				if got := lookOf("", id).Font(fyne.TextStyle{}).Name(); got != fonts[value] {
					t.Errorf("%s: the font is %s, want that of %s", id, got, value)
				}
			case prop == "--radius":
				if got := fmt.Sprintf("%vpx", lookOf("", id).Size(theme.SizeNameButtonRadius)); got != value {
					t.Errorf("%s: the corners are %s, want %s", id, got, value)
				}
			case strings.HasPrefix(prop, "--alert-"): // the web app's alert about wrong login codes
			case names[prop] == "":
				t.Errorf("%s: the desktop app has no %s", id, prop)
			default:
				m := pair.FindStringSubmatch(value)
				if m == nil {
					t.Fatalf("%s: %s is %q", id, prop, value)
				}
				for i, v := range variants {
					if got := hexOf(lookOf(v, id).Color(names[prop], theme.VariantDark)); got != m[i+1] {
						t.Errorf("%s %s: %s is %s, want %s", id, v, prop, got, m[i+1])
					}
				}
			}
		}
	}
}

// onto is c laid over the opaque colour under.
func onto(under, c color.Color) color.Color {
	u, o := color.NRGBAModel.Convert(under).(color.NRGBA), color.NRGBAModel.Convert(c).(color.NRGBA)
	mix := func(a, b uint8) uint8 { return uint8((int(a)*(255-int(o.A)) + int(b)*int(o.A)) / 255) }
	return color.NRGBA{R: mix(u.R, o.R), G: mix(u.G, o.G), B: mix(u.B, o.B), A: 0xff}
}

// contrast is the WCAG contrast ratio of two opaque colours.
func contrast(a, b color.Color) float64 {
	lum := func(c color.Color) float64 {
		channel := func(v uint32) float64 {
			f := float64(v) / 0xffff
			if f <= 0.04045 {
				return f / 12.92
			}
			return math.Pow((f+0.055)/1.055, 2.4)
		}
		r, g, b, _ := c.RGBA()
		return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
	}
	la, lb := lum(a), lum(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// Every style meets WCAG AA (4.5:1) in light and dark, code colours too, and
// High contrast meets AAA (7:1) for its own colours.
func TestStylesContrast(t *testing.T) {
	test.NewTempApp(t)
	texts := []fyne.ThemeColorName{theme.ColorNameForeground, theme.ColorNamePlaceHolder, theme.ColorNameDisabled,
		theme.ColorNameHyperlink, theme.ColorNamePrimary, theme.ColorNameError}
	// Each background, and the text shown on it.
	on := map[fyne.ThemeColorName][]fyne.ThemeColorName{
		theme.ColorNameBackground:        texts,
		theme.ColorNameInputBackground:   texts,
		theme.ColorNameOverlayBackground: texts,
		theme.ColorNameMenuBackground:    texts,
		theme.ColorNameHeaderBackground:  texts,
		theme.ColorNameDisabledButton:    {theme.ColorNameDisabled},
		theme.ColorNameButton:            {theme.ColorNameForeground},
		theme.ColorNamePrimary:           {theme.ColorNameForegroundOnPrimary},
		theme.ColorNameError:             {theme.ColorNameForegroundOnError},
		theme.ColorNameSuccess:           {theme.ColorNameForegroundOnSuccess},
		theme.ColorNameWarning:           {theme.ColorNameForegroundOnWarning},
	}
	// What Fyne lays over a background, under the text.
	under := []fyne.ThemeColorName{theme.ColorNameHover, theme.ColorNameFocus, theme.ColorNameSelection}
	for _, id := range styles.IDs() {
		for _, v := range variants {
			l := lookOf(v, id)
			col := func(n fyne.ThemeColorName) color.Color { return l.Color(n, theme.VariantDark) }
			check := func(what string, text, bg color.Color, want float64) {
				t.Helper()
				if got := contrast(text, bg); got < want {
					t.Errorf("%s %s: %s, %s on %s, is %.2f:1, want %v:1", id, v, what, hexOf(text), hexOf(bg), got, want)
				}
			}
			own := 4.5
			if id == "contrast" {
				own = 7
			}
			for bg, names := range on {
				for _, n := range names {
					check(fmt.Sprintf("%s on %s", n, bg), col(n), col(bg), own)
				}
				if bg == theme.ColorNameDisabledButton {
					continue // it has no focus or hover
				}
				for _, o := range under {
					check(fmt.Sprintf("%s on %s under %s", names[0], bg, o), col(names[0]), onto(col(bg), col(o)), 4.5)
				}
			}
			for tt := range chroma.StandardTypes {
				fg, bg, ok := gui.CodeColorsForTest(tt, l, v == gui.ThemeDark)
				if !ok {
					continue
				}
				if bg == nil {
					bg = col(theme.ColorNameInputBackground)
				}
				check(fmt.Sprintf("code %v", tt), fg, bg, 4.5)
			}
		}
	}
}

// The system's theme shows through unless one is pinned.
func TestLookFollowsTheSystemUnlessPinned(t *testing.T) {
	test.NewTempApp(t)
	light, dark := "#f8fafc", "#0f172a"
	for _, tc := range []struct {
		theme               string
		onLight, onDarkMode string
	}{{gui.ThemeSystem, light, dark}, {gui.ThemeLight, light, light}, {gui.ThemeDark, dark, dark}} {
		l := lookOf(tc.theme, "scribble")
		if got := hexOf(l.Color(theme.ColorNameBackground, theme.VariantLight)); got != tc.onLight {
			t.Errorf("theme %q on a light system: %s, want %s", tc.theme, got, tc.onLight)
		}
		if got := hexOf(l.Color(theme.ColorNameBackground, theme.VariantDark)); got != tc.onDarkMode {
			t.Errorf("theme %q on a dark system: %s, want %s", tc.theme, got, tc.onDarkMode)
		}
	}
}

// Fyne's window driver caches drawn text by its colour and not its font, so
// two styles with different fonts must not have a text colour in common.
func TestTextColoursDifferBetweenFonts(t *testing.T) {
	test.NewTempApp(t)
	fontOf := map[color.Color]string{}
	for _, id := range styles.IDs() {
		for _, v := range variants {
			l := lookOf(v, id)
			font := l.Font(fyne.TextStyle{}).Name()
			for _, n := range []fyne.ThemeColorName{theme.ColorNameForeground, theme.ColorNamePlaceHolder, theme.ColorNameDisabled,
				theme.ColorNameHyperlink, theme.ColorNamePrimary, theme.ColorNameError, theme.ColorNameSuccess, theme.ColorNameWarning,
				theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning} {
				c := l.Color(n, theme.VariantDark)
				if other, ok := fontOf[c]; ok && other != font {
					t.Errorf("%s %s: %s is %v, which is drawn in %s and %s", id, v, n, c, font, other)
				}
				fontOf[c] = font
			}
		}
	}
}

// Each weight has a font of its own, that Fyne can read; code and the
// Markdown editor keep Fyne's fonts in every style.
func TestLookFonts(t *testing.T) {
	test.NewTempApp(t)
	base := theme.DefaultTheme()
	for _, id := range styles.IDs() {
		l := lookOf("", id)
		for _, s := range []fyne.TextStyle{{Monospace: true}, {Monospace: true, Bold: true}, {Symbol: true}, gui.EditorStyleForTest()} {
			if got, want := l.Font(s), base.Font(s); got != want {
				t.Errorf("%s: %+v is in %s, want %s", id, s, got.Name(), want.Name())
			}
		}
	}
	for _, id := range []string{"rose", "paper"} {
		l := lookOf("", id)
		seen := map[string]bool{}
		for _, s := range []fyne.TextStyle{{}, {Bold: true}, {Italic: true}, {Bold: true, Italic: true}} {
			f := l.Font(s)
			seen[f.Name()] = true
			if head := string(f.Content()[:4]); head != "\x00\x01\x00\x00" {
				t.Errorf("%s: %s is not a TrueType font", id, f.Name())
			}
		}
		if len(seen) != 4 {
			t.Errorf("%s has the fonts %v, want one per weight", id, seen)
		}
	}
	for _, dir := range []string{"nunito", "source-serif"} {
		if b, err := os.ReadFile("fonts/" + dir + "/LICENSE"); err != nil || !strings.Contains(string(b), "SIL Open Font License") {
			t.Errorf("the licence of %s is missing: %v", dir, err)
		}
	}
}
