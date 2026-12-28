// Bling (#334): a small burst of particles from a task's box when it is
// ticked. tasks.js and live.js tell of a tick with scribble:tick on the box;
// theme.js sets data-bling on <html> when Bling is on. On an edit link's pages
// it is always on, set by shared.html (#336). app.css has the animation.
(function () {
	"use strict";
	var PARTICLES = 14;
	var reduced = matchMedia("(prefers-reduced-motion: reduce)");

	document.addEventListener("scribble:tick", function (e) {
		if (document.documentElement.dataset.bling !== "on" || reduced.matches) return;
		pop(e.target);
		burst(e.target);
	});

	function pop(box) {
		box.classList.remove("bling-pop");
		// Lets the animation start over when the last one is still running.
		void box.offsetWidth;
		box.classList.add("bling-pop");
		box.addEventListener("animationend", function () {
			box.classList.remove("bling-pop");
		}, { once: true });
	}

	// burst is put on the body: the live editor replaces boxes, and a note's
	// pane would clip it.
	function burst(box) {
		var at = box.getBoundingClientRect();
		// The box is drawn at the left of a larger area to click.
		var drawn = parseFloat(getComputedStyle(box, "::before").width);
		var el = document.createElement("div");
		el.className = "bling";
		el.setAttribute("aria-hidden", "true");
		el.style.left = at.left + drawn / 2 + "px";
		el.style.top = at.top + at.height / 2 + "px";
		for (var i = 0; i < PARTICLES; i++) {
			var angle = ((i + Math.random()) / PARTICLES) * 2 * Math.PI;
			var distance = 24 + Math.random() * 24;
			var particle = document.createElement("span");
			particle.style.setProperty("--x", Math.cos(angle) * distance + "px");
			particle.style.setProperty("--y", Math.sin(angle) * distance + "px");
			el.append(particle);
		}
		// They all end at the same time.
		el.addEventListener("animationend", function () {
			el.remove();
		}, { once: true });
		document.body.append(el);
	}
})();
