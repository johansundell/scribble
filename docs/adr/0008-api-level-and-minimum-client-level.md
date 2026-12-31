# 8. API level and a minimum client level, rather than versioned paths

- **Status:** Accepted
- **Tickets:** #57, #103, #370

## Context

The server deploys itself on every release ([ADR 9](0009-releases-deploy-themselves.md)), so it is almost always the newest piece. The risk is old clients: a desktop app or CLI on another machine that was never updated. At the time of this decision, desktop apps were updated by hand from the GitHub release page, with no updater (see the update below). Clients already installed know nothing about any version check.

## Decision

- The server has an integer **API level** (1 at first; 2 since note history, #55). It sends it in `X-Scribble-API` on every response and in `/healthz`.
- **The API only grows.** Adding endpoints or fields raises the API level. There are no versioned paths like `/v2/notes`.
- New `/healthz` fields (such as `"schema"`, #103) don't raise the level. `/healthz` is a diagnostic that every level answers.
- A second constant, the **minimum client level** (`minClientAPI`), is raised only by a breaking change: an endpoint or field renamed or removed, or a meaning changed.
- Clients send `X-Scribble-Client: <name>/<api level> <version>`. A request without it counts as level 1, which covers every client released before this. A client below the minimum gets **426 Upgrade Required** with a plain-text message that links to the latest release, so even old clients print it.
- When the server's version is newer than the client's, the client says so, without refusing anything.
- **Update (#370): the released desktop apps replace themselves**, on Windows and macOS. **Update and restart** takes the place of the links to the release page. It downloads the release the server runs from GitHub, checks its SHA-512, swaps the app and starts it.
  - It never updates without a click.
  - The checksum comes from the same GitHub release, so it catches a broken download but not a hijacked GitHub account. `install-sn.sh` and `deploy.sh` trust GitHub in the same way.
  - `sn`, and a desktop app built from source, are still updated by hand.

## Consequences

- There is one set of paths to maintain. A breaking change refuses old clients with a clear message, instead of letting them fail in odd ways.
- An old desktop app that gets 426 stops syncing, and keeps its queued edits on disk for a newer version to send.
- Clients must be updated before a breaking change is deployed, or they stop working until they are: the desktop app with a click, `sn` by hand.
- The macOS app is uploaded some time after a release is published. Until then, updating to that release says to try again in a few minutes.
