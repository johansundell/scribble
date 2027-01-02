// The live editor (#301): Markdown is styled as it is typed, and its marks
// (**, #, [[ ]]) are hidden unless the cursor is on them. app.js loads it
// unless OG is picked in the Settings dialog.
//
// The textarea stays the form's field, out of sight, and always holds the
// same text. Saving, the unsaved-changes check, uploads, the note picker, the
// toolbar and Preview all work on it as they do in the plain editor: before
// they run, push gives it the live editor's selection, and what they change
// comes back through its input event.
import {
	EditorState,
	Annotation,
	EditorView,
	ViewPlugin,
	Decoration,
	WidgetType,
	keymap,
	drawSelection,
	defaultKeymap,
	history,
	historyKeymap,
	markdown,
	markdownLanguage,
	syntaxTree,
} from "./vendor/codemirror/codemirror-374ffa80f07b.js";

// The condition for the phone layout, as in app.css.
var PHONE = window.matchMedia("(width < 700px) or ((width < 1000px) and (height < 500px) and (pointer: coarse))");

// [[links]] and #tags as the server reads them (notes.linkRe, projectRe).
var NOTE_LINK = /\[\[([^\[\]\n]+)\]\]/g;
var TAG = /(^|\s)#[A-Za-z][A-Za-z0-9_-]*/g;
// The image sources the server shows (ADR 16).
var IMAGE = /^!\[([^\]]*)\]\((https?:\/\/[^)\s]+|\/images\/[0-9a-f]{64}\.\w+)/;

// CodeMirror's own uses of the editor's formatting shortcuts.
var OURS = ["Mod-i", "Shift-Mod-k"];

// fromText marks a change that came from the textarea, so it isn't sent back.
var fromText = Annotation.define();

// Checkbox is a task's [ ] or [x]. A click changes only that character.
class Checkbox extends WidgetType {
	constructor(checked) {
		super();
		this.checked = checked;
	}
	eq(other) {
		return other.checked === this.checked;
	}
	toDOM(view) {
		var checked = this.checked;
		var box = document.createElement("span");
		box.className = "live-task";
		box.setAttribute("role", "checkbox");
		box.setAttribute("aria-checked", checked ? "true" : "false");
		box.setAttribute("aria-label", "Done");
		// Keeps the focus where it is, so a phone's keyboard stays away.
		box.addEventListener("mousedown", function (e) {
			e.preventDefault();
		});
		box.addEventListener("click", function () {
			var start = view.posAtDOM(box);
			view.dispatch({ changes: { from: start + 1, to: start + 2, insert: checked ? " " : "x" }, userEvent: "input" });
			if (checked) return;
			// For bling.js, on the box that took this one's place.
			var ticked = Array.from(view.contentDOM.querySelectorAll(".live-task")).find(function (b) {
				return view.posAtDOM(b) === start;
			});
			if (ticked) ticked.dispatchEvent(new Event("scribble:tick", { bubbles: true }));
		});
		return box;
	}
	ignoreEvent() {
		return true;
	}
}

class Bullet extends WidgetType {
	eq() {
		return true;
	}
	toDOM() {
		var el = document.createElement("span");
		el.className = "live-list-mark";
		el.textContent = "•";
		return el;
	}
	ignoreEvent() {
		return false;
	}
}

class Picture extends WidgetType {
	constructor(src, alt) {
		super();
		this.src = src;
		this.alt = alt;
	}
	eq(other) {
		return other.src === this.src && other.alt === this.alt;
	}
	toDOM(view) {
		var img = document.createElement("img");
		img.className = "live-image";
		img.alt = this.alt;
		// The lines below move once its height is known.
		img.addEventListener("load", function () {
			view.requestMeasure();
		});
		img.src = this.src;
		return img;
	}
	ignoreEvent() {
		return false;
	}
}

// The parser's names for text that gets a style, and for the marks.
var STYLES = { StrongEmphasis: "live-bold", Emphasis: "live-italic", Strikethrough: "live-strike", InlineCode: "live-code" };
var MARKS = ["HeaderMark", "EmphasisMark", "StrikethroughMark", "CodeMark", "CodeInfo", "LinkMark", "LinkTitle", "URL", "QuoteMark", "TableDelimiter"];
var BLOCKS = { FencedCode: "live-code-block", Table: "live-table", Blockquote: "live-quote" };

