// The service worker (#361, ADR 20). It shows the reminders the server pushes
// and opens the note when one is tapped. It caches nothing and answers no
// requests: the web app stays online only (ADR 6). reminders.js registers it.
"use strict";

// A reminder this late says when it was due.
var LATE = 5 * 60 * 1000;

// Use a new version at once; no open page depends on the old one.
self.addEventListener("install", function () {
	self.skipWaiting();
});

self.addEventListener("push", function (e) {
	var r = e.data.json(); // reminders.message
	var due = new Date(r.due);
	var options = {
		icon: "/assets/img/icon-192.png",
		// A reminder shows once, also when it is sent twice or comes round
		// again (#363), but each time it alerts.
		tag: "reminder-" + r.id,
		renotify: true,
		data: { path: r.path },
	};
	if (Date.now() - due > LATE) {
		options.body = "Was due " + new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(due);
	}
	e.waitUntil(self.registration.showNotification(r.title, options));
});

// openWindow opens the home-screen app where it is installed. An open page is
// left alone, since it may hold unsaved text.
self.addEventListener("notificationclick", function (e) {
	e.notification.close();
	e.waitUntil(self.clients.openWindow(e.notification.data.path));
});
