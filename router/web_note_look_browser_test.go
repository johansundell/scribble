package router_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// lookNote has what a rendered note shares with the live editor's look, and
// a table and code wider than a phone.
var lookNote = "# One\n\nSome `code` here.\n\n## Two\n\n### Three\n\n#### Four\n\n> quoted\n\n* star\n\n1. one\n\n- [ ] open\n- [x] done\n\n" +
	"```\nplain " + strings.Repeat("wide ", 40) + "\n```\n\n***\n\n" +
	"|" + strings.Repeat(" some long cell |", 8) + "\n|" + strings.Repeat("---|", 8) + "\n\nend"

// lookPairs are the parts to compare: the live editor's element, the rendered
// note's, and the properties that must be the same.
var lookPairs = []struct {
	name, live, page, pseudo string
	props                    []string
}{
	{"text", ".cm-scroller", "", "", []string{"fontFamily", "fontSize", "lineHeight", "color"}},
	{"h1", ".live-h1", "h1", "", headingProps},
	{"h2", ".live-h2", "h2", "", headingProps},
	{"h3", ".live-h3", "h3", "", headingProps},
	{"h4", ".live-h4", "h4", "", headingProps},
	{"quote", ".live-quote", "blockquote", "", []string{"color", "paddingLeft", "borderLeftWidth", "borderLeftStyle", "borderLeftColor", "lineHeight"}},
	{"inline code", ".live-code", "p code", "", []string{"fontFamily", "fontSize", "backgroundColor", "paddingLeft", "paddingTop", "borderTopLeftRadius"}},
	{"code block", ".live-code-block", "pre", "", []string{"fontFamily", "fontSize", "lineHeight", "backgroundColor", "paddingLeft", "borderLeftWidth", "borderTopLeftRadius"}},
	{"code in a block", ".live-code-block", "pre code", "", []string{"fontFamily", "fontSize", "lineHeight"}},
	{"rule", ".live-rule", "hr", "", []string{"height", "backgroundImage", "backgroundSize", "borderTopWidth"}},
	{"box", ".live-task", "input", "", []string{"width", "height", "verticalAlign"}},
	{"unticked", ".live-task[aria-checked=false]", "input:not(:checked)", "::before", boxProps},
	{"ticked", ".live-task[aria-checked=true]", "input:checked", "::before", boxProps},
}

var (
	headingProps = []string{"fontFamily", "fontSize", "fontWeight", "lineHeight", "color"}
	boxProps     = []string{"content", "width", "height", "borderTopWidth", "borderTopColor", "borderTopLeftRadius", "backgroundColor", "color", "fontFamily", "fontSize", "fontWeight"}
)

