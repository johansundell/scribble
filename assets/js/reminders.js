// Note reminders (#361): turning this device's notifications on and off, in
// the Settings dialog and the reminders pane, and the pane's times, which are
// the device's local ones and are sent in UTC. sw.js shows the reminders.
(function () {
	"use strict";
	var choices = document.querySelector(".notify-choices");
	var key = choices.dataset.pushKey;
	// This device's push address as the server has it, "" while it is off.
	var endpoint = choices.dataset.pushEndpoint;
	var busy = false;

	// Only on HTTPS or localhost, and not in every browser.
	var supported = "serviceWorker" in navigator && "PushManager" in window && "Notification" in window;

	function say(text) {
		document.querySelectorAll("[data-notify-status]").forEach(function (el) {
			el.textContent = text;
		});
	}

	function post(fields) {
		return fetch("/push", { method: "POST", credentials: "same-origin", body: new URLSearchParams(fields) }).then(function (res) {
			// An ended session is sent on to the login.
			if (res.status !== 204) throw new Error("refused");
		});
	}

	// subscription is this browser's push subscription, or null.
	function subscription() {
		return navigator.serviceWorker.getRegistration("/").then(function (reg) {
			return reg ? reg.pushManager.getSubscription() : null;
		});
	}

	function unsubscribe() {
		return subscription().then(function (sub) {
			return sub && sub.unsubscribe();
		});
	}

	// subscribe gets a new push subscription and gives it to the server. An
	// old one may be for the keys of another database.
	function subscribe() {
		return navigator.serviceWorker
			.register("/assets/js/sw.js", { scope: "/" })
			.then(function () {
				return navigator.serviceWorker.ready;
			})
			.then(function (reg) {
				return unsubscribe().then(function () {
					return reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
				});
			})
			.then(function (sub) {
				var keys = sub.toJSON().keys;
				return post({ action: "on", endpoint: sub.endpoint, p256dh: keys.p256dh, auth: keys.auth }).then(function () {
					show(sub.endpoint);
				});
			});
	}

	function turnOff() {
		return post({ action: "off" }).then(function () {
			show("");
			return supported && unsubscribe();
		});
	}

	// show marks in the dialog whether notifications are on.
	function show(newEndpoint) {
		endpoint = newEndpoint;
		choices.querySelectorAll("[data-notify-choice]").forEach(function (b) {
			b.setAttribute("aria-pressed", (b.dataset.notifyChoice === "on") === (endpoint !== ""));
		});
	}

	// pick turns notifications on or off after a tap.
	function pick(on) {
		if (busy) return;
		if (on && !supported) {
			say("This browser can't show notifications here.");
			return;
		}
		busy = true;
		say("");
		// Asked for first: the browser only asks right after a tap.
		var done = on
			? Notification.requestPermission().then(function (permission) {
					if (permission === "granted") return subscribe();
					say("Notifications are blocked. Allow them for this site in the browser's settings.");
					return false;
				})
			: turnOff();
		done.then(
			function (result) {
				busy = false;
				if (result === false) return;
				if (on) {
					// The server now sends what is waiting.
					var alert = document.querySelector(".reminder-alert");
					if (alert) alert.remove();
				}
				// The pane says what this device can do.
				if (document.querySelector(".remind")) location.reload();
			},
			function () {
				busy = false;
				say("That didn't work. Check the connection and try again.");
			},
		);
	}

	choices.addEventListener("click", function (e) {
		var b = e.target.closest("[data-notify-choice]");
		if (b) pick(b.dataset.notifyChoice === "on");
	});
	var turnOn = document.querySelector("[data-notify-on]");
	if (turnOn) {
		turnOn.addEventListener("click", function () {
			pick(true);
		});
	}

	// The browser may have changed or dropped the subscription, or its owner
	// blocked notifications: tell the server.
	if (endpoint && supported) {
		if (Notification.permission !== "granted") {
			turnOff().catch(function () {});
		} else {
			subscription()
				.then(function (sub) {
					if (!sub || sub.endpoint !== endpoint) return subscribe();
				})
				.catch(function () {});
		}
	}

	// A repeating reminder's Done box (#363) is saved at once. nav.js swaps in
	// other notes without loading this again.
	document.addEventListener("change", function (e) {
		var done = e.target.closest(".remind-done");
		if (done) done.submit();
	});

	// The box clears when the reminder comes round, also on a page left open,
	// where the next tap would otherwise only untick it.
	function clearDone() {
		document.querySelectorAll(".repeating").forEach(function (el) {
			if (new Date(el.querySelector('[data-short="next"]').dateTime) <= new Date()) {
				el.querySelector("input[type=checkbox]").checked = false;
			}
		});
	}
	clearDone();
	document.addEventListener("visibilitychange", clearDone);
	setInterval(clearDone, 15 * 1000);

	var form = document.querySelector(".remind-form");
	if (!form) return;
	var picker = form.querySelector("#remind-at");
	var evening = form.querySelector('[data-remind="evening"]');

	// at is today, or days later, at hour o'clock.
	function at(days, hour) {
		var now = new Date();
		return new Date(now.getFullYear(), now.getMonth(), now.getDate() + days, hour);
	}

	var quick = {
		hour: function () {
			return new Date(Date.now() + 60 * 60 * 1000);
		},
		evening: function () {
			return at(0, 18);
		},
		morning: function () {
			return at(1, 8);
		},
	};

	// Too close to 18:00, "this evening" is of no use. The page may stay open.
	function hideEvening() {
		evening.hidden = Date.now() >= at(0, 18) - 30 * 60 * 1000;
	}
	hideEvening();
	document.addEventListener("visibilitychange", hideEvening);
	setInterval(hideEvening, 15 * 1000);

	function send(time) {
		form.elements.at.value = time.toISOString();
		// A repeating reminder follows the clock here.
		form.elements.zone.value = Intl.DateTimeFormat().resolvedOptions().timeZone;
		form.querySelectorAll("button").forEach(function (b) {
			b.disabled = true;
		});
		form.submit();
	}

	form.querySelector(".remind-quick").addEventListener("click", function (e) {
		var b = e.target.closest("[data-remind]");
		if (b) send(quick[b.dataset.remind]());
	});
	// Without a time zone, as the picker's value is, a date is a local one.
	form.addEventListener("submit", function (e) {
		e.preventDefault();
		send(new Date(picker.value));
	});
	picker.addEventListener("input", function () {
		picker.setCustomValidity(picker.value && new Date(picker.value) <= new Date() ? "That time has passed. Pick a later one." : "");
	});
})();
