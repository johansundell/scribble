package gui

import (
	"net/url"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// Version is the application version shown in Help > About Scribble. When it
// is "dev" or empty, the dialog falls back to the Fyne app metadata version.
var Version = "dev"

const repoURL = "https://github.com/johansundell/scribble"

// setupMenu gives the window its File, Edit, View and Help menus. The window
// runs a menu item's shortcut before the focused widget sees the key, and even
// while a dialog is open, so each action checks for that itself.
func (ui *UI) setupMenu() {
	ui.saveItem = menuItem("Save", ctrl(fyne.KeyS), ui.whenEnabled(ui.Save, ui.saveAndKeepEditing))
	ui.renameItem = menuItem("Rename…", &desktop.CustomShortcut{KeyName: fyne.KeyF2}, ui.whenEnabled(ui.Rename, ui.askRename))
	ui.deleteItem = menuItem("Delete…", nil, ui.whenEnabled(ui.Delete, ui.confirmDelete))
	ui.shareItem = menuItem("Share note…", nil, ui.whenEnabled(ui.Share, ui.showShare))
	ui.autoLinkItem = menuItem("Auto-link", nil, ui.whenEnabled(ui.AutoLink, ui.autoLink))
	ui.historyItem = menuItem("History…", nil, ui.whenEnabled(ui.History, ui.showHistory))
	ui.deletedItem = menuItem("Deleted notes…", nil, ui.unlessDialog(func() { ui.afterPaste(ui.showDeleted) }))
	ui.pinItem = menuItem("Pin note", nil, ui.unlessDialog(ui.togglePinCurrent))
	ui.noteLinkItem = menuItem("Link to note…",
		&desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}, ui.linkToNote)
	ui.toggleItem = menuItem("Edit note", ctrl(fyne.KeyE), ui.whenEnabled(ui.EditToggle, ui.toggleMode))
	ui.shortcutsItem = menuItem("Keyboard shortcuts", &desktop.CustomShortcut{KeyName: fyne.KeyF1}, ui.unlessDialog(ui.showShortcuts))
	// Our own Quit asks about unsaved changes; with it last, Fyne adds none.
	quit := menuItem("Quit", ctrl(fyne.KeyQ), ui.quit)
	quit.IsQuit = true

	clip := fyne.CurrentApp().Clipboard()
	redo := ui.forwardingItem("Redo", &fyne.ShortcutRedo{})
	if runtime.GOOS == "darwin" {
		redo.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierSuper | fyne.KeyModifierShift}
	}
	ui.menu = fyne.NewMainMenu(
		fyne.NewMenu("File",
			menuItem("New note", ctrl(fyne.KeyN), ui.OpenNewNote),
			ui.saveItem,
			fyne.NewMenuItemSeparator(),
			ui.shareItem,
			ui.pinItem,
			ui.autoLinkItem,
			ui.historyItem,
			ui.renameItem,
			ui.deleteItem,
			fyne.NewMenuItemSeparator(),
			ui.deletedItem,
			menuItem("Export notes…", nil, ui.unlessDialog(ui.askExport)),
			menuItem("Import notes…", nil, ui.unlessDialog(ui.askImport)),
			fyne.NewMenuItemSeparator(),
			menuItem("News…", nil, ui.unlessDialog(ui.showNewsDialog)),
			fyne.NewMenuItemSeparator(),
			// On macOS, Fyne moves an item labelled Settings… to the app menu.
			menuItem("Settings…", ctrl(fyne.KeyComma), ui.unlessDialog(ui.showSettings)),
			fyne.NewMenuItemSeparator(),
			quit,
		),
		fyne.NewMenu("Edit",
			ui.forwardingItem("Undo", &fyne.ShortcutUndo{}),
			redo,
			fyne.NewMenuItemSeparator(),
			ui.forwardingItem("Cut", &fyne.ShortcutCut{Clipboard: clip}),
			ui.forwardingItem("Copy", &fyne.ShortcutCopy{Clipboard: clip}),
			ui.forwardingItem("Paste", &fyne.ShortcutPaste{Clipboard: clip}),
			ui.forwardingItem("Select all", &fyne.ShortcutSelectAll{}),
			fyne.NewMenuItemSeparator(),
			menuItem("Find", ctrl(fyne.KeyF), ui.unlessDialog(func() { ui.w.Canvas().Focus(ui.Search) })),
			fyne.NewMenuItemSeparator(),
			ui.noteLinkItem,
		),
		fyne.NewMenu("View",
			ui.toggleItem,
			fyne.NewMenuItemSeparator(),
			menuItem("Appearance…", nil, ui.unlessDialog(ui.showAppearance)),
		),
		fyne.NewMenu("Help",
			menuItem("Markdown help", nil, ui.unlessDialog(ui.showMarkdownHelp)),
			ui.shortcutsItem,
			menuItem("Full help", nil, ui.unlessDialog(ui.openFullHelp)),
			fyne.NewMenuItemSeparator(),
			menuItem("About Scribble", nil, ui.unlessDialog(ui.showAbout)),
		),
	)
	ui.w.SetMainMenu(ui.menu)
	// The window only runs menu shortcuts with a modifier, so F1 and F2 are
	// caught here with nothing focused, and by the project selector, note
	// list and viewer after a click on them. The text fields catch F1.
	ui.w.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) { ui.typedKey(e) })
}

