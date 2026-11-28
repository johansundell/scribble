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
