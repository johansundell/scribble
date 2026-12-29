// The open note's Delete (#51). Without JavaScript it opens a page that asks
// first; with it, confirm() asks first. Buttons that ask are in shortcuts.js.
(function () {
	"use strict";
	document.addEventListener("click", function (e) {
		var a = e.target.closest("a[data-confirm]");
		if (!a || e.button !== 0 || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return;
		e.preventDefault();
		if (!confirm(a.dataset.confirm)) return;
		// The delete page's path is also where the delete is posted.
		var form = document.createElement("form");
		form.method = "post";
		form.action = a.href;
		document.body.appendChild(form);
		form.submit();
	});

	// Times are sent in UTC; show them in the reader's time zone and
	// language, keeping UTC in the tooltip.
	var format = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });
	function localTimes() {
		document.querySelectorAll(".note-view time[datetime]:not([title])").forEach(function (t) {
			var d = new Date(t.getAttribute("datetime"));
			if (isNaN(d)) return;
			t.title = t.textContent;
			t.textContent = format.format(d);
		});
	}
	localTimes();
	// nav.js swaps in other notes without loading this again.
	document.addEventListener("scribble:pane", localTimes);
})();