// decorate styles the text on screen.
function decorate(view) {
	var state = view.state;
	var doc = state.doc;
	var out = [];
	var code = [];

	function style(from, to, name) {
		if (to > from) out.push(Decoration.mark({ class: name }).range(from, to));
	}
	function styleLines(from, to, name) {
		for (var at = from; at <= to; at = doc.lineAt(at).to + 1) {
			out.push(Decoration.line({ class: name }).range(doc.lineAt(at).from));
		}
	}
	// replace shows widget, or nothing, in place of the text.
	function replace(from, to, widget) {
		if (to > from) out.push(Decoration.replace(widget ? { widget: widget } : {}).range(from, to));
	}
	// touched reports whether the cursor or selection reaches from–to.
	function touched(from, to) {
		return view.hasFocus && state.selection.ranges.some(function (r) {
			return r.from <= to && r.to >= from;
		});
	}
	// mark hides a mark, or only dims it while the cursor is on what it marks.
	function mark(from, to, shown) {
		if (shown) style(from, to, "live-mark");
		else replace(from, to);
	}
	// lineMark is mark for # and >, which go with the space after them.
	function lineMark(node) {
		var line = doc.lineAt(node.from);
		var to = doc.sliceString(node.to, node.to + 1) === " " ? node.to + 1 : node.to;
		mark(node.from, to, touched(line.from, line.to));
	}

	function enter(node) {
		var name = node.name;
		var parent = node.node.parent;
		var line = doc.lineAt(node.from);
		var heading = /^ATXHeading(\d)$/.exec(name);
		if (heading) styleLines(node.from, node.from, "live-heading live-h" + heading[1]);
		if (BLOCKS[name]) styleLines(node.from, node.to, BLOCKS[name]);
		if (name === "FencedCode" || name === "CodeBlock" || name === "InlineCode") code.push(node.from, node.to);
		if (STYLES[name]) style(node.from, node.to, STYLES[name]);

		switch (name) {
			case "Link":
				// [text] alone, as in [[text]], goes nowhere.
				if (!node.node.getChild("URL") || node.to > line.to) return;
				var on = touched(node.from, node.to);
				style(node.from, node.to, "live-link");
				mark(node.from, node.from + 1, on);
				// From the ] on: the address, and a title if it has one.
				mark(node.node.getChildren("LinkMark")[1].from, node.to, on);
				return;
			case "Image":
				var image = IMAGE.exec(doc.sliceString(node.from, node.to));
				if (!image || touched(node.from, node.to) || node.to > line.to) return;
				replace(node.from, node.to, new Picture(image[2], image[1]));
				return false;
			case "HorizontalRule":
				if (touched(line.from, line.to)) {
					style(node.from, node.to, "live-mark");
				} else {
					styleLines(node.from, node.from, "live-rule");
					replace(node.from, node.to);
				}
				return;
			case "ListMark":
				if (/^[-*+] \[[ xX]\]\s/.test(doc.sliceString(node.from, node.from + 6))) {
					replace(node.from, node.to + 1);
				} else if (parent.parent.name === "BulletList" && !touched(node.from, node.to)) {
					replace(node.from, node.to, new Bullet());
				} else {
					style(node.from, node.to, "live-list-mark");
				}
				return;
			case "TaskMarker":
				replace(node.from, node.to, new Checkbox(/x/i.test(doc.sliceString(node.from, node.to))));
				return;
		}
		if (MARKS.indexOf(name) < 0) return;
		switch (parent.name) {
			case "Link":
				// Done with the link itself.
				return;
			case "Image":
			case "Emphasis":
			case "StrongEmphasis":
			case "Strikethrough":
			case "InlineCode":
			case "Autolink":
				if (node.to > line.to) return;
				if (parent.name === "Autolink" && name === "URL") style(node.from, node.to, "live-link");
				else mark(node.from, node.to, touched(parent.from, parent.to));
				return;
		}
		if (name === "QuoteMark" || (name === "HeaderMark" && /^ATX/.test(parent.name))) lineMark(node);
		else if (name === "URL") style(node.from, node.to, "live-link");
		else style(node.from, node.to, "live-mark");
	}

	function inCode(at) {
		for (var i = 0; i < code.length; i += 2) {
			if (at >= code[i] && at < code[i + 1]) return true;
		}
		return false;
	}

	view.visibleRanges.forEach(function (range) {
		syntaxTree(state).iterate({ from: range.from, to: range.to, enter: enter });
		var text = doc.sliceString(range.from, range.to);
		Array.from(text.matchAll(NOTE_LINK)).forEach(function (m) {
			var from = range.from + m.index;
			var to = from + m[0].length;
			if (inCode(from)) return;
			style(from, to, "live-link");
			mark(from, from + 2, touched(from, to));
			mark(to - 2, to, touched(from, to));
		});
		Array.from(text.matchAll(TAG)).forEach(function (m) {
			var from = range.from + m.index + m[1].length;
			if (!inCode(from)) style(from, range.from + m.index + m[0].length, "live-tag");
		});
	});
	return Decoration.set(out, true);
}

var styling = ViewPlugin.fromClass(
	class {
		constructor(view) {
			this.decorations = decorate(view);
		}
		update(u) {
			if (u.docChanged || u.viewportChanged || u.selectionSet || u.focusChanged || syntaxTree(u.startState) !== syntaxTree(u.state)) {
				this.decorations = decorate(u.view);
			}
		}
	},
	{
		decorations: function (p) {
			return p.decorations;
		},
	}
);