func menuItem(label string, shortcut fyne.Shortcut, action func()) *fyne.MenuItem {
	item := fyne.NewMenuItem(label, action)
	item.Shortcut = shortcut
	return item
}

func ctrl(key fyne.KeyName) fyne.Shortcut {
	return &desktop.CustomShortcut{KeyName: key, Modifier: fyne.KeyModifierShortcutDefault}
}

// forwardingItem is an Edit menu item that passes shortcut on to the
// focused text field, which no longer gets it once it is a menu shortcut.
// A field in an open dialog has the focus, so it also works there.
func (ui *UI) forwardingItem(label string, shortcut fyne.Shortcut) *fyne.MenuItem {
	return menuItem(label, shortcut, func() {
		if f, ok := ui.editTarget().(fyne.Shortcutable); ok {
			f.TypedShortcut(shortcut)
		}
	})
}

// editTarget is the widget an Edit menu item acts on: the focused one, or
// else the text field or viewer that had focus last. Clicking the menu bar
// takes the focus away before the item runs. One that is hidden or behind
// a dialog is not one the user meant.
func (ui *UI) editTarget() fyne.Focusable {
	if f := ui.w.Canvas().Focused(); f != nil || ui.dialogOpen() {
		return f
	}
	if ui.lastFocus != nil && ui.lastFocus.Visible() {
		return ui.lastFocus
	}
	return nil
}

// dialogOpen reports whether a dialog is showing over the window.
func (ui *UI) dialogOpen() bool { return ui.w.Canvas().Overlays().Top() != nil }

// unlessDialog wraps action to do nothing while a dialog is open.
func (ui *UI) unlessDialog(action func()) func() {
	return func() {
		if !ui.dialogOpen() {
			action()
		}
	}
}

// whenEnabled wraps action, the action of toolbar button b, for its menu
// item: it does nothing while b is disabled or a dialog is open. The
// item's shortcut fires even while the item is greyed out.
func (ui *UI) whenEnabled(b *widget.Button, action func()) func() {
	return ui.unlessDialog(func() { ui.run(b, action) })
}

// run runs action, that of toolbar button b, unless b is disabled. A paste
// still waiting for the clipboard goes first; it may enable Save.
func (ui *UI) run(b *widget.Button, action func()) {
	ui.afterPaste(func() {
		if !b.Disabled() {
			action()
		}
	})
}

// newToolbarButton is a toolbar button for action.
func (ui *UI) newToolbarButton(label string, action func()) *widget.Button {
	b := widget.NewButton(label, nil)
	b.OnTapped = func() { ui.run(b, action) }
	return b
}

// typedKey handles a key press that reached no widget, or one that passes
// its keys here first. It reports whether it used the key.
func (ui *UI) typedKey(e *fyne.KeyEvent) bool {
	switch e.Name {
	case fyne.KeyF1:
		ui.shortcutsItem.Action()
	case fyne.KeyF2:
		ui.renameItem.Action()
	default:
		return false
	}
	return true
}

// showAbout opens the About Scribble dialog, with the app icon beside the
// details.
func (ui *UI) showAbout() {
	var d dialog.Dialog
	var content fyne.CanvasObject = ui.aboutContent(func() {
		d.Hide()
		ui.update()
	})
	if icon := fyne.CurrentApp().Icon(); icon != nil {
		img := canvas.NewImageFromResource(icon)
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSquareSize(64))
		content = container.NewBorder(nil, nil, container.NewVBox(img), nil, content)
	}
	d = dialog.NewCustom("About Scribble", "Close", content, ui.w)
	d.Show()
}

