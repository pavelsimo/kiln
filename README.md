<p align="center"><img src="docs/assets/banner.png" alt="kiln: coding-agent skills backed by a Go CLI" width="100%"></p>

[![release](https://img.shields.io/github/v/release/pavelsimo/kiln?style=flat-square&color=ff6b2b)](https://github.com/pavelsimo/kiln/releases)
[![license MIT](https://img.shields.io/badge/license-MIT-ffae42?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25-8fabbb?style=flat-square&logoColor=white)](https://go.dev)
[![docs](https://img.shields.io/badge/docs-pavelsimo.github.io%2Fkiln-e0503a?style=flat-square)](https://pavelsimo.github.io/kiln)

Give kiln a task and your coding agent builds it in an isolated worktree, proves the change works on the real app, cleans and reviews the diff, and opens a ready PR. Works with Claude Code, Codex and Cursor, with zero GitHub labels, zero mandatory issues, and zero log files committed to your repo.

It has two halves. **Six lean skills** supply engineering judgment (data shape first, smallest diff, real-surface proof, evidence-only review). A **Go binary** checks every fact over `git` and `gh`, runs path-scoped standing checks, tracks SHA/patch-id attestations in git notes, and refuses to merge anything red or unverified.

## Install

On Windows, you can install kiln with WinGet once Microsoft approves the first submission.

```powershell
winget install pavelsimo.kiln
```

You can also install with Homebrew or Go.

```bash
brew install pavelsimo/tap/kiln
# or: go install github.com/pavelsimo/kiln@latest
```

## Quick start

```bash
kiln init                                   # installs 6 skills, config.yaml, PROJECT.md, verify/
```

Then, in your agent:

```text
/kiln-onboard                               # learns your stack, real commands, and how to drive your app
/kiln "add a dark mode toggle to settings"  # worktree -> build -> verify -> review -> PR -> merge
```

By default, kiln builds in an isolated worktree and stops once before merging (plus before coding on large or protected-path tasks).

## Learn more

- [Get started](https://pavelsimo.github.io/kiln/getting-started.html): install, onboard, first task
- [Concepts](https://pavelsimo.github.io/kiln/concepts.html): principles, verification, attestations, gates
- [Skills](https://pavelsimo.github.io/kiln/skills.html): all 6 skills
- [CLI reference](https://pavelsimo.github.io/kiln/cli.html): every command, flag and exit code

## License

[MIT](LICENSE)
