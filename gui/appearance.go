package gui

import (
	"fmt"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/styles"
)

// themeChoices are the themes in the Appearance dialog, in its order.
var themeChoices = []struct{ name, theme string }{
	{"System", ThemeSystem},
	{"Light", ThemeLight},
	{"Dark", ThemeDark},
}

// showAppearance opens the Appearance dialog for View > Appearance… (#280).
// A click applies the theme or style at once and saves it.
func (ui *UI) showAppearance() {
	themes := widget.NewRadioGroup(nil, nil)
	themes.Horizontal, themes.Required = true, true
	for _, c := range themeChoices {
		themes.Options = append(themes.Options, c.name)
		if c.theme == ui.Appearance.Theme {
			themes.Selected = c.name
		}
	}
	themes.OnChanged = func(name string) {
		i := slices.Index(themes.Options, name)
		ui.setAppearance(Appearance{Theme: themeChoices[i].theme, Style: ui.Appearance.Style})
	}

	cards := container.NewGridWithColumns(3)
	for _, s := range styles.All {
		card := newStyleCard(ui, s)
		card.disabled = ui.Overridden.Style
		cards.Add(card)
	}

	top := container.NewVBox(themes)
	if ui.Overridden.Theme {
		themes.Disable()
		top.Add(environmentNote("FYNE_THEME"))
	}
	if ui.Overridden.Style {
		top.Add(environmentNote("SCRIBBLE_STYLE"))
	}
	d := dialog.NewCustom("Appearance", "Close", container.NewBorder(top, nil, nil, nil, container.NewVScroll(cards)), ui.w)
	d.Resize(fyne.NewSize(560, 480))
	d.Show()
}

// environmentNote says why the choice saved in the variable name can't be
// changed.
func environmentNote(name string) *widget.Label {
	l := widget.NewLabel(name + " is set in the environment, so it can't be changed here.")
	l.Wrapping = fyne.TextWrapWord
	return l
}

// setAppearance applies ap and saves it. If saving fails, ap still applies
// until the app quits.
func (ui *UI) setAppearance(ap Appearance) {
	ui.Appearance = ap
	ap.Apply(fyne.CurrentApp())
	if ui.SaveAppearance == nil {
		return
	}
	if err := ui.SaveAppearance(ap); err != nil {
		dialog.ShowError(fmt.Errorf("the choice was not saved, and applies only until Scribble quits: %w", err), ui.w)
	}
}

// styleCard is a style in the Appearance dialog: its name in its own font
// and colours, and a dot in its accent colour, ticked for the current style.
// It takes the focus, and Space or Enter picks it as a click does.
type styleCard struct {
	widget.BaseWidget
	ui       *UI
	style    styles.Style
	disabled bool
	focused  bool
}

func newStyleCard(ui *UI, s styles.Style) *styleCard {
	c := &styleCard{ui: ui, style: s}
	c.ExtendBaseWidget(c)
	return c
}

// current reports whether the card's style is the one in use.
func (c *styleCard) current() bool { return c.ui.Appearance.Style == c.style.ID }

// Tapped picks the style.
func (c *styleCard) Tapped(*fyne.PointEvent) {
	if !c.disabled {
		c.ui.setAppearance(Appearance{Theme: c.ui.Appearance.Theme, Style: c.style.ID})
	}
}

// Cursor shows whether the card can be clicked.
func (c *styleCard) Cursor() desktop.Cursor {
	if c.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// Disabled reports whether the card is greyed out. Fyne then keeps the
// focus off it.
func (c *styleCard) Disabled() bool { return c.disabled }

// Enable makes the card clickable.
func (c *styleCard) Enable() { c.disabled = false; c.Refresh() }

// Disable greys the card out.
func (c *styleCard) Disable() { c.disabled = true; c.Refresh() }

// FocusGained is called when the card gains focus.
func (c *styleCard) FocusGained() { c.focused = true; c.Refresh() }

// FocusLost is called when the card loses focus.
func (c *styleCard) FocusLost() { c.focused = false; c.Refresh() }

// TypedRune is called when a character is typed while the card has focus.
func (c *styleCard) TypedRune(rune) {}

// TypedKey is called when a key is pressed while the card has focus.
func (c *styleCard) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		c.Tapped(nil)
	}
}

