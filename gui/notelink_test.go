package gui_test

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/johansundell/scribble/gui"
)

// linking opens note "Ideas" in edit mode with text in the editor, next to
// notes Groceries and Recipes, the cursor at the end of the text.
func linking(t *testing.T, text string) (*gui.UI, fyne.Window) {
	t.Helper()
	return editingWith(t, text, "# Groceries\nmilk", "# Recipes\nsoup")
}

// textsOf is the texts o draws.
func textsOf(o fyne.CanvasObject) []string {
	var out []string
	for _, txt := range drawnTexts(o) {
		out = append(out, txt.Text.Text)
	}
	return out
}

// pickLink opens the note picker from the editor's right-click menu.
func pickLink(t *testing.T, ui *gui.UI, w fyne.Window) {
	t.Helper()
	test.TapSecondaryAt(ui.Editor, fyne.NewPos(5, 5))
	tapMenuItem(t, w, "Link to note…")
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("Link to note… opened no dialog")
	}
}

// pickerChoices is the note titles the picker on top of w lists.
func pickerChoices(t *testing.T, w fyne.Window) []string {
	t.Helper()
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if l, ok := o.(*widget.List); ok {
			out := slices.DeleteFunc(textsOf(l), func(s string) bool { return s == "" })
			// The list keeps rows it no longer needs until it is laid out.
			return out[:min(len(out), l.Length())]
		}
	}
	t.Fatal("the dialog has no list")
	return nil
}

// pickerQuery is the picker's search field, which has the focus.
func pickerQuery(t *testing.T, w fyne.Window) fyne.Focusable {
	t.Helper()
	f := w.Canvas().Focused()
	if _, ok := f.(interface{ SelectedText() string }); !ok {
		t.Fatalf("the picker's search field has no focus, %T has", f)
	}
	return f
}

func TestEditorRightClickMenuHasLinkToNote(t *testing.T) {
	ui, w := linking(t, "fly")
	test.TapSecondaryAt(ui.Editor, fyne.NewPos(5, 5))
	got := textsOf(w.Canvas().Overlays().Top())
	for _, want := range []string{"Undo", "Redo", "Cut", "Copy", "Paste", "Select all", "Link to note…"} {
		if !slices.Contains(got, want) {
			t.Errorf("the editor's right-click menu has no %q item: %q", want, got)
		}
	}

	w.Canvas().Overlays().Top().Hide()
	test.TapSecondaryAt(ui.Search, fyne.NewPos(5, 5))
	if got := textsOf(w.Canvas().Overlays().Top()); slices.Contains(got, "Link to note…") {
		t.Errorf("the search box's right-click menu offers Link to note…: %q", got)
	}
}

func TestLinkToNoteInsertsTheChosenLinkAsOneUndo(t *testing.T) {
	ui, w := linking(t, "# Ideas\nbuy ")
	pickLink(t, ui, w)
	if got := pickerChoices(t, w); !slices.Equal(got, []string{"Recipes", "Groceries"}) {
		t.Fatalf("the picker lists %q, want the other notes", got)
	}

	test.Type(pickerQuery(t, w), "groc")
	if got := pickerChoices(t, w); !slices.Equal(got, []string{"Groceries"}) {
		t.Fatalf("typing groc left %q in the picker", got)
	}
	pickerQuery(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})

	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("Enter should close the picker")
	}
	if ui.Editor.Text != "# Ideas\nbuy [[Groceries]]" {
		t.Fatalf("editor holds %q", ui.Editor.Text)
	}
	if w.Canvas().Focused() != ui.Editor {
		t.Fatal("the editor should have the focus back")
	}
	test.Type(ui.Editor, "!")
	if ui.Editor.Text != "# Ideas\nbuy [[Groceries]]!" {
		t.Fatalf("typing after the link left %q", ui.Editor.Text)
	}

	undo := menuItem(t, w, "Edit", "Undo").Action
	undo()
	if ui.Editor.Text != "# Ideas\nbuy [[Groceries]]" {
		t.Fatalf("Undo left %q, want the link without the !", ui.Editor.Text)
	}
	undo()
	if ui.Editor.Text != "# Ideas\nbuy " {
		t.Fatalf("Undo left %q, want the link gone", ui.Editor.Text)
	}
}