// aboutContent is the About dialog's details, with a newer release when the
// server runs one: see offerRelease for update.
func (ui *UI) aboutContent(update func()) *fyne.Container {
	u, _ := url.Parse(repoURL)
	content := container.NewVBox(
		widget.NewLabelWithStyle("Scribble "+appVersion(), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Tomboy-inspired Markdown notes"),
		widget.NewLabel("© Johan & Isabel Sundell · MIT"),
		widget.NewHyperlink(repoURL, u),
		widget.NewLabel(ui.c.BaseURL),
	)
	if ui.newRelease != "" {
		release := widget.NewHyperlink("", nil)
		ui.offerRelease(release, update)
		content.Add(release)
	}
	return content
}

func appVersion() string {
	if (Version == "" || Version == "dev") && fyne.CurrentApp() != nil && fyne.CurrentApp().Metadata().Version != "" {
		return "v" + fyne.CurrentApp().Metadata().Version
	}
	if Version == "" {
		return "dev"
	}
	return Version
}

// updateMenu greys out and labels the menu items like their toolbar
// buttons. The window redraws its menu bar only when something changed.
func (ui *UI) updateMenu() {
	changed := false
	for item, b := range map[*fyne.MenuItem]*widget.Button{
		ui.saveItem: ui.Save, ui.renameItem: ui.Rename, ui.deleteItem: ui.Delete, ui.toggleItem: ui.EditToggle,
		ui.shareItem: ui.Share, ui.autoLinkItem: ui.AutoLink, ui.historyItem: ui.History,
	} {
		if item.Disabled != b.Disabled() {
			item.Disabled = b.Disabled()
			changed = true
		}
	}
	if label := ui.EditToggle.Text + " note"; ui.toggleItem.Label != label {
		ui.toggleItem.Label = label
		changed = true
	}
	pinLabel, pinOff := "Pin note", true
	if ui.isSaved() {
		pinLabel, pinOff = pinLabelOf(*ui.current), !ui.canPin(ui.current.ID)
	}
	if ui.pinItem.Label != pinLabel || ui.pinItem.Disabled != pinOff {
		ui.pinItem.Label, ui.pinItem.Disabled = pinLabel, pinOff
		changed = true
	}
	if off := !ui.canUndelete(); ui.deletedItem.Disabled != off {
		ui.deletedItem.Disabled = off
		changed = true
	}
	if off := !ui.Editor.Visible(); ui.noteLinkItem.Disabled != off {
		ui.noteLinkItem.Disabled = off
		changed = true
	}
	if changed {
		ui.w.SetMainMenu(ui.menu)
	}
}

// NoteList is the note list. It passes key presses to typedKey first, so F1
// and F2 work after a click on a note has focused the list.
type NoteList struct {
	widget.List
	ui *UI
}

// FocusGained is called when the list gains focus. A clicked Edit menu item
// then no longer acts on the text field or viewer that had focus before.
func (l *NoteList) FocusGained() {
	l.ui.lastFocus = nil
	l.List.FocusGained()
}

// TypedKey is called when a key is pressed while the list has focus.
func (l *NoteList) TypedKey(e *fyne.KeyEvent) {
	if !l.ui.typedKey(e) {
		l.List.TypedKey(e)
	}
}

// ProjectSelect is the project selector. It passes key presses to typedKey
// first, as NoteList does: a click on it leaves it focused.
type ProjectSelect struct {
	widget.Select
	ui *UI
}

// TypedKey is called when a key is pressed while the selector has focus.
func (s *ProjectSelect) TypedKey(e *fyne.KeyEvent) {
	if !s.ui.typedKey(e) {
		s.Select.TypedKey(e)
	}
}

// editable is a widget the Edit menu acts on: a TextField or the Viewer.
type editable interface {
	fyne.Focusable
	Visible() bool
}

// TextField is a text entry that remembers it had focus last, so a clicked
// Edit menu item still reaches it. The note editor's also edits Markdown
// (#54): the formatting shortcuts, lists that continue on Enter and smart
// paste. mdedit.go works each change out; TextField makes it.
type TextField struct {
	widget.Entry
	ui *UI

	markdown bool // the Markdown editing is on: the note editor, not the search box
	shift    bool // a Shift key is held
	// undo holds the Markdown changes, newest last, and redo the ones
	// undone. See applyEdit.
	undo, redo []undoGroup
	// pending is the paste waiting for the clipboard, nil if none.
	pending *pendingPaste
}

// undoGroup is a Markdown change that Ctrl+Z undoes as one: the text
// before and after it, and the undo steps it took Entry.
type undoGroup struct {
	before, after string
	steps         int
}

func newTextField(ui *UI) *TextField {
	f := &TextField{ui: ui}
	f.ExtendBaseWidget(f)
	return f
}

// FocusGained is called when the field gains focus.
func (f *TextField) FocusGained() {
	f.ui.lastFocus = f
	f.Entry.FocusGained()
}
