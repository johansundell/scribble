# 20. Reminders are sent with Web Push

- **Status:** Accepted
- **Tickets:** #361, #363

## Context

A note can have reminders, and each must reach a phone at its time, also with Scribble closed. The web app is the only client on a phone, and a page can't wake itself up, so something has to reach the phone from outside. The phones are Android phones with Chrome.

- **ntfy** is a separate app on each phone. It needs a topic to subscribe to, and a server, ours or theirs, that reads each message. A tap opens the browser rather than the home-screen app.
- **Web Push** is built into the browser. The server sends an encrypted message to the browser's push service, which wakes a service worker that shows a notification. It needs HTTPS, which every instance has.

## Decision

- **Web Push**, with `github.com/SherClockHolmes/webpush-go` for the encryption. There is nothing to install and no setting: reminders are on wherever the web app is, except on a public demo, where anyone could set them.
- **The server's push keys (VAPID) are made once and kept in the database**, with the devices and the reminders. A restored backup still reaches the same devices.
- **The service worker (`sw.js`) shows notifications and opens the note when one is tapped, nothing else.** It caches nothing, so the web app stays online only ([ADR 6](0006-web-app-is-online-only.md)).
- **A message holds the note's title, its path and when it was due**, never the note's text. The title is the one at the time of sending.
- **The server looks for due reminders every 15 seconds**, in one goroutine (package `reminders`). A reminder counts as sent once a push service has accepted it for at least one device. Until then it is kept and tried again, with waits that grow to an hour. A late reminder is better than a lost one, so it is always sent, and says when it was due.
- **A device is known by a cookie** with the hash of its push address. Logging out can then turn its notifications off without JavaScript. An expired session leaves them on.
- **A reminder is not part of the note.** Setting one changes neither the revision, the seq nor the history, and the API, `sn` and the desktop app don't have reminders.
- **A repeating reminder (#363) follows a fixed schedule**, worked out from its first time in the time zone of the browser that set it. So 08:00 stays 08:00 when summer time starts or ends, and one on the 31st comes on the last day of shorter months and then goes back to the 31st. Adding hours in UTC, or a month to the last time, would lose both. The zones are built into the server (`time/tzdata`).
- **A repeating reminder is one row that moves on to its next time once sent.** Of several missed times only the latest is sent, since the older ones say nothing new. For the same reason a push service keeps only the last one for a phone that is off (the message's topic). One-time reminders are each about something of their own, so they are all sent.
- **Done is saved as a time on the reminder, not as a tick.** The box is ticked while that time is later than the last time on the schedule, so nothing has to clear it. Done doesn't move the schedule, and like the reminder it is not part of the note.

## Consequences

- The push service (Google's, for Chrome) learns that a message was sent to a device and when, but can't read it.
- An archive holds the private push key and the devices' push addresses. Whoever has one can send notifications to those devices, on top of reading every note.
- A server restored from an archive while the old one still runs sends the same reminders too.
- "Accepted by a push service" is not "seen". A phone that is off gets the reminder when it is back on, and the phone's battery saving can delay it.
- If the server stops between a push service accepting a reminder and the database saving that, the reminder is sent twice. The phone shows it once if the first is still there, but alerts both times: a repeating reminder has to alert again while its last notification is still on the phone (`renotify`).
- Clearing the browser's data drops the subscription without telling the server. The push service then answers 404 or 410, and the device is forgotten.
- iPhones allow Web Push only in a home-screen app. That should work, but is not tested.
