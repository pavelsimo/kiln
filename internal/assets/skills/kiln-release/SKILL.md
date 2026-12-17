---
name: kiln-release
description: Cuts a release of what the default branch already has. Uses `kiln release plan --json` for version and grouped commits, polishes CHANGELOG.md, lands a release PR, always stops at the release gate, merges via `kiln merge`, tags the merge SHA, and publishes.
disable-model-invocation: true
---

# kiln-release

Ship what the default branch already has. Version and commit grouping come from `kiln release plan --json`. The release gate stops in every autonomy mode.

## Arguments

| You type | Maps to |
|---|---|
| `/kiln-release` | `kiln release plan --json` |
| `/kiln-release 2.0.0` (or `v2.0.0`) | `kiln release plan --json --version 2.0.0` |
| `/kiln-release --pre rc` | `kiln release plan --json --pre rc` |

Strip a leading `v` before passing `--version`.

## Steps

1. **Preflight.** Confirm `gh auth status`, clean working tree (`git status --short`), and fresh tags (`git fetch origin --tags`). If an open PR already exists for `kiln/release-v<version>`, continue from it.

2. **Plan the version.**

   ```bash
   kiln release plan --json --ref origin/<default>
   ```

   Pass `--version` or `--pre` if requested. Exit `3` means the tag already exists or nothing releasable merged since the last tag: report why and stop. Never hand-edit the version; use `--version` if the user wants an override.

3. **Create the release worktree and update the changelog.**

   ```bash
   kiln start release-v<version> --json
   ```

   Start from the plan's `changelog` draft and polish the wording for readers (keep `(#N)`, drop invisible internal noise, mark breaking changes **BREAKING**). Insert below `## [Unreleased]` in `CHANGELOG.md` and update the compare links. Bump the version in any `release.version_files` listed in `.kiln/config.yaml`.

4. **Open the release PR.** Stage explicit paths, commit `🔖 chore(release): v<version>` (no AI attribution), push `kiln/release-v<version>`, and open a ready PR. Wait for CI to go green (`kiln ready <pr> --json` checks CI on housekeeping branches).

5. **Decide publish route.** With `publish: auto`, inspect `.github/workflows/*.yml`:
   - workflow triggered by `on: push: tags:` matching the tag -> **tag** route (push the tag and watch the workflow)
   - workflow on `release: types: [published]` or neither -> **gh** route (create the GitHub Release directly)

6. **Release gate (always stops, in every autonomy mode).** Show the version, changelog section, `kiln ready <pr> --json`, and publish route. Wait for an explicit yes before continuing.

7. **Merge, tag, and publish.** From the main checkout:

   ```bash
   kiln -C <main-checkout> merge <pr> --json
   ```

   Tag the exact `merge_sha` returned by `kiln merge`, verify it points to `merge_sha`, and push only that tag:

   ```bash
   git fetch origin
   git tag -a <tag> <merge_sha> -m "release <tag>"
   git push origin <tag>
   ```

   - **tag route:** watch the triggered workflow (`gh run list --workflow <file> --branch <tag> --limit 1`, then `gh run watch <id> --exit-status`) and read back `gh release view <tag>`.
   - **gh route:** run `gh release create <tag> --verify-tag --title "<tag>" --notes-file <notes>` (add `--prerelease` for `--pre`) and read back `gh release view <tag>`.

## Rules

- Never skip the release gate.
- Never force-push, delete, or move a tag, and never run `git push --tags`. Fix a bad release with a patch release.
- Merge only through `kiln merge`, and tag only the `merge_sha` it returns.
