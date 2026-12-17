<!-- kiln:start -->
## Kiln

This repo uses [kiln](https://github.com/pavelsimo/kiln): coding-agent skills backed by a Go CLI.
Start tasks at `.kiln/skills/kiln/SKILL.md` (`/kiln`). Read `.kiln/PROJECT.md` before you work.

- Use the `kiln` binary for facts and gates: `kiln status`, `kiln start`, `kiln checks --run`,
  `kiln attest`, `kiln verdict`, `kiln ready`, `kiln merge`, `kiln release plan` (all support `--json`).
- Merges happen only through `kiln merge`, which refuses unverified or red PRs.

This block is managed by `kiln init` and `kiln update`. Everything outside the markers is yours.
<!-- kiln:end -->
