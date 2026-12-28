// The page's look: its theme (#87: system, light or dark) and its style
// (#270), each kept in localStorage. look.html's inline script sets both on
// <html> before the page paints. This runs the Appearance dialog, cycles the
// theme for shortcuts.js (t, Alt+T), and keeps the browser's bars and other
// open tabs in step. The help page has no dialog and only follows. Without
// JavaScript the page is in the default style and follows the system.
//
// The dialog also picks the note editor (#301), live or plain, kept the same
// way. app.js shows it. And it turns Bling (#334) on or off, which bling.js
// reads from data-bling on <html>.
(function () {
	"use strict";
	var THEMES = scribbleLook.themes;

	var dialog = document.getElementById("appearance");
	var themeButtons = document.querySelectorAll("[data-theme-choice]");
	var styleButtons = document.querySelectorAll("[data-style-choice]");
	var editorButtons = document.querySelectorAll("[data-editor-choice]");
	var blingButtons = document.querySelectorAll("[data-bling-choice]");
	var editor = "live";
	var bling = "off";
	var theme = THEMES[0];
	var style = scribbleLook.styles[0];

	load();
	// The system switched between light and dark: the bars must follow.
	matchMedia("(prefers-color-scheme: dark)").addEventListener("change", apply);
	// Another tab changed the look (key is null when it cleared everything).
	window.addEventListener("storage", function (e) {
		if (e.key === null || e.key === "theme" || e.key === "style" || e.key === "editor" || e.key === "bling") load();
	});
	// A page that comes back with the Back button missed those events.
	window.addEventListener("pageshow", function (e) {
		if (e.persisted) load();
	});
	document.addEventListener("scribble:cycle-theme", function () {
		pick(THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length], style);
	});

	// A new share link keeps the style in use (#323).
	document.addEventListener("submit", function (e) {
		var field = e.target.querySelector("[data-current-style]");
		if (field) field.value = style;
	}, true);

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
			var editorButton = e.target.closest("[data-editor-choice]");
			if (editorButton) pickEditor(editorButton.dataset.editorChoice);
			var blingButton = e.target.closest("[data-bling-choice]");
			if (blingButton) pickBling(blingButton.dataset.blingChoice);
		});
	}

	// load takes the saved look. Where the browser refuses localStorage, the
	// look stays as it is.
	function load() {
		try {
			var look = scribbleLook.saved();
			theme = look.theme;
			style = look.style;
			editor = localStorage.getItem("editor") === "plain" ? "plain" : "live";
			bling = localStorage.getItem("bling") === "on" ? "on" : "off";
		} catch (e) {}
		apply();
		applyEditor();
		applyBling();
	}

	function pickEditor(newEditor) {
		editor = newEditor;
		try {
			localStorage.setItem("editor", editor);
		} catch (e) {
			// As in pick.
		}
		applyEditor();
	}

	// applyEditor marks the editor in the dialog and tells app.js.
	function applyEditor() {
		editorButtons.forEach(function (b) {
			b.setAttribute("aria-pressed", b.dataset.editorChoice === editor);
		});
		document.dispatchEvent(new CustomEvent("scribble:editor", { detail: editor }));
	}

	function pickBling(newBling) {
		bling = newBling;
		try {
			localStorage.setItem("bling", bling);
		} catch (e) {
			// As in pick.
		}
		applyBling();
	}

	// applyBling marks the choice in the dialog and sets it on <html>.
	function applyBling() {
		blingButtons.forEach(function (b) {
			b.setAttribute("aria-pressed", b.dataset.blingChoice === bling);
		});
		document.documentElement.dataset.bling = bling;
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
