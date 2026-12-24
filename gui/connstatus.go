package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ConnStatus is the connection status indicator at the bottom-right of the
// window. It displays a colored dot and text ("Connecting...", "Connected",
// "Offline", "Update needed") and triggers an immediate sync when clicked.
type ConnStatus struct {
	widget.BaseWidget
	ui      *UI
	content *fyne.Container
	dot     fyne.ThemeColorName // the dot's colour
}

func newConnStatus(ui *UI) *ConnStatus {
	ui.ConnDot = canvas.NewCircle(theme.Color(theme.ColorNameDisabled))
	ui.ConnLabel = widget.NewLabel("Connecting...")
	dotBox := container.NewCenter(container.NewGridWrap(fyne.NewSize(8, 8), ui.ConnDot))
	content := container.NewHBox(dotBox, ui.ConnLabel)
	cs := &ConnStatus{ui: ui, content: content, dot: theme.ColorNameDisabled}
	cs.ExtendBaseWidget(cs)
	return cs
}

// CreateRenderer provides the widget's render tree.
func (cs *ConnStatus) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(cs.content)
}

// Refresh redraws the indicator, with the dot in the current theme's colour.
func (cs *ConnStatus) Refresh() {
	cs.ui.ConnDot.FillColor = theme.Color(cs.dot)
	cs.ui.ConnDot.Refresh()
	cs.BaseWidget.Refresh()
}

// show gives the dot the theme's colour dot and the label text.
func (cs *ConnStatus) show(dot fyne.ThemeColorName, text string) {
	cs.dot = dot
	cs.Refresh()
	cs.ui.ConnLabel.SetText(text)
}

// Tapped handles a click or tap on the indicator, triggering an immediate sync.
func (cs *ConnStatus) Tapped(*fyne.PointEvent) {
	if cs.ui != nil {
		cs.ui.retrySync()
	}
}

// Cursor shows a pointer cursor to signal that the status indicator is clickable.
func (cs *ConnStatus) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (ui *UI) setConnecting() {
	ui.ConnStatus.show(theme.ColorNameDisabled, "Connecting...")
}

func (ui *UI) setConnected() {
	ui.ConnStatus.show(theme.ColorNameSuccess, "Connected")
	ui.updateButtons() // Share, Auto-link and History need the server
}

func (ui *UI) setOffline() {
	ui.ConnStatus.show(theme.ColorNameError, "Offline")
	ui.updateButtons()
}

func (ui *UI) retrySync() {
	if ui.outdated.Load() {
		return // a too-old version never syncs again
	}
	ui.setConnecting()
	ui.Sync()
}