func TestLinkToNoteReplacesTheSelectionItSearchesFor(t *testing.T) {
	ui, w := linking(t, "# Ideas\nsee recipes now")
	moveCursor(ui, 1, len("see recipes"))
	selectBack(ui.Editor, len("recipes"))
	pickLink(t, ui, w)

	if got := pickerChoices(t, w); !slices.Equal(got, []string{"Recipes"}) {
		t.Fatalf("the picker lists %q, want it searching for the selection", got)
	}
	dialogButton(t, w, "Link").OnTapped()
	if ui.Editor.Text != "# Ideas\nsee [[Recipes]] now" {
		t.Fatalf("editor holds %q", ui.Editor.Text)
	}
	ui.Editor.TypedShortcut(&fyne.ShortcutUndo{})
	if ui.Editor.Text != "# Ideas\nsee recipes now" {
		t.Fatalf("Ctrl+Z left %q", ui.Editor.Text)
	}
}

func TestLinkToNoteFromTheToolbar(t *testing.T) {
	for _, c := range []struct {
		name, text string
		selected   int // runes selected before the cursor, at the end
		choices    []string
		want       string // after Link
	}{
		{"no selection", "see ", 0, []string{"Recipes", "Groceries"}, "see [[Recipes]]"},
		{"selection", "see groc", 4, []string{"Groceries"}, "see [[Groceries]]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui, w := linking(t, c.text)
			selectBack(ui.Editor, c.selected)
			selected := ui.Editor.SelectedText()
			w.Canvas().Focus(ui.Search) // as a click on the button can

			formatButton(t, ui, "file").OnActivated()
			if got := pickerChoices(t, w); !slices.Equal(got, c.choices) {
				t.Fatalf("the picker lists %q, want %q", got, c.choices)
			}
			dialogButton(t, w, "Cancel").OnTapped()
			if ui.Editor.Text != c.text || ui.Editor.SelectedText() != selected {
				t.Fatalf("Cancel left %q with %q selected", ui.Editor.Text, ui.Editor.SelectedText())
			}
			if w.Canvas().Focused() != ui.Editor {
				t.Fatal("Cancel should give the editor the focus")
			}

			w.Canvas().Focus(ui.Search)
			formatButton(t, ui, "file").OnActivated()
			dialogButton(t, w, "Link").OnTapped()
			if ui.Editor.Text != c.want {
				t.Fatalf("editor holds %q, want %q", ui.Editor.Text, c.want)
			}
			if w.Canvas().Focused() != ui.Editor {
				t.Fatal("Link should give the editor the focus")
			}
		})
	}
}

// ctrlShiftK is Ctrl+Shift+K, or Cmd+Shift+K on macOS.
var ctrlShiftK = &desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}

func TestLinkToNoteFromTheEditMenu(t *testing.T) {
	for _, focus := range []string{"editor", "search box", "note list"} {
		t.Run(focus, func(t *testing.T) {
			ui, w := linking(t, "see groc")
			selectBack(ui.Editor, len("groc"))
			ui.Editor.KeyDown(shiftKey) // held, as Ctrl+Shift+K does
			switch focus {
			case "search box":
				w.Canvas().Focus(ui.Search)
			case "note list":
				w.Canvas().Focus(ui.List)
			}

			menuItem(t, w, "Edit", "Link to note…").Action()
			if got := pickerChoices(t, w); !slices.Equal(got, []string{"Groceries"}) {
				t.Fatalf("the picker lists %q, want it searching for the selection", got)
			}
			pickerQuery(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			if w.Canvas().Focused() != ui.Editor {
				t.Fatal("the editor should have the focus")
			}
			ui.Editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
			if got := ui.Editor.SelectedText(); got != "" {
				t.Errorf("Left selected %q, as if Shift were still held", got)
			}
			if ui.Editor.Text != "see [[Groceries]]" {
				t.Fatalf("editor holds %q", ui.Editor.Text)
			}
		})
	}
}

func TestLinkToNoteMenuItemWorksInEditModeOnly(t *testing.T) {
	ui, w := linking(t, "# Ideas\nfly")
	item := menuItem(t, w, "Edit", "Link to note…")
	if item.Disabled {
		t.Fatal("Link to note… is greyed out in edit mode")
	}

	test.Tap(ui.EditToggle)
	if !item.Disabled {
		t.Error("Link to note… is not greyed out in view mode")
	}
	item.Action() // the shortcut fires even so
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("Link to note… opened the picker in view mode")
	}

	test.Tap(ui.EditToggle)
	item.Action()
	item.Action() // the shortcut again, over the picker
	if n := len(w.Canvas().Overlays().List()); n != 1 {
		t.Fatalf("%d dialogs are open, want the one picker", n)
	}
}

