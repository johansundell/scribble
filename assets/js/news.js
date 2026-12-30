// The news row's date (#347) is sent in UTC; show it in the reader's time
// zone and language, with the time in the tooltip.
(function () {
	"use strict";
	var day = new Intl.DateTimeFormat(undefined, { day: "numeric", month: "short" });
	var full = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });
	function localDate() {
		var t = document.querySelector(".app-news time[datetime]:not([title])");
		var d = t && new Date(t.getAttribute("datetime"));
		if (!d || isNaN(d)) return;
		t.title = full.format(d);
		t.textContent = day.format(d);
	}
	localDate();
	// nav.js brings the news of each page it opens.
	document.addEventListener("scribble:pane", localDate);
})();
