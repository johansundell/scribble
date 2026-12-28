// Ticking tasks on the note page and on an edit link's page (#329). The server
// renders the boxes read-only; where the note has data-tasks, the ones with a
// data-task can be ticked. A tick changes the box at once and posts only which
// task it was, so without JavaScript Edit is the way.
(function () {
	"use strict";
	var UNREACHABLE = "The server can't be reached, so the task wasn't saved. Try again.";
	var ENDED = "Your session has ended, so the task wasn't saved. Log in again.";

	// Ticks are sent one at a time: each needs the revision the last one made.
	var queue = Promise.resolve();
	// waiting is how many are not saved yet, the one being sent included.
	var waiting = 0;

	// nameOf is the task's text: what follows its box, up to a nested list.
	function nameOf(box) {
		var text = "";
		for (var n = box.nextSibling; n && !/^(UL|OL)$/.test(n.nodeName); n = n.nextSibling) text += n.textContent;
		return text.trim() || "Task";
	}

	function enable() {
		document.querySelectorAll("[data-tasks] input[data-task]").forEach(function (box) {
			if (box.unsaved !== undefined) return;
			// How many ticks of this box wait. defaultChecked is what is saved.
			box.unsaved = 0;
			// Firefox may keep a box's state over a reload.
			box.checked = box.defaultChecked;
			box.setAttribute("aria-label", nameOf(box));
			box.disabled = false;
		});
	}

	// say shows msg below the note, or hides the last one with "". When
	// another note was opened since, it is told there.
	function say(note, msg) {
		var el = document.querySelector(".task-error");
		if (!el) return;
		el.textContent = note.isConnected ? msg : "A task in the note you left wasn't saved. Open it and try again.";
		el.hidden = !msg;
	}

	// renew puts in what the page shows of the note's revision.
	function renew(doc) {
		var fresh = doc.querySelectorAll("[data-saved]");
		document.querySelectorAll("[data-saved]").forEach(function (el, i) {
			if (fresh[i]) el.replaceWith(document.importNode(fresh[i], true));
		});
		// For note.js, which shows times in the reader's time zone.
		document.dispatchEvent(new Event("scribble:pane"));
	}

	// showLatest puts in the note as it is now, with the server's message, in
	// the pane that is there, so it stays scrolled where it was.
	function showLatest(doc) {
		var pane = ".note-view, .shared";
		var fresh = document.importNode(doc.querySelector(pane), true);
		// They are already running.
		fresh.querySelectorAll("script").forEach(function (s) {
			s.remove();
		});
		document.querySelector(pane).replaceChildren(...fresh.childNodes);
		document.title = doc.title;
		document.dispatchEvent(new Event("scribble:pane"));
	}

	// save sends a tick of box in note. note may be off the page by now, when
	// another was opened: its ticks are still sent.
	function save(note, box, done) {
		// The latest version took its place; the box is of an older one.
		if (note.stale) return;
		var data = new URLSearchParams({ task: box.dataset.task, done: done, revision: note.dataset.revision });
		// With the list's filter, which the links in the answer carry.
		return fetch(note.dataset.tasks + location.search, { method: "POST", body: data, credentials: "same-origin", keepalive: true })
			.then(function (res) {
				if (res.redirected) return say(note, ENDED);
				if (res.status === 404 || res.status === 410) return say(note, note.dataset.gone);
				if (res.status >= 502 && res.status <= 504) return say(note, UNREACHABLE);
				if (!res.ok && res.status !== 412) return say(note, "Saving the task failed (" + res.status + "). Try again.");
				return res.text().then(function (html) {
					var doc = new DOMParser().parseFromString(html, "text/html");
					if (res.status === 412) {
						note.stale = true;
						if (note.isConnected) showLatest(doc);
						else say(note, "changed");
						return;
					}
					note.dataset.revision = doc.querySelector("[data-tasks]").dataset.revision;
					box.defaultChecked = done;
					if (note.isConnected) renew(doc);
				});
			})
			.catch(function () {
				say(note, UNREACHABLE);
			});
	}

	document.addEventListener("change", function (e) {
		var note = e.target.closest("[data-tasks]");
		if (!note || !e.target.dataset.task) return;
		var box = e.target;
		var done = box.checked;
		// For bling.js.
		if (done) box.dispatchEvent(new Event("scribble:tick", { bubbles: true }));
		say(note, "");
		waiting++;
		box.unsaved++;
		queue = queue
			.then(function () {
				return save(note, box, done);
			})
			.then(function () {
				waiting--;
				// After the last tick of a box it shows what was saved, so a
				// failed one changes back.
				if (--box.unsaved === 0) box.checked = box.defaultChecked;
			});
	});

	// The tick being sent outlives the page (keepalive), but not those behind
	// it.
	window.addEventListener("beforeunload", function (e) {
		if (waiting > 1) e.preventDefault();
	});

	enable();
	// nav.js swaps in other notes without loading this again.
	document.addEventListener("scribble:pane", enable);
})();
