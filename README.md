<p align="center"><img src="docs/assets/banner.png" alt="kiln: Ship verified code with coding agents." width="100%"></p>

[![release](https://img.shields.io/github/v/release/pavelsimo/kiln?style=flat-square&color=ff6b2b)](https://github.com/pavelsimo/kiln/releases)
[![license MIT](https://img.shields.io/badge/license-MIT-ffae42?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25-8fabbb?style=flat-square&logoColor=white)](https://go.dev)
[![docs](https://img.shields.io/badge/docs-pavelsimo.github.io%2Fkiln-e0503a?style=flat-square)](https://pavelsimo.github.io/kiln)

Give kiln a task and your agent builds it in an isolated worktree, proves it works on the real app, reviews the diff, and opens a ready PR. `kiln merge` refuses anything red or unverified.

Works with Claude Code, Codex and Cursor. No GitHub labels, no mandatory issues, and no log files committed to your repo.

## Install

```bash
# Linux and macOS (verifies SHA-256, installs to ~/.local/bin)
curl -fsSL https://pavelsimo.github.io/kiln/install.sh | sh

# Homebrew
brew install pavelsimo/tap/kiln
```

Also available via Go (`go install github.com/pavelsimo/kiln@latest`) and WinGet (`winget install pavelsimo.kiln`, pending Microsoft approval).

## Quick start

```bash
kiln init
```

Then, in your agent:

```text
/kiln-onboard                               # learns your stack and how to run and verify your app
/kiln "add a dark mode toggle to settings"  # worktree -> build -> verify -> review -> PR -> merge
```

By default, kiln stops before merging (and before coding on large or protected-path tasks).

## Learn more

- [Get started](https://pavelsimo.github.io/kiln/getting-started.html): install, onboard, first task
- [Concepts](https://pavelsimo.github.io/kiln/concepts.html): principles, verification, attestations, gates
- [Skills](https://pavelsimo.github.io/kiln/skills.html): all 6 skills
- [CLI reference](https://pavelsimo.github.io/kiln/cli.html): every command, flag and exit code

## License

[MIT](LICENSE)
