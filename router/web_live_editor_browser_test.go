package router_test

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// liveNote has every kind of Markdown the live editor styles, and some it
// must leave as it is.
const liveNote = "# Live\n\nSome **bold**, *italic*, ~~gone~~, `code` and a [link](https://example.com \"tip\").\n" +
	"See [[Beta]] and [[Not there]]. #work  \nTwo  spaces, 2 \\* 3, a_b_c and <b>html</b>.\n\n" +
	"> quoted\n> twice\n\n* star\n+ plus\n  - nested\n\n1. one\n2. two\n\n- [ ] open\n- [x] done\n\n" +
	"| a | b |\n|:--|--:|\n| 1 | 2 |\n\n```go\n# not a heading **or bold** [[or a link]]\n```\n\nSetext\n---\n\n***\n\nhttps://example.com/a\n\n\n\nend"

// TestWebLiveEditorBrowser checks the live editor (#301) in Chrome: it styles
// the text without changing it, and what works on the plain editor's textarea
// works on it. It needs a WebDriver server, as TestWebPhoneBrowser does.
func TestWebLiveEditorBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, ns := newBrowserServer(t, liveNote, "# Beta\n#work", "# Typing\n")
	live, typing := srv+notePath(ns[0])+"/edit", srv+notePath(ns[2])+"/edit"

	t.Run("wide", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)

		// The text is styled, its marks are hidden and it is not changed.
		d.open(live)
		d.waitEditor("live")
		d.wantValue(liveNote)
		d.waitFor(`return document.activeElement.classList.contains("cm-content")`)
		var shown string
		d.execInto(&shown, `return document.querySelector(".cm-content").innerText`)
		for _, want := range []string{"# Live", "Some bold, italic, gone, code and a link", "See Beta and Not there.", "2 \\* 3", "• star", "# not a heading **or bold** [[or a link]]"} {
			if !strings.Contains(shown, want) {
				t.Errorf("the editor doesn't show %q:\n%s", want, shown)
			}
		}
		for sel, want := range map[string]string{
			".live-h1": "# Live", ".live-bold": "bold", ".live-italic": "italic", ".live-strike": "gone",
			".live-code": "code", ".live-link": "link", ".live-tag": "#work",
		} {
			var got string
			d.execInto(&got, `var e = document.querySelector(".live-editor `+sel+`"); return e ? e.textContent : ""`)
			if got != want {
				t.Errorf("%s = %q, want %q", sel, got, want)
			}
		}
		// The cursor on a word shows its marks.
		d.selectText("bold", 0)
		d.waitFor(`return document.querySelector(".cm-content").innerText.includes("Some **bold**, italic")`)

		// A task's box changes one character, and nothing else.
		d.click(".live-task")
		d.wantValue(strings.Replace(liveNote, "- [ ] open", "- [x] open", 1))
		d.click(".live-task")
		d.wantValue(liveNote)

		// Nothing is unsaved, so leaving doesn't ask.
		d.click(".editor-actions a.button")
		d.waitPath(notePath(ns[0]))
	})

	t.Run("typing", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		d.open(typing)
		d.waitEditor("live")
		d.waitFor(`return document.activeElement.classList.contains("cm-content")`)

		d.keys(ctrl, "\uE010", ctrl) // Ctrl+End
		d.typeText("some words")
		d.wantValue("# Typing\nsome words")

		// The toolbar and its shortcuts, and undo in one step.
		d.selectText("words", 5)
		d.click("md-bold")
		d.wantValue("# Typing\nsome **words**")
		d.waitFor(`return document.activeElement.classList.contains("cm-content")`)
		d.keys(ctrl, "z", ctrl)
		d.wantValue("# Typing\nsome words")
		d.selectText("words", 5)
		d.keys(ctrl, "i", ctrl)
		d.wantValue("# Typing\nsome _words_")
		d.keys(ctrl, "z", ctrl)

		// Enter continues a task list and ends it on an empty item.
		d.waitFor(`return document.activeElement.classList.contains("cm-content")`)
		d.keys(ctrl, "\uE010", ctrl)
		d.typeText("\n\n- [x] milk\nbread\n\nafter")
		d.wantValue("# Typing\nsome words\n\n- [x] milk\n- [ ] bread\nafter")

		// Link to note, with its shortcut.
		d.typeText(" ")
		d.keys(ctrl, shift, "k", shift, ctrl)
		d.waitFor(`return document.getElementById("note-link-dialog").open`)
		d.typeSearch("beta")
		d.closingPicker(func() { d.keys("\uE007") })
		d.waitFor(`return document.activeElement.classList.contains("cm-content")`)
		d.wantValue("# Typing\nsome words\n\n- [x] milk\n- [ ] bread\nafter [[Beta]]")

		// Preview and back, by key.
		d.keys(ctrl, shift, "p", shift, ctrl)
		d.wantText("#note-preview", "some words")
		if d.visible(".live-editor") {
			t.Error("the live editor shows beside the preview")
		}
		d.keys(ctrl, shift, "p", shift, ctrl)
		d.waitFor(`return document.activeElement.classList.contains("cm-content")`)

		// Picking Plain keeps the unsaved text, and so does Live again.
		want := "# Typing\nsome words\n\n- [x] milk\n- [ ] bread\nafter [[Beta]]"
		for _, editor := range []string{"plain", "live"} {
			d.click("[data-appearance-open]")
			d.click("[data-editor-choice=" + editor + "]")
			d.waitEditor(editor)
			var pressed string
			d.execInto(&pressed, `return Array.from(document.querySelectorAll("[data-editor-choice][aria-pressed=true]"))
				.map(function (b) { return b.dataset.editorChoice; }).join()`)
			if pressed != editor {
				t.Errorf("the dialog marks %q, want %s", pressed, editor)
			}
			if d.visible(".live-editor") != (editor == "live") {
				t.Errorf("%s picked, but the live editor shows = %v", editor, editor != "live")
			}
			d.wantValue(want)
			d.click("#appearance form button")
		}

		// Ctrl+S saves and stays.
		d.keys(ctrl, "s", ctrl)
		d.waitFor(`return document.querySelector("form.editor").dataset.dirty !== "true" && document.querySelector("input[name=revision]").value === "2"`)
		d.waitEditor("live")
		d.wantValue(want)

		// The choice is kept.
		d.exec(`localStorage.setItem("editor", "plain")`)
		d.open(typing)
		d.waitEditor("plain")
		if d.visible(".live-editor") {
			t.Error("Plain was saved, but the live editor shows")
		}
	})

	t.Run("paste and drop", func(t *testing.T) {
		d := newDriver(t, wd, 1024, 768, 1, false)
		d.login(srv)
		send := func(event string, setup string) {
			t.Helper()
			class, field := "ClipboardEvent", "clipboardData"
			if event == "drop" {
				class, field = "DragEvent", "dataTransfer"
			}
			d.exec(`var dt = new DataTransfer(); ` + setup + `
				document.querySelector(".cm-content").dispatchEvent(new ` + class + `("` + event + `", {bubbles: true, cancelable: true, ` + field + `: dt}));`)
		}
		file := func(name string, w int) string {
			return `dt.items.add(new File([Uint8Array.from(atob("` + base64.StdEncoding.EncodeToString(pngOf(t, w)) + `"), function (c) { return c.charCodeAt(0); })], "` + name + `", {type: "image/png"}));`
		}
		start := func() {
			t.Helper()
			// Leaving the last text unsaved must not ask.
			d.exec(`document.querySelectorAll("form.editor").forEach(function (f) { f.remove(); })`)
			d.open(srv + "/new")
			d.waitEditor("live")
			d.exec(`var t = document.getElementById("note-text"); t.value = "Pasted here"; t.dispatchEvent(new Event("input"))`)
			d.selectText("here", 4)
		}

		start()
		send("paste", `dt.setData("text/plain", "https://example.com/a");`)
		d.wantValue("Pasted [here](https://example.com/a)")

		start()
		send("paste", `dt.setData("text/plain", "some\ntext");`)
		d.wantValue("Pasted some\ntext")

		start()
		send("paste", `dt.setData("text/plain", "a\tb\n1\t2"); dt.setData("text/html", "<meta charset=utf-8><table><tr><td>a</td><td>b</td></tr><tr><td>1</td><td>2</td></tr></table>");`)
		d.wantValue("Pasted \na | b\n-- | --\n1 | 2\n\n")

		start()
		send("paste", file("shot.png", 7))
		d.waitFor(`return /^Pasted !\[shot\.png\]\(\/images\/[0-9a-f]{64}\.png\)$/.test(document.getElementById("note-text").value)`)
		start()
		send("drop", file("photo.png", 8))
		d.waitFor(`return /!\[photo\.png\]\(\/images\/[0-9a-f]{64}\.png\)/.test(document.getElementById("note-text").value)`)
	})

	t.Run("phone", func(t *testing.T) {
		d := newDriver(t, wd, 375, 667, 2, true)
		d.login(srv)
		d.open(live)
		d.waitEditor("live")
		d.checkPage("live editor")
		var small []string
		d.execInto(&small, `return Array.from(document.querySelectorAll(".live-task"))
			.map(function (b) { return b.getBoundingClientRect(); })
			.filter(function (r) { return r.width < 44 || r.height < 44; })
			.map(function (r) { return r.width + "×" + r.height; })`)
		if len(small) > 0 {
			t.Errorf("task boxes under 44 px: %v", small)
		}
		d.click("[data-appearance-open]")
		d.checkPage("appearance dialog, logged in")
	})
}

