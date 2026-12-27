// The Copy link buttons, one per link: of the share pane (#83, #195), which
// shows each link in a text field, and of the Shared links page (#324), which
// has it only in the button's data-url. Without JavaScript the buttons stay
// hidden and a link is copied from the share pane's text field.
(function () {
	"use strict";
	document.querySelectorAll("[data-copy]").forEach(function (button) {
		var field = document.getElementById(button.dataset.copy);
		var status = document.querySelector('[data-copied="' + button.dataset.copy + '"]');
		var url = field ? field.value : button.dataset.url;
		if (!url) return;
		button.hidden = false;
		button.addEventListener("click", function () {
			// From copy.js, which every page loads.
			window.scribbleCopy(url).then(function () {
				if (status) status.textContent = "Copied";
			}, function () {
				if (status) status.textContent = field ? "Select the link and copy it" : "Copy failed";
				if (field) field.select();
			});
		});
	});
})();
