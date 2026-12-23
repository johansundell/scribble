# Agent Guidelines

## Ticket & Branching Workflow

When working on a ticket or issue, always create a dedicated branch before making any changes:

- **Branch Naming**: `<type>/<ticket-id>-<short-description>`
  - Types: `feat`, `fix`, `chore`, `docs`, `refactor`
  - Examples: `fix/118-config-read-env-twice`, `feat/50-debug-access-log`, `chore/48-cleanup`
- **Base Branch**: Always branch off the latest `master`.
- **Isolation**: Keep all changes, tests, and commits strictly within the ticket branch. Do not commit directly to `master`. **Exception**: Release version bumps (`chore: bump version to vX.Y.Z`) and release tagging via `make release` (or `make bump-release`) may commit and push directly to `master` when executing the release workflow.
- **Pull Requests**: Every issue must have its own dedicated branch and pull request (`gh pr create`).
- **Merging**: Always ask the user for explicit confirmation before performing **any** merge—including merging `master` (or another branch) into a feature branch (`git merge` / `git rebase`) and merging a pull request (`gh pr merge`). Never run a git merge or PR merge automatically without asking first.

## No backward compatibility (one instance per person)

Each person has their own Scribble instance ([ADR 19](docs/adr/0019-one-instance-per-person.md)). A release updates every server and its web app automatically. The `sn` CLI and the desktop app are updated by hand, so another person's can be older than their server.

- Don't add fallbacks, version checks, feature detection or compatibility shims for older servers, clients or API shapes. The minimum client level below is the only version check.
- When behaviour moves (for example, from the client to a server endpoint), change both sides in the same issue and delete the old path.
- **A breaking API change must raise the minimum client level** in the same issue. A change is breaking when a client from an earlier release would stop working or misread the answer: an endpoint or field is removed or renamed, or its meaning changes. Raise `APILevel` in `router/apilevel.go` and `client/client.go` by one, and set `minClientAPI` to the new level. Outdated clients then get "too old, download the latest release" ([ADR 8](docs/adr/0008-api-level-and-minimum-client-level.md)). The login (`/oauth/token`) is outside that check, so a breaking change there needs its own message. Adding an endpoint or field raises only `APILevel`; a new `/healthz` field raises nothing.
- In a spec, decide a "what about older versions?" question as "not supported", without asking.

## Agent skills

### Issue tracker

Issues and specs are tracked in GitHub Issues (`gh` CLI), with a dedicated branch and PR per issue (always ask before any branch merge or PR merge). See `docs/agents/issue-tracker.md`.

### Triage labels

Uses the default five canonical triage labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout (`GLOSSARY.md` at the repo root and `docs/adr/`). See `docs/agents/domain.md`.

### Release workflow

Bump version and publish releases via the `bump-release` skill or `make bump-release`. See `.agents/skills/bump-release/SKILL.md`.

## Code navigation and edits (Gortex)

This repo is indexed by Gortex. When the `gortex` MCP tools are available, use them for source code instead of shell reads, `grep`, or hand-written file edits. The graph shows callers, tests and blast radius that text search misses.

- **Find and read**: start a coding task with `explore` (`operation: "task"`, or `"localize"` when you only need to find code). Look up one symbol with `search`, read it with `read`, and follow references with `relations` or `trace`.
- **Before an edit**: run `change(operation: "impact")`. For a signature change, also run `change(operation: "verify")`.
- **Edit**: write with `edit` or `refactor`.
- **After an edit**: run `change(operation: "detect")`, then `tests`, `guards` and `contract` on the changed symbols.
- **Shell**: use it for git, `gh`, `go test`, `make` and other work that is not reading or editing source.
- **No Gortex**: when the tools are not available, say so once and use your normal tools.

<!-- gortex:communities:start -->
## Community Skills

| Area | Description | Explore |
|------|-------------|---------|
| Gui 4 Dirs Fyne Io Fyne V2 Test | 1362 symbols | `analyze(operation:"communities", id:"community-35")` |
| Router 6 Dirs | 1213 symbols | `analyze(operation:"communities", id:"community-136")` |
| Handlers 8 Dirs Noteerror | 915 symbols | `analyze(operation:"communities", id:"community-58")` |
| Sn 6 Dirs | 648 symbols | `analyze(operation:"communities", id:"community-159")` |
| Offline 3 Dirs | 573 symbols | `analyze(operation:"communities", id:"community-121")` |
| Replica 6 Dirs | 561 symbols | `analyze(operation:"communities", id:"community-124")` |
| Handlers 8 Dirs Github Com Gin Gonic Gin | 535 symbols | `analyze(operation:"communities", id:"community-59")` |
| Client 8 Dirs | 483 symbols | `analyze(operation:"communities", id:"community-7")` |
| Gui 7 Dirs | 479 symbols | `analyze(operation:"communities", id:"community-33")` |
| Sn 4 Dirs | 470 symbols | `analyze(operation:"communities", id:"community-20")` |
| Gui 16 Dirs | 459 symbols | `analyze(operation:"communities", id:"community-57")` |
| Fmsodata 7 Dirs | 430 symbols | `analyze(operation:"communities", id:"community-23")` |
| Gui 10 Dirs | 382 symbols | `analyze(operation:"communities", id:"community-15")` |
| Store 2 Dirs Createnote | 362 symbols | `analyze(operation:"communities", id:"community-171")` |
| Auth 4 Dirs | 359 symbols | `analyze(operation:"communities", id:"community-1")` |
| Router 1 Dirs | 273 symbols | `analyze(operation:"communities", id:"community-134")` |
| Gui 9 Dirs | 249 symbols | `analyze(operation:"communities", id:"community-44")` |
| 8 Dirs Errorf | 235 symbols | `analyze(operation:"communities", id:"community-146")` |
| 8 Dirs Loadsettings | 228 symbols | `analyze(operation:"communities", id:"community-138")` |
| Logqueue 1 Dirs | 214 symbols | `analyze(operation:"communities", id:"community-63")` |

<!-- gortex:communities:end -->
