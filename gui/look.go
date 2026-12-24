package gui

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/johansundell/scribble/styles"
)

// The themes an Appearance can have, as FYNE_THEME spells them.
const (
	ThemeSystem = "" // follow the computer's light or dark setting
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// Appearance is the look picked in View > Appearance… (#280).
type Appearance struct {
	Theme string // ThemeSystem, ThemeLight or ThemeDark
	Style string // the ID of one of styles.All
}

// NewAppearance is the Appearance with the saved theme and style. Anything
// but light or dark is the system's theme, and an unknown style the default.
func NewAppearance(themeName, style string) Appearance {
	if themeName != ThemeLight && themeName != ThemeDark {
		themeName = ThemeSystem
	}
	if _, ok := palettes[style]; !ok {
		style = styles.All[0].ID
	}
	return Appearance{Theme: themeName, Style: style}
}

// Apply gives all of a's windows the look ap.
func (ap Appearance) Apply(a fyne.App) { a.Settings().SetTheme(newLook(ap)) }

// The fonts Fyne doesn't have, a file for each weight: Fyne can't read the
// web app's woff2 files, nor pick a weight from a variable font.
var (
	//go:embed fonts/nunito/Nunito-Regular.ttf
	nunitoRegular []byte
	//go:embed fonts/nunito/Nunito-Bold.ttf
	nunitoBold []byte
	//go:embed fonts/nunito/Nunito-Italic.ttf
	nunitoItalic []byte
	//go:embed fonts/nunito/Nunito-BoldItalic.ttf
	nunitoBoldItalic []byte
	//go:embed fonts/source-serif/SourceSerif4-Regular.ttf
	serifRegular []byte
	//go:embed fonts/source-serif/SourceSerif4-Bold.ttf
	serifBold []byte
	//go:embed fonts/source-serif/SourceSerif4-It.ttf
	serifItalic []byte
	//go:embed fonts/source-serif/SourceSerif4-BoldIt.ttf
	serifBoldItalic []byte
)

// fontFamily is a font's files. Fyne caches a font by its resource, so each
// has only one.
type fontFamily struct{ regular, bold, italic, boldItalic fyne.Resource }

var (
	nunito = fontFamily{
		regular:    fyne.NewStaticResource("Nunito-Regular.ttf", nunitoRegular),
		bold:       fyne.NewStaticResource("Nunito-Bold.ttf", nunitoBold),
		italic:     fyne.NewStaticResource("Nunito-Italic.ttf", nunitoItalic),
		boldItalic: fyne.NewStaticResource("Nunito-BoldItalic.ttf", nunitoBoldItalic),
	}
	sourceSerif = fontFamily{
		regular:    fyne.NewStaticResource("SourceSerif4-Regular.ttf", serifRegular),
		bold:       fyne.NewStaticResource("SourceSerif4-Bold.ttf", serifBold),
		italic:     fyne.NewStaticResource("SourceSerif4-It.ttf", serifItalic),
		boldItalic: fyne.NewStaticResource("SourceSerif4-BoldIt.ttf", serifBoldItalic),
	}
)

func (f fontFamily) font(s fyne.TextStyle) fyne.Resource {
	switch {
	case s.Bold && s.Italic:
		return f.boldItalic
	case s.Bold:
		return f.bold
	case s.Italic:
		return f.italic
	}
	return f.regular
}

// editorStyle is the text style of the Markdown editor, which keeps Fyne's
// sans-serif font in every style. A look knows it by its tab width, which is
// the one Fyne uses anyway. A container.ThemeOverride can't do this: Fyne
// draws the text in the override's font but measures it, for the cursor and
// the wrapping, in the app's.
var editorStyle = fyne.TextStyle{TabWidth: 4}

// look is the Fyne theme that draws a style. Its icons, spacing and text
// sizes are Fyne's own.
type look struct {
	fyne.Theme
	palette   palette
	themeName string // Appearance.Theme
}

func newLook(ap Appearance) *look {
	return &look{Theme: theme.DefaultTheme(), palette: palettes[ap.Style], themeName: ap.Theme}
}

// variant is the variant l is drawn in while Fyne's settings say v. Fyne
// has no way to pin its own.
func (l *look) variant(v fyne.ThemeVariant) fyne.ThemeVariant {
	switch l.themeName {
	case ThemeLight:
		return theme.VariantLight
	case ThemeDark:
		return theme.VariantDark
	}
	return v
}

// shownVariant is the variant the app is drawn in: that of s, unless the
// look pins another.
func shownVariant(s fyne.Settings) fyne.ThemeVariant {
	if l, ok := s.Theme().(*look); ok {
		return l.variant(s.ThemeVariant())
	}
	return s.ThemeVariant()
}

// in is s in variant v.
func (s shades) in(v fyne.ThemeVariant) color.NRGBA {
	c := s.dark
	if v == theme.VariantLight {
		c = s.light
	}
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 0xff}
}

