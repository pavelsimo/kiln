# Working on kiln

kiln is a Go CLI (Cobra) plus 6 lean agent skills that the CLI embeds and installs.

## Layout

```
cmd/                    Cobra commands, one file per command; human output lives here
internal/
  assets/skills/        the 6 skills kiln installs (source of truth, embedded)
  assets/templates/     config.yaml, PROJECT.md, verify skeletons, PR template, pointer block
  install/              kiln init and kiln update
  doctor/ status/ checks/ attest/ verdict/ ready/ release/ lock/ config/
  gitx/ ghx/ run/       thin wrappers over git and gh, with a fake runner for tests
docs/                   the GitHub Pages site, hand-written HTML (no build step)
```

## Commands

```bash
make build      # bin/kiln
make test       # go test with coverage
make lint       # golangci-lint
make fmt        # gofumpt + goimports
make ci         # fmt-check, lint, test, build
make docs       # preview the docs site at http://localhost:8000
```

## Rules

- Facts in code, judgment in skills. If git or gh can answer a question deterministically, it belongs in the binary, never in a skill. The binary never calls a model and never edits code.
- Every query command supports `--json`. stdout is data, stderr is progress and errors.
- Exit codes: 0 ok, 1 runtime error, 2 bad usage, 3 the answer is no.
- When you change a command's behavior, update `docs/cli.html` and any skill that calls it.
- Docs and skills use a conversational tone and never use em-dashes or en-dashes.
- Commits use gitmoji plus Conventional Commits, for example `✨ feat: add kiln checks --run`. No AI co-author trailers.

<!-- kiln:start -->
## Kiln

This repo uses [kiln](https://github.com/pavelsimo/kiln): coding-agent skills backed by a Go CLI.
Start tasks at `.kiln/skills/kiln/SKILL.md` (`/kiln`). Read `.kiln/PROJECT.md` before you work.

- Use the `kiln` binary for facts and gates: `kiln status`, `kiln start`, `kiln checks --run`,
  `kiln attest`, `kiln verdict`, `kiln ready`, `kiln merge`, `kiln release plan` (all support `--json`).
- Merges happen only through `kiln merge`, which refuses unverified or red PRs.

This block is managed by `kiln init` and `kiln update`. Everything outside the markers is yours.
<!-- kiln:end -->
