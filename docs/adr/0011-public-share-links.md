# 11. Public, read-only share links

- **Status:** Accepted (built in #83; amended by [ADR 15](0015-share-links-can-grant-edit.md), which adds edit links)
- **Tickets:** #83, #142, #145, #160, #210, #213, #227, #282, #323, #355

## Context

Reading one note on someone else's phone, or on your own without logging in, means typing the PIN on it ([ADR 5](0005-web-pin-login-and-shared-api-token.md)). The PIN opens every note for reading and writing, so it should not be typed on a borrowed device or handed to anyone.

## Decision

- A note can be **shared**: the server gives it a random 128-bit token (hex, in `notes.share_token`) and `GET /s/<token>` shows that note to anyone, read-only, with no session. It is the one web page outside the web app's own pages ([ADR 4](0004-web-app-is-server-rendered.md)) and the one way to read a note without the PIN or `AUTH_TOKEN`.
- Notes are **private by default**. Sharing is per note, from the note's Share pane, which also shows the link as a QR code drawn on the server as inline SVG, so no third party sees the link. The desktop app does the same from its Share dialog (#142), over `GET`, `POST` and `DELETE /notes/:id/share`, drawing the QR code itself. While the web app is off the API neither makes a link (501) nor shows one made earlier, since it would only answer 404.
- **Revoking** clears the token: the link answers 404 at once, the same as a token that never existed. Sharing again makes a new token. Deleting a note revokes its link.
- **Expiry** (#145): a link is made to work for 1 hour, 1 day, 7 days, 30 days or never (the default), stored in `notes.share_expires_at` (NULL for never). Past it, the link answers 404 like a revoked one (Update, #210: 410, with the page below) and the note reads as private; sharing again makes a new token rather than reviving the old one.
- The public page shows the note and nothing else. (Update, #160: it loads `copy.js`, which adds a Copy button to the note's code blocks and nothing else.) (Update, #213: it has the web app's brand header, the logo, name and tagline, but none of the app's controls.) (Update, #227: the brand's logo and name link to `/`, which sends a visitor without a session to the same PIN screen as the `[[links]]`, so it reveals nothing new.) Its `[[links]]` and `#project` tags go to the PIN screen, and are never marked missing, so the page does not reveal which other notes exist. It is sent with `Referrer-Policy: no-referrer` so the token does not leak to sites the note links to.
- **Style** (#323): the public page is in the style (colours, font and corners) that whoever shared the note was using when the link was made, stored in `notes.share_style` (NULL for the default). It is the sharer's and not the visitor's, since the page is something the sharer sends. It stays with the link: picking another style later, or sharing a live link again, doesn't change it, and links from before #323 are in the default style. Light or dark follows the visitor's system. The web app and the desktop app send their current style when they make a link, as the server doesn't otherwise know it, and the server writes it into the page. The page for a link that no longer works is in the default style. (Update, #355: `sn share` makes links too. `sn` has no style, so their pages are in the default one.)
- A link that no longer works shows a small page saying so (#210), with nothing of the note: "This link has expired" with 410 while the expired token is still on the note, otherwise "This link is not available" with 404. Revoked, deleted and never-made tokens can't be told apart (the token is gone), so they share the 404 page. The page tells the visitor to ask the sender for a new link.
- Share links are part of the web app: with `WEB_PIN` unset they answer 404 like every web app path.

## Consequences

- Whoever has a link can read that note until it expires or is revoked; the token is the only key, so it is treated like a password (no-store, no referrer, not request-logged).
- Sharing is not an edit: it changes neither revision nor seq, so synced clients and note history ignore it. (Update, #282: note history still does, but the desktop app now marks shared notes in its list. Revision and seq stay as they are; `GET /changes` lists every shared note each time instead, see [ADR 2](0002-sync-with-seq-and-tombstones.md).)