func TestLinkToNoteIsGreyedOutWithNoNoteOpen(t *testing.T) {
	_, w := open(t, newServer(t))
	if !menuItem(t, w, "Edit", "Link to note…").Disabled {
		t.Fatal("Link to note… is not greyed out with no note open")
	}
}

func TestCtrlShiftKIsNotCtrlK(t *testing.T) {
	ui, _ := linking(t, "see ")
	ui.Editor.TypedShortcut(ctrlShiftK)
	if ui.Editor.Text != "see " {
		t.Fatalf("Ctrl+Shift+K in the editor left %q", ui.Editor.Text)
	}
	ui.Editor.TypedShortcut(ctrl(fyne.KeyK))
	if ui.Editor.Text != "see [](url)" {
		t.Fatalf("Ctrl+K left %q", ui.Editor.Text)
	}
}

func TestLinkToNoteByDoubleClick(t *testing.T) {
	ui, w := linking(t, "# Ideas\n")
	pickLink(t, ui, w)
	var row fyne.DoubleTappable
	for _, o := range test.LaidOutObjects(w.Canvas().Overlays().Top()) {
		if d, ok := o.(fyne.DoubleTappable); ok && slices.Contains(textsOf(o), "Recipes") {
			row = d
		}
	}
	if row == nil {
		t.Fatal("the picker has no Recipes row to double-click")
	}
	row.DoubleTapped(&fyne.PointEvent{})
	if ui.Editor.Text != "# Ideas\n[[Recipes]]" {
		t.Fatalf("double-clicking Recipes left %q", ui.Editor.Text)
	}
}

func TestClickingAPickerRowKeepsEnterAndEsc(t *testing.T) {
	ui, w := linking(t, "# Ideas\n")
	pickLink(t, ui, w)
	tapMenuItem(t, w, "Groceries") // a click on the row, through the window
	pickerQuery(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if ui.Editor.Text != "# Ideas\n[[Groceries]]" {
		t.Fatalf("Enter after clicking Groceries left %q", ui.Editor.Text)
	}
}

func TestLinkToNoteLeavesOutTitlesALinkCannotHold(t *testing.T) {
	ui, w := editingWith(t, "", "# Recipes\nsoup", "# Odd [1]\nx")
	pickLink(t, ui, w)
	if got := pickerChoices(t, w); !slices.Equal(got, []string{"Recipes"}) {
		t.Fatalf("the picker lists %q, want no title with brackets", got)
	}
}

func TestCancellingLinkToNoteChangesNothing(t *testing.T) {
	for _, how := range []string{"Cancel", "Esc"} {
		t.Run(how, func(t *testing.T) {
			ui, w := linking(t, "# Ideas\nsee recipes")
			selectBack(ui.Editor, len("recipes"))
			pickLink(t, ui, w)
			if how == "Cancel" {
				dialogButton(t, w, "Cancel").OnTapped()
			} else {
				pickerQuery(t, w).TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
			}
			if w.Canvas().Overlays().Top() != nil {
				t.Fatalf("%s should close the picker", how)
			}
			if ui.Editor.Text != "# Ideas\nsee recipes" || ui.Editor.SelectedText() != "recipes" {
				t.Fatalf("editor holds %q with %q selected", ui.Editor.Text, ui.Editor.SelectedText())
			}
			if w.Canvas().Focused() != ui.Editor {
				t.Fatal("the editor should have the focus back")
			}
		})
	}
}
