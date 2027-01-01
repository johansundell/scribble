# 19. One instance per person

- **Status:** Accepted
- **Tickets:** #250, #248 and #249 (deploying and installing instances), #94 (multi-user in one server)

## Context

Scribble was built for one person, and a server has no notion of users: whoever logs in sees every note. Now a second person is getting their own notes. The agent guidelines ruled out all backward compatibility because the server and every client belonged to one owner and were updated together, and asked for a new decision once that changed.

Two things differ with a second person. Their notes must be kept apart from the first person's. And a release updates every server by itself ([ADR 9](0009-releases-deploy-themselves.md)), while `sn` and the desktop app on their computer are updated when they get to it: `sn` by hand, the desktop app with a click since #370.

## Decision

- **Each person gets their own instance**: a separate server on the same VPS, with its own address, secrets, notes and backups. [`install-instance.md`](../install-instance.md) installs one.
- **The news is the one thing instances share** (#347): one line of text under the logo and at the top of the desktop app, in a file outside every instance's folder (`NEWS_FILE`). Anyone with their own instance can set it with `sn news` or in the desktop app. Notes, logins and backups stay separate. The public demo has no news, because anyone can log in to it.
- **Not multi-user in one server, for now.** #94 plans a database per user, but its login and routing are not designed. Separate instances need no change to the server, and one person's notes, logins and lockout can't affect another's. That is enough for a few people. #94 stays open.
- **Still no backward compatibility.** Every server is almost always on the newest release, so there are no shims, fallbacks or version checks for older clients, beyond the minimum client level. A breaking API change removes the old path.
- **A breaking API change must raise the minimum client level** ([ADR 8](0008-api-level-and-minimum-client-level.md)), in the same change. Until now, the only user could just update their own clients. Another person's outdated client must get the "too old, download the latest release" message (426) rather than fail in unclear ways.

## Consequences

- Each person costs one service, one database, one backup job and one certificate, plus an address and an nginx site. Backups must be copied off the VPS for each instance.
- A release restarts every instance, and one can fail and be rolled back while the others are updated.
- People can't share notes inside scribble, only through share links and edit links. Shared notebooks would need #94.
- After a breaking change, an outdated `sn` stops working until it is updated. An outdated desktop app stops syncing and goes read-only, and keeps its queued edits for the newer version to send. The web app comes from the server, so it always matches.
- The 426 check covers the notes API, but not the login (`/oauth/token`). A breaking change to the login needs its own way to tell old clients.