// mount puts the live editor in place of text, form's textarea, and returns
// how to take it away again. Mounting never changes the text.
export function mount(form, text) {
	var listening = new AbortController();
	var sending = false;

	var view = new EditorView({
		state: EditorState.create({
			doc: text.value,
			selection: { anchor: text.selectionStart, head: text.selectionEnd },
			extensions: [
				history(),
				drawSelection(),
				EditorView.lineWrapping,
				EditorView.editorAttributes.of({ class: "live-editor" }),
				EditorView.contentAttributes.of({ "aria-label": "Note text", spellcheck: "true", autocorrect: "on", autocapitalize: "sentences" }),
				// The bars that stick to a phone's screen cover the text.
				EditorView.scrollMargins.of(function () {
					if (!PHONE.matches) return null;
					// In landscape the top bar scrolls away with the page.
					var bar = document.querySelector(".note-bar");
					var stuck = bar && getComputedStyle(bar).position === "sticky";
					return { top: stuck ? 72 : 0, bottom: 80 };
				}),
				// Enter continues a list. A pasted URL is the textarea's to
				// handle, below.
				markdown({ base: markdownLanguage, pasteURLAsLink: false, completeHTMLTags: false }),
				keymap.of(
					historyKeymap.concat(
						defaultKeymap.filter(function (k) {
							return OURS.indexOf(k.key) < 0;
						})
					)
				),
				styling,
				EditorView.domEventHandlers({ paste: paste, drop: drop }),
				EditorView.updateListener.of(send),
			],
		}),
	});

	// push gives the textarea the live editor's selection.
	function push() {
		var sel = view.state.selection.main;
		text.setSelectionRange(sel.from, sel.to);
	}

	// pull takes the focus and the selection from the textarea.
	function pull() {
		view.focus();
		view.dispatch({ selection: { anchor: text.selectionStart, head: text.selectionEnd }, scrollIntoView: true });
	}

	// send keeps the textarea's text the same as the live editor's.
	function send(u) {
		if (!u.docChanged) return;
		if (u.transactions.some(function (t) { return t.annotation(fromText); })) return;
		sending = true;
		text.value = u.state.doc.toString();
		text.dispatchEvent(new Event("input", { bubbles: true }));
		sending = false;
	}

	// receive takes over a change made to the textarea: only the part that
	// differs, so the cursor keeps its place, and as one undo step.
	function receive() {
		if (sending) return;
		var old = view.state.doc.toString();
		var now = text.value;
		if (old === now) return;
		var from = 0;
		var oldTo = old.length;
		var nowTo = now.length;
		while (from < oldTo && from < nowTo && old[from] === now[from]) from++;
		while (oldTo > from && nowTo > from && old[oldTo - 1] === now[nowTo - 1]) {
			oldTo--;
			nowTo--;
		}
		view.dispatch({ changes: { from: from, to: oldTo, insert: now.slice(from, nowTo) }, annotations: fromText.of(true) });
	}

	// paste offers the paste to the textarea first, where app.js uploads an
	// image and paste-markdown makes links and tables. What they leave alone,
	// CodeMirror pastes.
	function paste(e) {
		if (!e.clipboardData) return false;
		push();
		text.focus();
		var taken = !text.dispatchEvent(new ClipboardEvent("paste", { clipboardData: e.clipboardData, bubbles: true, cancelable: true }));
		if (taken) pull();
		else view.focus();
		return taken;
	}

	// drop puts the cursor where files are dropped and leaves them to app.js,
	// further up the page. CodeMirror moves dropped text by itself.
	function drop(e) {
		if (!e.dataTransfer || !e.dataTransfer.files.length) return false;
		var at = view.posAtCoords({ x: e.clientX, y: e.clientY });
		if (at !== null) view.dispatch({ selection: { anchor: at } });
		push();
		return true;
	}

	function on(target, type, fn, capture) {
		target.addEventListener(type, fn, { capture: !!capture, signal: listening.signal });
	}
	on(text, "input", receive);
	// paste-markdown sends change where it can't type for the user.
	on(text, "change", receive);
	// Whoever is done with the textarea leaves the focus on it, with the
	// selection it wants, set a moment later.
	on(text, "focus", function () {
		setTimeout(function () {
			if (!listening.signal.aborted && document.activeElement === text) pull();
		}, 0);
	});
	// Before the toolbar, the tabs and the shortcuts use the textarea.
	on(form, "click", function (e) {
		if (e.target.closest(".md-bar")) push();
	}, true);
	on(form, "keydown", function (e) {
		if ((e.ctrlKey || e.metaKey) && view.hasFocus) push();
	}, true);
	// Preview hides the textarea.
	var hiding = new MutationObserver(function () {
		view.dom.hidden = text.hidden;
	});
	hiding.observe(text, { attributes: true, attributeFilter: ["hidden"] });

	view.dom.hidden = text.hidden;
	text.before(view.dom);
	text.classList.add("live-under");
	text.tabIndex = -1;
	text.setAttribute("aria-hidden", "true");
	if (document.activeElement === text) pull();

	return function unmount() {
		var focused = view.hasFocus;
		push();
		listening.abort();
		hiding.disconnect();
		view.destroy();
		text.classList.remove("live-under");
		text.removeAttribute("tabindex");
		text.removeAttribute("aria-hidden");
		if (focused) text.focus();
	};
}