const (
	ctrl  = "\uE009"
	shift = "\uE008"
)

// waitEditor waits until the note editor on show is editor: live or plain.
func (d *webDriver) waitEditor(editor string) {
	d.t.Helper()
	d.waitFor(fmt.Sprintf(`var f = document.querySelector("form.editor"); return !!f && f.dataset.editor === %q`, editor))
}

// usePlainEditor picks the plain editor for the pages opened after it.
func (d *webDriver) usePlainEditor() {
	d.t.Helper()
	d.exec(`localStorage.setItem("editor", "plain")`)
}

// wantValue waits until the note's text, as it would be saved, is want.
func (d *webDriver) wantValue(want string) {
	d.t.Helper()
	var got string
	for range 20 {
		d.execInto(&got, `return document.getElementById("note-text").value`)
		if got == want {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	d.t.Errorf("text %q, want %q", got, want)
}

// selectText puts the live editor's selection on the first n characters of s,
// or the cursor in front of it.
func (d *webDriver) selectText(s string, n int) {
	d.t.Helper()
	d.exec(`var t = document.getElementById("note-text"); var at = t.value.indexOf(arguments[0]);
		t.focus(); t.setSelectionRange(at, at + arguments[1])`, s, n)
	d.waitFor(`return document.activeElement.classList.contains("cm-content")`)
}

// typeText types s key by key where the focus is.
func (d *webDriver) typeText(s string) {
	d.t.Helper()
	for _, r := range s {
		if r == '\n' {
			d.keys("\uE007")
		} else {
			d.keys(string(r))
		}
	}
}