// A rendered note looks like the live editor (#328), in every style, light
// and dark. It needs a WebDriver server, as TestWebPhoneBrowser does.
func TestWebNoteLookBrowser(t *testing.T) {
	wd := os.Getenv("SCRIBBLE_WEBDRIVER")
	if wd == "" {
		t.Skip("SCRIBBLE_WEBDRIVER is not set")
	}
	srv, ns := newBrowserServer(t, lookNote, "# Beta\n[[One]]")
	note, short := srv+notePath(ns[0]), srv+notePath(ns[1])

	for _, dev := range []struct {
		name          string
		width, height int
		styles        []string
	}{
		{"wide", 1024, 768, styleNames},
		{"phone", 375, 667, []string{"scribble", "bubblegum"}},
	} {
		t.Run(dev.name, func(t *testing.T) {
			phone := dev.width < 700
			d := newDriver(t, wd, dev.width, dev.height, 1, false)
			d.login(srv)

			// Every look the editor has, by style and theme.
			looks := map[string]map[string]string{}
			d.open(note + "/edit")
			d.waitEditor("live")
			// The cursor away from every mark, or they show.
			d.selectText("end", 0)
			d.waitFor(`return !!document.querySelector(".live-rule")`)
			d.eachLook(dev.styles, func(look string) { looks[look] = d.look("live") })
			d.wantPageBackground("live editor", ".live-editor", dev.styles)
			noteCard := d.card(".live-editor")
			d.open(short + "/edit")
			d.waitEditor("live")
			shortCard := d.card(".live-editor")
			d.open(note + "/edit")
			d.waitEditor("live")

			// Preview, of the same text.
			d.click("#tab-preview")
			d.waitFor(`return !!document.querySelector("#note-preview h1")`)
			d.wantLooks("Preview", dev.styles, looks)
			d.wantCard("Preview", "#note-preview", noteCard)
			d.wantPageBackground("Preview", "#note-preview", dev.styles)
			d.wantReadOnly("Preview")

			d.open(note)
			d.wantLooks("note", dev.styles, looks)
			d.wantCard("note", ".note-body", noteCard)
			d.wantPageBackground("note", ".note-body", dev.styles)
			if phone {
				d.wantScrollInside("note")
			}

			var order bool
			d.execInto(&order, `var box = function (s) { return document.querySelector(s).getBoundingClientRect(); };
				return box(".note-meta").bottom <= box(".note-body").top && box(".backlinks").top >= box(".note-body").bottom`)
			if !order {
				t.Error("want the revision line above the card and the backlinks below it")
			}

			// A short note's card is as tall as its editor.
			d.open(short)
			if got := d.card(".note-body"); !maps.Equal(got, shortCard) {
				t.Errorf("short note: %s", lookDiff(got, shortCard))
			}

			d.open(note + "/history")
			d.wantLooks("History", dev.styles, looks)
			d.wantCard("History", ".note-body", noteCard)
			d.wantPageBackground("History", ".note-body", dev.styles)
			d.wantReadOnly("History")

			// Both kinds of share page, in the default style, against the edit
			// link's own editor.
			d.exec(`localStorage.removeItem("style"); localStorage.removeItem("theme")`)
			links := map[string]string{}
			for kind, id := range map[string]string{"share": "share-url", "share-edit": "edit-url"} {
				d.open(note + "/share")
				if !d.visible("#" + id) {
					d.click("button[value=" + kind + "]")
					d.waitFor(`return !!document.getElementById("` + id + `")`)
				}
				var link string
				d.execInto(&link, `return document.getElementById("`+id+`").value`)
				links[kind] = link
			}
			d.open(links["share-edit"])
			d.click(".editor-buttons .primary")
			d.waitEditor("live")
			sharedCard := d.card(".live-editor")
			for kind, link := range links {
				d.open(link)
				d.wantCard(kind, ".note-body", sharedCard)
				if kind == "share" {
					d.wantReadOnly(kind)
				}
				if phone {
					d.wantScrollInside(kind)
				}
				if got, want := d.look("page"), looks["scribble light"]; !maps.Equal(got, want) {
					t.Errorf("%s: %s", kind, lookDiff(got, want))
				}
				// Last, as it changes the look.
				d.wantPageBackground(kind, ".note-body", dev.styles)
			}

			// Help has the text but no card.
			d.open(srv + "/help")
			d.wantReadOnly("Help")
			var bare bool
			d.execInto(&bare, `var s = getComputedStyle(document.querySelector(".note-body"));
				return s.borderTopWidth === "0px" && s.paddingTop === "0px" && s.backgroundColor === "rgba(0, 0, 0, 0)"`)
			if !bare {
				t.Error("the help page has a card")
			}
			var h2, body string
			d.execInto(&h2, `return getComputedStyle(document.querySelector(".note-body h2")).fontSize`)
			d.execInto(&body, `return getComputedStyle(document.querySelector(".note-body")).lineHeight`)
			if h2 != "22.4px" || body != "25.6px" {
				t.Errorf("help: h2 is %s and lines are %s, want the editor's 22.4px and 25.6px", h2, body)
			}
			d.wantPageBackground("Help", "body", dev.styles)

			// The plain editor, last: the choice is kept.
			d.open(note + "/edit")
			d.waitEditor("live")
			d.click("[data-appearance-open]")
			d.click("[data-editor-choice=plain]")
			d.waitEditor("plain")
			d.wantPageBackground("plain editor", ".editor-text", dev.styles)
		})
	}
}

// eachLook calls fn in each of styles, light and dark.
func (d *webDriver) eachLook(styles []string, fn func(look string)) {
	d.t.Helper()
	for _, style := range styles {
		for _, theme := range []string{"light", "dark"} {
			d.exec(`document.documentElement.dataset.style = arguments[0]; document.documentElement.dataset.theme = arguments[1]`, style, theme)
			fn(style + " " + theme)
		}
	}
}

// look is how each of lookPairs shows, side live or page.
func (d *webDriver) look(side string) map[string]string {
	d.t.Helper()
	type part struct {
		Name, Sel, Pseudo string
		Props             []string
	}
	var parts []part
	for _, p := range lookPairs {
		sel := ".live-editor " + p.live
		if side != "live" {
			sel = strings.TrimSpace("article.note-body " + p.page)
			if d.visible("#note-preview") {
				sel = strings.TrimSpace("#note-preview " + p.page)
			}
		}
		parts = append(parts, part{p.name, sel, p.pseudo, p.props})
	}
	var got map[string]string
	raw := d.exec(`var out = {};
		arguments[0].forEach(function (p) {
			var el = document.querySelector(p.Sel);
			var s = el && getComputedStyle(el, p.Pseudo || null);
			p.Props.forEach(function (k) { out[p.Name + " " + k] = s ? s[k] : "no " + p.Sel; });
		});
		return out`, parts)
	if err := json.Unmarshal(raw, &got); err != nil {
		d.t.Fatal(err)
	}
	return got
}

