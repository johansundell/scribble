# 15. Share links can grant edit

- **Status:** Accepted (amends [ADR 11](0011-public-share-links.md))
- **Tickets:** #195, #197, #157, #323, #329, #355

## Context

A share link ([ADR 11](0011-public-share-links.md)) lets anyone with it read one note without the login. Sometimes the person with the link should also fix a typo or add to a list, and handing them the authenticator ([ADR 13](0013-web-totp-authenticator-login.md)) would open every note.

## Decision

- A note can have an **edit link** beside its view link: `/e/<token>`, with its own token (128 random bits in hex, `notes.share_edit_token`), its own expiry (`notes.share_edit_expires_at`, NULL for never) and when it was made (`notes.share_edit_created_at`). The two links are shared, given an expiry and revoked on their own; a view token opens nothing at `/e/` and an edit token nothing at `/s/`. A new edit link gets a new token and a new creation time. Deleting the note clears both links. Like the view link, making or revoking an edit link is not an edit: it changes neither revision nor seq.
- Whoever has the link can, with no session:
  - read the note at `/e/<token>`, rendered as `/s/` renders it, with its expiry, Edit and History;
  - edit it at `/e/<token>/edit` with the web app's editor (same size limit, same Reload or Overwrite on a stale revision). A save that changes the title line is refused, since only a rename rewrites the `[[links]]` to the note. Each save is its own version in the history, with reason `share-edit` ("Edited via link"), never merged with the one before. (#197) The editor has the app's Markdown toolbar without Link to note, which lists the notes, a Preview tab that posts to `/e/<token>/preview` and renders as `/e/` does, and Markdown help without the `[[links]]` and `#project` rows;
  - see the versions made since the link was (`share_edit_created_at`, by each version's last save) at `/e/<token>/history`, so text removed before sharing stays hidden. They can't restore one.
- They can't rename, delete, pin or share the note.
- Every `/e/` page is sent with `Referrer-Policy: no-referrer`, `X-Robots-Tag: noindex` and `no-store`, and answers 404 for an unknown or revoked token or a deleted note, and while the web app is off. An expired token answers 410. The page routes (`/e/<token>`, its editor and its history) answer with the link-gone page of ADR 11 (#210); preview, image upload and a tick (#329) answer with the bare status, and a save shows the editor again with its text.
- The save and the preview take no same-origin check: the key is the token in the path, not a cookie a cross-site form could ride on, and with `no-referrer` browsers send `Origin: null`.
- The web app's share pane has two sections, View link and Edit link, each with its own expiry, Share, Revoke, URL and QR code; the edit section warns that anyone with the link can change the note. `GET /notes/:id/share` adds `edit_url` and `edit_expires_at`.
- **Note (#157):** the API can now make and revoke an edit link (`POST` and `DELETE /notes/:id/share/edit`, API level 8), and both `POST`s take an expiry (`{"ttl": "1h"|"1d"|"7d"|"30d"|"never"}`). The desktop app's Share dialog has a View link tab and an Edit link tab, like the web pane. A new edit link defaults to expiring in 1 day, in the web pane and the desktop app; the view link still defaults to never. (Update, #355: `sn share` has the same defaults.)
- **Note (#323):** an edit link has a style of its own (`notes.share_edit_style`), which works as the view link's does ([ADR 11](0011-public-share-links.md)) and applies to its note, editor and history pages.
- **Note (#329):** a task's checkbox on `/e/<token>` can be ticked. The page posts which task, its wanted state and the page's revision to `/e/<token>/task`, never the whole note, and on another revision nothing is saved. It has the save's rules: no session, no same-origin check, and nothing saved through a link that has expired or been revoked. A task on the title line can't be ticked. Ticks are the exception to "never merged": a tick is merged into the newest version if that is also a `share-edit` made less than 5 minutes ago ([ADR 7](0007-note-history.md)), so ticking off a list is one version.

## Consequences

- Whoever has an edit link can change that note's text until it expires or is revoked. The owner sees each of their saves in the history and can restore what was there before.
- The edit token is a password for one note, kept like the view token: no-store, no referrer, not request-logged.
