---
name: bump-release
description: Bumps the version, runs the tests, commits and pushes to the default branch, and publishes a GitHub release with make release. Use when asked to bump the version, cut or publish a release, or /bump-release.
---

# Bump and release

`make bump-release` does the whole release through `scripts/bump-release.sh`. The user asking for a release is the go-ahead for its commit and push to the default branch.

1. **Pick the bump.** Patch unless the user names `minor`, `major` or a version.
2. **Check what the script does not.** It looks only for `gox`, `github-release`, `gh` and `GITHUB_TOKEN`. Done when `docker info` succeeds and `fyne-cross` is on `PATH` (`make deps` installs it): `make release` builds the Windows `scribble-gui.exe` with it, in Docker.
3. **Release.** Run it in the background, since it builds and then waits for CI to pass on the version commit, often a few minutes:

   ```bash
   make bump-release              # patch
   make bump-release BUMP=minor   # or major, or v1.2.3
   make bump-release DRY_RUN=1    # checks and tests only, on any branch
   ```

   Done when it prints `Released <version>`. Releases are made in the `scribble/master` worktree; from a session isolated in another worktree, hand the command to the user to run there. The script refuses a dirty tree, any branch but the default one, and failing tests; report the refusal and let the user decide.
4. **Verify.** Publishing the release starts two workflows; watch their runs for the new tag at the same time. Done when all of these hold, or you have reported what failed:
   - `Deploy` succeeded, and its log ends with `deployed <version>` (it installs the release on the VPS, see `docs/deploy-vps.md`).
   - `Release macOS GUI` succeeded.
   - `gh release view <version>` lists the archives, with `scribble-gui_<version>_darwin_*` from that workflow among them.

**If `make release` fails**, the version commit is already pushed. If CI failed, nothing was published, and the error links to the run. Fix the cause (or rerun CI if the failure was temporary), then run `make release` alone, which waits for CI again; `make bump-release` again would skip a version.