// wantLooks checks the rendered note on show against want, the editor's looks.
func (d *webDriver) wantLooks(page string, styles []string, want map[string]map[string]string) {
	d.t.Helper()
	d.eachLook(styles, func(look string) {
		if got := d.look("page"); !maps.Equal(got, want[look]) {
			d.t.Errorf("%s, %s: %s", page, look, lookDiff(got, want[look]))
		}
	})
}

// lookDiff lists where got differs from want.
func lookDiff(got, want map[string]string) string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(want)) {
		if got[k] != want[k] {
			out = append(out, fmt.Sprintf("%s is %q, want the editor's %q", k, got[k], want[k]))
		}
	}
	return strings.Join(out, "; ")
}

// card is the look, the size and the place across the page of the card sel.
func (d *webDriver) card(sel string) map[string]string {
	d.t.Helper()
	var got map[string]string
	d.execInto(&got, `var card = document.querySelector(`+jsString(sel)+`);
		var pad = getComputedStyle(card.querySelector(".cm-content") || card);
		var s = getComputedStyle(card);
		var r = card.getBoundingClientRect();
		var out = {left: r.left, width: r.width, height: r.height, paddingTop: pad.paddingTop, paddingLeft: pad.paddingLeft};
		["backgroundColor", "borderTopWidth", "borderTopStyle", "borderTopColor", "borderTopLeftRadius"].forEach(function (k) { out[k] = s[k]; });
		Object.keys(out).forEach(function (k) { out[k] = String(out[k]); });
		return out`)
	return got
}

// wantCard checks the card sel against want, the editor's. The height is that
// of the text, so only a short note's can be compared.
func (d *webDriver) wantCard(page, sel string, want map[string]string) {
	d.t.Helper()
	got, want := d.card(sel), maps.Clone(want)
	delete(want, "height")
	if diff := lookDiff(got, want); diff != "" {
		d.t.Errorf("%s card: %s", page, diff)
	}
}

// wantPageBackground checks that card has the page's background and that code
// in it has the surface colour, with a Copy button in the page's (#332).
func (d *webDriver) wantPageBackground(page, card string, styles []string) {
	d.t.Helper()
	d.eachLook(styles, func(look string) {
		var bad []string
		d.execInto(&bad, `var card = document.querySelector(`+jsString(card)+`);
			var probe = document.body.appendChild(document.createElement("div"));
			probe.style.background = "var(--surface)";
			var bg = function (el) { return getComputedStyle(el).backgroundColor; };
			var base = bg(document.body), surface = bg(probe), bad = [];
			probe.remove();
			var want = function (name, el, colour) {
				if (!el || bg(el) !== colour) bad.push(name + " is " + (el ? bg(el) : "missing") + ", want " + colour);
			};
			want("card", card, base);
			if (card.matches("textarea")) return bad;
			var live = card.matches(".live-editor");
			want("inline code", card.querySelector(live ? ".live-code" : "p code"), surface);
			want("code block", card.querySelector(live ? ".live-code-block" : "pre"), surface);
			if (!live) want("Copy button", card.querySelector(".code-copy"), base);
			return bad`)
		if len(bad) > 0 {
			d.t.Errorf("%s, %s: %s", page, look, strings.Join(bad, "; "))
		}
	})
}

// wantScrollInside checks that the wide table and code block scroll inside
// themselves, not the page.
func (d *webDriver) wantScrollInside(page string) {
	d.t.Helper()
	var bad []string
	d.execInto(&bad, `var bad = ["pre", "table"].filter(function (s) {
			var el = document.querySelector(".note-body " + s);
			var card = el.closest(".note-body").getBoundingClientRect();
			return el.scrollWidth <= el.clientWidth || el.getBoundingClientRect().right > card.right;
		});
		if (document.documentElement.scrollWidth > innerWidth) bad.push("the page");
		return bad`)
	if len(bad) > 0 {
		d.t.Errorf("%s: want the table and the code to scroll inside themselves, not %v", page, bad)
	}
}

// wantReadOnly checks that the boxes on page can't be ticked and don't look as
// if they can.
func (d *webDriver) wantReadOnly(page string) {
	d.t.Helper()
	var ok bool
	d.execInto(&ok, `return Array.from(document.querySelectorAll(".note-body input")).every(function (b) {
		return b.disabled && getComputedStyle(b).cursor === "default"; })`)
	if !ok {
		d.t.Errorf("%s: the boxes look as if they can be ticked", page)
	}
}
