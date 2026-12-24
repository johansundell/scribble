package gui_test

import (
	"errors"
	"html"
	"html/template"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/gui"
	"golang.design/x/hotkey"
)

// helpRows is the table of the help dialog on top of w, as HTML with the
// web's tags for the code font, bold and italic.
func helpRows(t *testing.T, w fyne.Window) [][2]string {
	t.Helper()
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("no dialog is showing")
	}
	// The table is the container that holds rich texts itself; the labels
	// and buttons have theirs inside.
	var table []fyne.CanvasObject
	for _, o := range test.LaidOutObjects(top) {
		if c, ok := o.(*fyne.Container); ok && len(c.Objects) > 0 {
			if _, ok := c.Objects[0].(*widget.RichText); ok {
				table = c.Objects
			}
		}
	}
	var cells []string
	for _, o := range table {
		var cell strings.Builder
		for _, s := range o.(*widget.RichText).Segments {
			text := s.(*widget.TextSegment)
			tag := ""
			switch style := text.Style.TextStyle; {
			case style.Monospace:
				tag = "code"
			case style.Bold:
				tag = "strong"
			case style.Italic:
				tag = "em"
			}
			if tag == "" {
				cell.WriteString(text.Text)
			} else {
				cell.WriteString("<" + tag + ">" + text.Text + "</" + tag + ">")
			}
		}
		cells = append(cells, cell.String())
	}
	if len(cells) == 0 || len(cells)%2 != 0 {
		t.Fatalf("the dialog's table has %d cells: %q", len(cells), cells)
	}
	var rows [][2]string
	for pair := range slices.Chunk(cells, 2) {
		rows = append(rows, [2]string{pair[0], pair[1]})
	}
	return rows
}

// shortcutKeys is the keys the Keyboard shortcuts dialog on top of w shows
// for each action.
func shortcutKeys(t *testing.T, w fyne.Window) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, row := range helpRows(t, w) {
		if _, twice := out[row[0]]; twice {
			t.Errorf("%q has two rows", row[0])
		}
		out[row[0]] = row[1]
	}
	return out
}

func TestMarkdownHelpHasTheWebsRows(t *testing.T) {
	var page strings.Builder
	if err := template.Must(template.ParseFiles("../tmpl/md_help.html")).ExecuteTemplate(&page, "md-help", false); err != nil {
		t.Fatal(err)
	}
	var want [][2]string
	for _, m := range regexp.MustCompile(`<tr><td>(.*?)</td><td>(.*?)</td></tr>`).FindAllStringSubmatch(page.String(), -1) {
		want = append(want, [2]string{html.UnescapeString(m[1]), html.UnescapeString(m[2])})
	}
	if len(want) != strings.Count(page.String(), "<tr>")-1 {
		t.Fatalf("read only %d rows of md_help.html", len(want))
	}

	_, w := open(t, newServer(t))
	menuItem(t, w, "Help", "Markdown help").Action()
	got := helpRows(t, w)
	if header := [2]string{"<strong>Type</strong>", "<strong>To get</strong>"}; got[0] != header {
		t.Errorf("the header is %q, want %q", got[0], header)
	}
	if got := got[1:]; !slices.Equal(got, want) {
		t.Errorf("the rows are\n%q\nwant those of tmpl/md_help.html:\n%q", got, want)
	}
	tapDialogButton(t, w, "Close")
	assertNoDialog(t, w)
}

func TestShortcutsListHasEveryShortcut(t *testing.T) {
	ui, w := open(t, newServer(t))
	ui.RegisterHotkeys("none", "none")
	menuItem(t, w, "Help", "Keyboard shortcuts").Action()
	keys := shortcutKeys(t, w)

	// A row for several items has as many keys, or one for them all.
	byItem := map[string]string{}
	for action, k := range keys {
		items, each := strings.Split(action, " / "), strings.Split(k, " / ")
		for i, item := range items {
			byItem[item] = each[min(i, len(each)-1)]
		}
	}
	for _, menu := range w.MainMenu().Items {
		for _, item := range menu.Items {
			if item.Shortcut == nil {
				continue
			}
			if want, got := gui.ShortcutTextForTest(item.Shortcut), byItem[strings.TrimSuffix(item.Label, "…")]; got != want {
				t.Errorf("%s > %s has the keys %q in the list, want %q", menu.Label, item.Label, got, want)
			}
		}
	}
	for _, key := range gui.FormatKeysForTest() {
		if want := gui.ShortcutTextForTest(&key); !slices.Contains(slices.Collect(maps.Values(byItem)), want) {
			t.Errorf("the formatting shortcut %s has no row", want)
		}
	}

	if fyne.KeyModifierShortcutDefault == fyne.KeyModifierControl {
		for action, want := range map[string]string{
			"New note":                        "Ctrl+N",
			"Settings":                        "Ctrl+,",
			"Rename":                          "F2",
			"Keyboard shortcuts":              "F1",
			"Edit note / View note":           "Ctrl+E",
			"Cut / Copy / Paste / Select all": "Ctrl+X / Ctrl+C / Ctrl+V / Ctrl+A",
			"Bold":                            "Ctrl+B",
			"Continue a list":                 "Enter",
			"Plain new line":                  "Shift+Enter",
		} {
			if keys[action] != want {
				t.Errorf("%s shows %q, want %q", action, keys[action], want)
			}
		}
	}

	// A changed key shows up by itself.
	tapDialogButton(t, w, "Close")
	menuItem(t, w, "Edit", "Find").Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyF3}
	menuItem(t, w, "Help", "Keyboard shortcuts").Action()
	if got := shortcutKeys(t, w)["Find"]; got != "F3" {
		t.Errorf("after changing Find's key, its row shows %q", got)
	}
}

