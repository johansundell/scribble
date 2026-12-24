package gui

import (
	"fmt"
	"net/url"
	"runtime"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// The Help menu's Markdown help, Keyboard shortcuts and Full help (#281).

// helpCell is the text of a cell in a help dialog's table, in pieces of one
// style each.
type helpCell []widget.RichTextSegment

func styled(text string, style widget.RichTextStyle) helpCell {
	return helpCell{&widget.TextSegment{Text: text, Style: style}}
}

func plain(text string) helpCell  { return styled(text, widget.RichTextStyleInline) }
func strong(text string) helpCell { return styled(text, widget.RichTextStyleStrong) }
func em(text string) helpCell     { return styled(text, widget.RichTextStyleEmphasis) }
func code(text string) helpCell   { return styled(text, widget.RichTextStyleCodeInline) }

// and is c followed by more.
func (c helpCell) and(more ...helpCell) helpCell {
	for _, m := range more {
		c = append(c, m...)
	}
	return c
}

// helpRow is a row of a help dialog's table.
type helpRow [2]helpCell

// markdownRows is the Markdown help: the rows of the web app's,
// tmpl/md_help.html. A test keeps the two the same.
func markdownRows() []helpRow {
	return []helpRow{
		{strong("Type"), strong("To get")},
		{code("# Heading"), plain("a heading (the first line is the title)")},
		{code("**bold**"), strong("bold")},
		{code("_italic_"), em("italic")},
		{code("> quote"), plain("a quote")},
		{code("- item"), plain("a bulleted list")},
		{code("1. item"), plain("a numbered list")},
		{code("- [ ] task"), plain("a task list (").and(code("- [x]"), plain(" when done)"))},
		{code("[text](https://…)"), plain("a link")},
		{code("![description](image URL)"), plain("an image; or use the Image button, or drop or paste a PNG, JPEG, GIF or WebP file")},
		{code("`code`"), code("code")},
		{code("```").and(plain(" on the lines before and after")), plain("a code block")},
		{code("[[Note title]]"), plain("a link to another note")},
		{code("#project"), plain("a project tag, on any line but the title")},
	}
}

// showMarkdownHelp opens the Markdown help dialog.
func (ui *UI) showMarkdownHelp() { ui.showHelp("Markdown help", markdownRows(), "") }

// formatRows names the formatting shortcuts, those of formatKeys, in the
// toolbar's order.
var formatRows = []struct {
	name string
	keys desktop.CustomShortcut
}{
	{"Bold", boldKeys},
	{"Italic", italicKeys},
	{"Link", linkKeys},
}

// showShortcuts opens the Keyboard shortcuts dialog.
func (ui *UI) showShortcuts() {
	ui.showHelp("Keyboard shortcuts", ui.shortcutRows(),
		"To change the shortcuts that work anywhere on the computer, set SCRIBBLE_HOTKEY and SCRIBBLE_SHOW_HOTKEY in the .env file next to the program, or in the environment.")
}

// shortcutRows is the Keyboard shortcuts dialog's table. The keys are those
// the menu items have.
func (ui *UI) shortcutRows() []helpRow {
	var rows []helpRow
	heading := func(name string) { rows = append(rows, helpRow{strong(name), plain("")}) }
	add := func(action, keys string) { rows = append(rows, helpRow{plain(action), plain(keys)}) }

	heading("Anywhere on the computer")
	add("Open a new note", ui.newNoteHotkey.String())
	add("Show the window", ui.showHotkey.String())

	heading("In the app")
	var clipNames, clipKeys []string
	for _, menu := range ui.menu.Items {
		for _, item := range menu.Items {
			if item.Shortcut == nil {
				continue
			}
			name, keys := strings.TrimSuffix(item.Label, "…"), shortcutText(item.Shortcut)
			switch item.Shortcut.(type) {
			case *fyne.ShortcutCut, *fyne.ShortcutCopy, *fyne.ShortcutPaste, *fyne.ShortcutSelectAll:
				clipNames, clipKeys = append(clipNames, name), append(clipKeys, keys)
				if _, last := item.Shortcut.(*fyne.ShortcutSelectAll); last {
					add(strings.Join(clipNames, " / "), strings.Join(clipKeys, " / "))
				}
				continue
			}
			if item == ui.toggleItem {
				name = "Edit note / View note" // its label is only one of them
			}
			add(name, keys)
		}
	}

	heading("In the editor")
	for _, f := range formatRows {
		add(f.name, shortcutText(&f.keys))
	}
	add("Continue a list", keysText(0, "Enter", runtime.GOOS))
	add("Plain new line", keysText(fyne.KeyModifierShift, "Enter", runtime.GOOS))
	return rows
}

// shortcutText is the keys of shortcut s in words, such as "Ctrl+N".
func shortcutText(s fyne.Shortcut) string {
	k, ok := s.(fyne.KeyboardShortcut)
	if !ok {
		return s.ShortcutName()
	}
	return keysText(k.Mod(), string(k.Key()), runtime.GOOS)
}

// keysText is key with the modifiers mod in words, as they are called on
// goos: "Ctrl+Alt+N", or on macOS "Ctrl+Option+N".
func keysText(mod fyne.KeyModifier, key, goos string) string {
	alt, super := "Alt", "Super"
	switch goos {
	case "darwin":
		alt, super = "Option", "Cmd"
	case "windows":
		super = "Win"
	}
	var parts []string
	for _, m := range []struct {
		mod  fyne.KeyModifier
		name string
	}{
		{fyne.KeyModifierControl, "Ctrl"},
		{fyne.KeyModifierSuper, super},
		{fyne.KeyModifierAlt, alt},
		{fyne.KeyModifierShift, "Shift"},
	} {
		if mod&m.mod != 0 {
			parts = append(parts, m.name)
		}
	}
	switch lower := strings.ToLower(key); lower {
	case "return":
		key = "Enter"
	case "escape":
		key = "Esc"
	case "":
	default:
		key = strings.ToUpper(key[:1]) + key[1:]
	}
	return strings.Join(append(parts, key), "+")
}

// showHelp opens a dialog with a table of rows, and note below it if not
// empty. The table scrolls when the window is too small for it.
func (ui *UI) showHelp(title string, rows []helpRow, note string) {
	table := container.New(layout.NewFormLayout())
	for _, row := range rows {
		table.Add(widget.NewRichText(row[0]...)) // sets the column's width
		right := widget.NewRichText(row[1]...)
		right.Wrapping = fyne.TextWrapWord
		table.Add(right)
	}
	content := container.NewVBox(table)
	if note != "" {
		l := widget.NewLabel(note)
		l.Wrapping = fyne.TextWrapWord
		content.Add(l)
	}
	d := dialog.NewCustom(title, "Close", container.NewVScroll(content), ui.w)
	d.Resize(fyne.NewSize(620, 600)) // at most: Fyne keeps it inside the window
	d.Show()
}

// openFullHelp opens the server's help page in the browser.
func (ui *UI) openFullHelp() {
	u, err := url.Parse(ui.c.BaseURL + "/help")
	if err == nil {
		err = openURL(u)
	}
	if err != nil {
		ui.Status.SetText(fmt.Sprintf("The browser could not be opened: %v", err))
	}
}
