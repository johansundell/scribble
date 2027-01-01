package emoji

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// tabIcons are the emoji on the categories' tabs: ones that show well in
// any colours.
var tabIcons = []string{"😀", "👋", "🐵", "🍕", "🌍", "🎉", "📦", "✅", "🏁"}

// Picker shows the emoji by category, with a search box. A click on one,
// which takes the focus, picks it. The parts are exported so tests can use
// them as the user does.
type Picker struct {
	widget.BaseWidget
	Search  *widget.Entry
	Tabs    []*widget.Button // one per category
	Heading *widget.Label    // the category, or how the search went
	Grid    *widget.GridWrap

	category int     // the category shown when not searching
	shown    []Emoji // what Grid shows
	content  fyne.CanvasObject
}

// NewPicker is a picker that calls pick with each emoji the user picks.
func NewPicker(pick func(emoji string)) *Picker {
	p := &Picker{Search: widget.NewEntry(), Heading: widget.NewLabel("")}
	p.Search.SetPlaceHolder("Search emoji")
	p.Search.OnChanged = func(string) { p.show() }
	tabs := container.NewGridWithColumns(len(Categories()))
	for i := range Categories() {
		tab := widget.NewButton(tabIcons[i], func() {
			p.category = i
			p.Search.SetText("")
			p.show()
		})
		p.Tabs = append(p.Tabs, tab)
		tabs.Add(tab)
	}
	p.Grid = widget.NewGridWrap(
		func() int { return len(p.shown) },
		func() fyne.CanvasObject {
			cell := widget.NewLabelWithStyle("😀", fyne.TextAlignCenter, fyne.TextStyle{})
			cell.SizeName = theme.SizeNameHeadingText
			return cell
		},
		func(i widget.GridWrapItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(p.shown[i].Text) },
	)
	p.Grid.OnSelected = func(i widget.GridWrapItemID) {
		p.Grid.UnselectAll() // so the same one can be picked again
		pick(p.shown[i].Text)
	}
	p.content = container.NewBorder(container.NewVBox(p.Search, tabs, p.Heading), nil, nil, nil, p.Grid)
	p.ExtendBaseWidget(p)
	p.show()
	return p
}

// CreateRenderer provides the widget's render tree.
func (p *Picker) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(p.content) }

// Shown are the emoji that can be picked now.
func (p *Picker) Shown() []Emoji { return p.shown }

// show fills the grid with what the search finds, or with the category when
// the search box is empty.
func (p *Picker) show() {
	searching := strings.TrimSpace(p.Search.Text) != ""
	for i, tab := range p.Tabs {
		tab.Importance = widget.LowImportance
		if i == p.category && !searching {
			tab.Importance = widget.HighImportance
		}
		tab.Refresh()
	}
	c := Categories()[p.category]
	p.shown = c.Emoji
	heading := c.Name
	if searching {
		p.shown = Search(p.Search.Text)
		heading = "Search results"
		if len(p.shown) == 0 {
			heading = "No emoji found"
		}
	}
	p.Heading.SetText(heading)
	p.Grid.Refresh()
	p.Grid.ScrollToTop()
}
