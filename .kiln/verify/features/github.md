---
feature: github
sources: ["cmd/status.go", "cmd/ready.go", "cmd/merge.go", "internal/ready/**", "internal/status/**", "internal/ghx/**"]
---
# kiln status, ready, merge

How a user reaches it: `/kiln` or directly in a terminal.

Drive: live GitHub operations are driven through tests with the fake gh runner:
`go test ./internal/ready ./internal/status ./internal/ghx -v`.
For local worktree status in the sandbox: `"$KILN" -C "$SANDBOX" status --no-github --json`.

## Unreachable

Live runs against GitHub. A disposable test repo would make these reachable; none exists yet.