// CreateRenderer provides the card's render tree.
func (c *styleCard) CreateRenderer() fyne.WidgetRenderer {
	r := &styleCardRenderer{
		c:     c,
		focus: &canvas.Rectangle{StrokeWidth: 2},
		bg:    &canvas.Rectangle{},
		name:  &canvas.Text{Text: c.style.Name},
		dot:   &canvas.Circle{},
		tick:  [2]*canvas.Line{{StrokeWidth: 2}, {StrokeWidth: 2}},
		veil:  &canvas.Rectangle{},
	}
	r.Refresh()
	return r
}

// The measures of a style card.
const (
	cardInset = 4  // from the focus ring to the card
	cardPad   = 12 // from the card's edge to what is in it
	cardDot   = 18 // the accent dot's diameter
)

type styleCardRenderer struct {
	c     *styleCard
	focus *canvas.Rectangle
	bg    *canvas.Rectangle
	name  *canvas.Text
	dot   *canvas.Circle
	tick  [2]*canvas.Line
	veil  *canvas.Rectangle // over the rest, to grey it out
}

func (r *styleCardRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.focus, r.bg, r.name, r.dot, r.tick[0], r.tick[1], r.veil}
}

func (r *styleCardRenderer) Destroy() {}

func (r *styleCardRenderer) MinSize() fyne.Size {
	name := r.name.MinSize()
	return fyne.NewSize(name.Width+cardDot+3*cardPad+2*cardInset, max(name.Height, cardDot)+2*cardPad+2*cardInset)
}

func (r *styleCardRenderer) Layout(s fyne.Size) {
	r.focus.Resize(s)
	inner := s.SubtractWidthHeight(2*cardInset, 2*cardInset)
	for _, rect := range []*canvas.Rectangle{r.bg, r.veil} {
		rect.Move(fyne.NewPos(cardInset, cardInset))
		rect.Resize(inner)
	}
	name := r.name.MinSize()
	r.name.Move(fyne.NewPos(cardInset+cardPad, (s.Height-name.Height)/2))
	r.name.Resize(name)
	dot := fyne.NewPos(s.Width-cardInset-cardPad-cardDot, (s.Height-cardDot)/2)
	r.dot.Move(dot)
	r.dot.Resize(fyne.NewSquareSize(cardDot))
	for i, l := range [][2]fyne.Position{
		{fyne.NewPos(5, 9.5), fyne.NewPos(8, 12.5)},
		{fyne.NewPos(8, 12.5), fyne.NewPos(13, 6)},
	} {
		r.tick[i].Position1, r.tick[i].Position2 = dot.Add(l[0]), dot.Add(l[1])
	}
}

// Refresh draws the card in its own style, light or dark as the app is.
func (r *styleCardRenderer) Refresh() {
	own := newLook(Appearance{Theme: r.c.ui.Appearance.Theme, Style: r.c.style.ID})
	set := fyne.CurrentApp().Settings()
	app, v := set.Theme(), set.ThemeVariant()

	r.focus.StrokeColor = app.Color(theme.ColorNamePrimary, v)
	r.focus.CornerRadius = own.palette.radius + cardInset
	r.focus.Hidden = !r.c.focused

	r.bg.FillColor = own.Color(theme.ColorNameBackground, v)
	r.bg.CornerRadius = own.palette.radius
	r.bg.StrokeColor, r.bg.StrokeWidth = own.Color(theme.ColorNameInputBorder, v), 1
	if r.c.current() {
		r.bg.StrokeColor, r.bg.StrokeWidth = own.Color(theme.ColorNamePrimary, v), 2
	}

	r.name.Color = own.Color(theme.ColorNameForeground, v)
	r.name.FontSource = own.Font(fyne.TextStyle{})
	r.name.TextSize = app.Size(theme.SizeNameText)
	r.dot.FillColor = own.Color(theme.ColorNamePrimary, v)
	for _, l := range r.tick {
		l.StrokeColor = own.Color(theme.ColorNameForegroundOnPrimary, v)
		l.Hidden = !r.c.current()
	}

	veil := shades{0xffffff, 0x000000}.in(shownVariant(set))
	veil.A = 0x99
	r.veil.FillColor = veil
	r.veil.CornerRadius = own.palette.radius
	r.veil.Hidden = !r.c.disabled

	r.Layout(r.c.Size())
	canvas.Refresh(r.c)
}