func TestShortcutsListShowsTheGlobalHotkeys(t *testing.T) {
	const newNote, show = "Open a new note", "Show the window"
	alt := gui.HotkeyTextForTest("Alt+N") // Option+N on macOS
	alt = strings.TrimSuffix(alt, "+N")
	for _, c := range []struct {
		name, newSpec, showSpec string
		taken                   hotkey.Key
		wantNew, wantShow       string
	}{
		{"defaults", "", "", 0, "Ctrl+" + alt + "+N", "Ctrl+" + alt + "+S"},
		{"any spelling", " alt + control+n", "shift+CTRL+f12", 0, "Ctrl+" + alt + "+N", "Ctrl+Shift+F12"},
		{"off", "none", "OFF", 0, "Off", "Off"},
		{"taken by another app", "", "", hotkey.KeyN, "Ctrl+" + alt + "+N (not working)", "Ctrl+" + alt + "+S"},
		{"bad syntax", "Ctrl+Bogus", "n", 0, "Ctrl+Bogus (not working)", "n (not working)"},
		{"more bad syntax", "Ctrl+å", "Ctrl+Foo+N", 0, "Ctrl+å (not working)", "Ctrl+Foo+N (not working)"},
		{"the same keys", "Ctrl+Alt+N", "alt+ctrl+n", 0, "Ctrl+" + alt + "+N", "Ctrl+" + alt + "+N (not working)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Cleanup(gui.SetRegisterHotkeyForTest(func(_ []hotkey.Modifier, key hotkey.Key) (<-chan hotkey.Event, func() error, error) {
				if c.taken != 0 && key == c.taken {
					return nil, nil, errors.New("taken by another app")
				}
				return make(chan hotkey.Event), func() error { return nil }, nil
			}))
			ui, w := open(t, newServer(t))
			ui.RegisterHotkeys(c.newSpec, c.showSpec)
			menuItem(t, w, "Help", "Keyboard shortcuts").Action()
			keys := shortcutKeys(t, w)
			if keys[newNote] != c.wantNew || keys[show] != c.wantShow {
				t.Errorf("the rows show %q and %q, want %q and %q", keys[newNote], keys[show], c.wantNew, c.wantShow)
			}
			if text := shownText(w); !strings.Contains(text, "SCRIBBLE_HOTKEY") || !strings.Contains(text, "SCRIBBLE_SHOW_HOTKEY") {
				t.Errorf("the dialog doesn't say how to change the hotkeys: %q", text)
			}
		})
	}
}

func TestKeyNames(t *testing.T) {
	const ctrlKey, cmd, alt, shift = fyne.KeyModifierControl, fyne.KeyModifierSuper, fyne.KeyModifierAlt, fyne.KeyModifierShift
	for _, c := range []struct {
		goos string
		mod  fyne.KeyModifier
		key  string
		want string
	}{
		{"linux", ctrlKey, "N", "Ctrl+N"},
		{"linux", shift | ctrlKey, "K", "Ctrl+Shift+K"},
		{"linux", cmd | alt, "space", "Super+Alt+Space"},
		{"windows", cmd, "Return", "Win+Enter"},
		{"darwin", cmd, "N", "Cmd+N"},
		{"darwin", shift | cmd, "Z", "Cmd+Shift+Z"},
		{"darwin", ctrlKey | alt, "n", "Ctrl+Option+N"}, // a global hotkey keeps Ctrl
		{"darwin", 0, "F1", "F1"},
	} {
		if got := gui.KeysTextForTest(c.mod, c.key, c.goos); got != c.want {
			t.Errorf("on %s, got %q, want %q", c.goos, got, c.want)
		}
	}
}

