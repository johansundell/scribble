// The page's look: its theme (#87: system, light or dark) and its style
// (#270), each kept in localStorage. look.html's inline script sets both on
// <html> before the page paints. This runs the Appearance dialog, cycles the
// theme for shortcuts.js (t, Alt+T), and keeps the browser's bars and other
// open tabs in step. The help page has no dialog and only follows. Without
// JavaScript the page is in the default style and follows the system.
(function () {
	"use strict";
	var THEMES = scribbleLook.themes;

	var dialog = document.getElementById("appearance");
	var themeButtons = document.querySelectorAll("[data-theme-choice]");
	var styleButtons = document.querySelectorAll("[data-style-choice]");
	var theme = THEMES[0];
	var style = scribbleLook.styles[0];

	load();
	// The system switched between light and dark: the bars must follow.
	matchMedia("(prefers-color-scheme: dark)").addEventListener("change", apply);
	// Another tab changed the look (key is null when it cleared everything).
	window.addEventListener("storage", function (e) {
		if (e.key === null || e.key === "theme" || e.key === "style") load();
	});
	// A page that comes back with the Back button missed those events.
	window.addEventListener("pageshow", function (e) {
		if (e.persisted) load();
	});
	document.addEventListener("scribble:cycle-theme", function () {
		pick(THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length], style);
	});

	var opener = document.querySelector("[data-appearance-open]");
	if (opener && dialog) {
		opener.hidden = false;
		opener.addEventListener("click", function () {
			dialog.showModal();
		});
		dialog.addEventListener("click", function (e) {
			// The dialog has no padding, so this is a click on the backdrop.
			if (e.target === dialog) dialog.close();
			var button = e.target.closest("[data-theme-choice], [data-style-choice]");
			if (button) pick(button.dataset.themeChoice || theme, button.dataset.styleChoice || style);
		});
	}

	// load takes the saved look. Where the browser refuses localStorage, the
	// look stays as it is.
	function load() {
		try {
			var look = scribbleLook.saved();
			theme = look.theme;
			style = look.style;
		} catch (e) {}
		apply();
	}

	function pick(newTheme, newStyle) {
		theme = newTheme;
		style = newStyle;
		try {
			localStorage.setItem("theme", theme);
			localStorage.setItem("style", style);
		} catch (e) {
			// Private windows may refuse; the look lasts for this page.
		}
		apply();
	}

	// apply sets the look on <html>, marks it in the dialog and gives the
	// browser's bars the header's colour.
	function apply() {
		scribbleLook.show({ theme: theme, style: style });
		themeButtons.forEach(function (b) {
			b.setAttribute("aria-pressed", b.dataset.themeChoice === theme);
		});
		styleButtons.forEach(function (b) {
			b.setAttribute("aria-pressed", b.dataset.styleChoice === style);
		});
		var header = getComputedStyle(document.querySelector(".app-header")).backgroundColor;
		document.querySelectorAll('meta[name="theme-color"]').forEach(function (m) {
			m.content = header;
		});
	}
})();
