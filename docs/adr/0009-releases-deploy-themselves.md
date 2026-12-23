# 9. Releases deploy themselves

- **Status:** Accepted
- **Tickets:** #44 (setup in [`docs/deploy-vps.md`](../deploy-vps.md)), #161 (the demo instance), #248 (every instance)

## Context

The server runs on a VPS that also hosts other projects, such as johansundell/angel. Installing each release by hand is easy to forget, and a bad release must not leave the server down.

## Decision

- Publishing a GitHub release (not a prerelease) runs the `Deploy` workflow. It can also be run by hand to deploy any tag. It connects to the VPS over SSH and sends the tag. That is all it does.
- The server's own **`deploy.sh`** (root-owned, installed on the VPS) downloads the release, checks its SHA-512 checksum, and updates **every instance** on the VPS: it replaces `scribble-server` and restarts the service.
- `deploy.sh` **finds the instances itself**, by name. The main server is `/opt/scribble`, with the service `scribble-server`, and goes first. Every `/opt/scribble-<name>` that holds a `scribble-server` is another one, with the service `scribble-<name>`. Each has its port in its own `.env`.
- If an instance's `/healthz` doesn't answer within about 30 seconds, `deploy.sh` **rolls back** that instance to the previous binary. It still updates the rest, and ends with an error.
- GitHub logs in as a shared **`deploy` user**, with one SSH key per project. Each key has a **forced command**, so scribble's key can run scribble's `deploy.sh` and nothing else.

## Consequences

- The server is almost always on the newest release, so the clients are the side that falls behind ([ADR 8](0008-api-level-and-minimum-client-level.md)).
- A new instance needs no change to the script, the workflow or the GitHub secrets. The public demo (#161, [`docs/demo.md`](../demo.md)) is an instance like any other. Every instance but the main server also gets the release's `sn`, because the demo's nightly reset uses it.
- After a failed deploy, the instances can be on different releases. A red Deploy run does not always mean that the main server was rolled back: the log ends with a result per instance.
- GitHub never gets a shell or file access on the VPS. Changing what a deploy does means changing the script on the server by hand. That includes the script that finds the instances (#248): it must be copied to the VPS once.
- `/healthz` must stay unauthenticated, and must answer 200 only when the storage works (it answers 503 otherwise).