func TestF1OpensTheShortcuts(t *testing.T) {
	c := newServer(t)
	create(t, c, "# Ideas\nfly")
	ui, w := open(t, c)
	f1 := &fyne.KeyEvent{Name: fyne.KeyF1}
	check := func(from string) {
		t.Helper()
		if len(w.Canvas().Overlays().List()) != 1 || shortcutKeys(t, w)["Keyboard shortcuts"] != "F1" {
			t.Fatalf("F1 from %s doesn't open the shortcuts", from)
		}
		w.Canvas().OnTypedKey()(f1)
		if len(w.Canvas().Overlays().List()) != 1 {
			t.Fatal("F1 opened a dialog over a dialog")
		}
		tapDialogButton(t, w, "Close")
	}

	w.Canvas().Unfocus()
	w.Canvas().OnTypedKey()(f1)
	check("nothing focused")

	clickNote(t, ui)
	w.Canvas().Focused().TypedKey(f1)
	check("the note list")

	test.Tap(ui.Project) // opens its choices and keeps the focus
	w.Canvas().Overlays().Top().Hide()
	for _, o := range w.Canvas().Overlays().List() {
		w.Canvas().Overlays().Remove(o)
	}
	if w.Canvas().Focused() != ui.Project {
		t.Fatal("clicking the project selector should focus it")
	}
	w.Canvas().Focused().TypedKey(f1)
	check("the project selector")

	w.Canvas().Focus(ui.Search)
	w.Canvas().Focused().TypedKey(f1)
	check("the search box")

	test.Tap(ui.EditToggle)
	w.Canvas().Focus(ui.Editor)
	w.Canvas().Focused().TypedKey(f1)
	check("the editor")
	if ui.Editor.Text != "# Ideas\nfly" || w.Canvas().Focused() != ui.Editor {
		t.Error("F1 changed the text or took the focus from the editor")
	}

	// F2 still belongs to the list: it must not rename while typing.
	ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyF2})
	assertNoDialog(t, w)
}

func TestFullHelpOpensTheServersHelpPage(t *testing.T) {
	c := newServer(t)
	ui, w := open(t, c)
	var opened string
	var fail error
	t.Cleanup(gui.SetOpenURLForTest(func(u *url.URL) error { opened = u.String(); return fail }))

	menuItem(t, w, "Help", "Full help").Action()
	if want := c.BaseURL + "/help"; opened != want || ui.Status.Text != "" {
		t.Errorf("opened %q with status %q, want %q and no status", opened, ui.Status.Text, want)
	}

	fail = errors.New("no browser found")
	menuItem(t, w, "Help", "Full help").Action()
	if !strings.Contains(ui.Status.Text, "browser") || !strings.Contains(ui.Status.Text, fail.Error()) {
		t.Errorf("when the browser can't be opened, the status is %q", ui.Status.Text)
	}

	opened = ""
	menuItem(t, w, "Help", "About Scribble").Action()
	menuItem(t, w, "Help", "Full help").Action()
	if opened != "" {
		t.Error("Full help opened the browser while a dialog was open")
	}
}

// In a small window the table scrolls, down to its last row, and the Close
// button stays inside the window.
func TestHelpDialogsFitASmallWindow(t *testing.T) {
	for _, label := range []string{"Markdown help", "Keyboard shortcuts"} {
		for _, shrinkFirst := range []bool{true, false} {
			_, w := openWithSpy(t, newServer(t))
			w.SetContent(widget.NewLabel("")) // which would keep the window large
			small := fyne.NewSize(420, 300)
			if shrinkFirst {
				w.Resize(small)
			}
			menuItem(t, w, "Help", label).Action()
			w.Resize(small)

			size := w.Canvas().Size()
			button := dialogButton(t, w, "Close")
			pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(button)
			if pos.X < 0 || pos.Y < 0 || pos.X+button.Size().Width > size.Width || pos.Y+button.Size().Height > size.Height {
				t.Errorf("%s: Close is at %v, size %v, in a window of %v", label, pos, button.Size(), size)
			}
			var scroll *container.Scroll
			for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
				if s, ok := o.(*container.Scroll); ok {
					scroll = s
				}
			}
			if scroll == nil {
				t.Fatalf("%s: nothing scrolls", label)
			}
			content := scroll.Content
			if content.Size().Height <= scroll.Size().Height {
				t.Errorf("%s: the table is %v high in a scroll of %v", label, content.Size().Height, scroll.Size().Height)
			}
			if content.Size().Height < content.MinSize().Height || content.Size().Width > scroll.Size().Width {
				t.Errorf("%s: the table is %v, needs %v, in a scroll of %v", label, content.Size(), content.MinSize(), scroll.Size())
			}
		}
	}
}
