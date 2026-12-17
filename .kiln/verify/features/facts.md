---
feature: facts
sources: ["cmd/checks.go", "cmd/attest.go", "cmd/verdict.go", "cmd/start.go", "cmd/release.go", "internal/checks/**", "internal/attest/**", "internal/verdict/**", "internal/release/**", "internal/gitx/**"]
---
# kiln start, checks, attest, verdict, release plan

How a user reaches it: skills call these with `--json`; people run them in a terminal.

Drive:
1. Add an executable check to `$SANDBOX/.kiln/verify/checks.yaml`, run `"$KILN" -C "$SANDBOX" start dark-mode --no-fetch --base main --json`, commit a matching file in the worktree, then `checks --base main --run --json` executes it and exits 0.
2. Run `attest verify VERIFIED --base main`, confirm `verdict --base main --only verify` exits 0 and plain `verdict --base main` exits 3; then `attest review PASS --base main` and `verdict --base main` exits 0.
3. Squash onto main as `✨ feat: add dark mode (#42)`, then `release plan --ref main --json` gives `0.1.0`.

Capture: each command's output and exit code.