// The colours of what the web app has no colour for: connected, and update
// needed. They are those of its highlighted code.
var (
	successShades = shades{0x116329, 0x56d364}
	warningShades = shades{0x953800, 0xf0883e}
)

// Color draws Fyne's parts in the style's colours. Those Fyne lays over
// others, such as a hovered button's, are see-through.
func (l *look) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	v = l.variant(v)
	p := &l.palette
	over := func(s shades, alpha uint8) color.Color {
		c := s.in(v)
		c.A = alpha
		return c
	}
	// For the colours of text that styles with different fonts share, such
	// as white on the accent. Fyne caches drawn text by its colour but not
	// its font, so the text would keep the last style's font. Each font's
	// colour is see-through by a hair of its own instead.
	shared := func(s shades) color.Color { return over(s, 0xff-uint8(p.font)) }
	switch name {
	case theme.ColorNameBackground, theme.ColorNameDisabledButton, theme.ColorNameScrollBarBackground:
		return p.bg.in(v)
	case theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground,
		theme.ColorNameHeaderBackground, theme.ColorNameInnerWindowBorder, theme.ColorNameInnerWindowBorderInactive:
		return p.surface.in(v)
	case theme.ColorNameForeground:
		return p.text.in(v)
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return p.muted.in(v)
	case theme.ColorNameSeparator, theme.ColorNameInputBorder:
		return p.border.in(v)
	case theme.ColorNameButton:
		return p.hover.in(v)
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.accent.in(v)
	case theme.ColorNameForegroundOnPrimary:
		return shared(p.accentText)
	case theme.ColorNameError:
		return shared(p.err)
	case theme.ColorNameSuccess:
		return shared(successShades)
	case theme.ColorNameWarning:
		return shared(warningShades)
	case theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return shared(p.bg)
	case theme.ColorNameHover:
		return over(p.text, 0x12)
	case theme.ColorNamePressed:
		return over(p.text, 0x26)
	case theme.ColorNameFocus, theme.ColorNameSelection:
		return over(p.accent, 0x38)
	case theme.ColorNameScrollBar:
		return over(p.muted, 0x99)
	}
	return l.Theme.Color(name, v)
}

// Font is the style's font. Code, symbols and the Markdown editor keep
// Fyne's.
func (l *look) Font(s fyne.TextStyle) fyne.Resource {
	if s.Monospace || s.Symbol || s.TabWidth == editorStyle.TabWidth {
		return l.Theme.Font(s)
	}
	switch l.palette.font {
	case fontRounded:
		return nunito.font(s)
	case fontSerif:
		return sourceSerif.font(s)
	case fontMono:
		return l.Theme.Font(fyne.TextStyle{Monospace: true})
	}
	return l.Theme.Font(s)
}

// Size rounds the corners as the style does.
func (l *look) Size(name fyne.ThemeSizeName) float32 {
	r := l.palette.radius
	switch name {
	case theme.SizeNameInputRadius, theme.SizeNameButtonRadius, theme.SizeNameCardRadius,
		theme.SizeNameDialogRadius, theme.SizeNamePopupRadius, theme.SizeNameInnerWindowRadius:
		return r
	case theme.SizeNameMenuRadius:
		return r / 2
	case theme.SizeNameSelectionRadius, theme.SizeNameScrollBarRadius:
		return min(r, l.Theme.Size(name)) // small things: as round as Fyne's at most
	}
	return l.Theme.Size(name)
}
