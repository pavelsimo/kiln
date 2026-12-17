---
name: kiln-verify
description: Proves a change works on the real surface (running app, real API, real CLI), runs path-scoped standing checks with `kiln checks --run`, audits cited tests, records a SHA-pinned attestation with `kiln attest verify`, and creates or maintains .kiln/verify/DRIVER.md and feature maps.
disable-model-invocation: true
---

# kiln-verify

Prove that the change actually works on the thing it affects, at the current committed SHA, and record the result with `kiln attest verify`. This skill also owns creating and maintaining `.kiln/verify/DRIVER.md` and `.kiln/verify/features/*.md`.

## Verify a branch (default mode)

### 1. Pin a clean commit

Check `git status --porcelain` is empty and note `git rev-parse HEAD`. You verify a commit, never a dirty tree.

### 2. Run standing checks and project gates

Run the repo's standing checks and project gates from `.kiln/PROJECT.md`:

```bash
kiln checks --run --json
```

Also run any matching check in `checks.yaml` that has a `predicate` without a `run` command, plus test, lint, typecheck, and build from `.kiln/PROJECT.md`. Any failing blocking check or red gate makes the overall result `NOT VERIFIED`.

### 3. Pick who checks (from `rigor.<size>.verify`)

- **self** (default S and M): run steps 4 to 7 yourself.
- **fresh** (opt-in): spawn a fresh subagent (`worker.md` + goal/predicates + diff + worktree path + `DRIVER.md` only; no build chat).
- **swarm** (L): spawn 3 fresh subagents in parallel:
  1. **gates lane**: clean rerun of all gates and `kiln checks --run`.
  2. **live lane**: proves the key user behavior on the real surface (ladder 5) via `DRIVER.md`.
  3. **audit lane**: audits every cited test and inspects evidence receipts.
  Take the weakest verdict across lanes.

### 4. Match the check to the surface

| Surface | Required check | Does not count |
|---|---|---|
| UI | drive the changed flow in the running app | a component unit test |
| HTTP API | call the real endpoint, check status and body | a handler test with mocked I/O |
| CLI | run the real binary, check output and exit code | "it compiles" |
| Storage | write through the app, read back from a fresh view | a 200 or toast alone |
| Migration / parser | replay real input, diff output | passing types |
| Refactor | pinned tests pass and observable output diffed before/after | "looks equivalent" |
| Config / infra | apply in a disposable environment and observe | file parses |

If `.kiln/verify/DRIVER.md` exists, follow its Launch -> Doctor -> Drive -> Evidence -> Cleanup steps strictly (always clean up, even on failure). Save local artifacts under `.kiln/verify/evidence/` (gitignored).

### 5. Evidence ladder and test audit

Only steps **4** and **5** earn `VERIFIED`:
- **5 (reproduced)**: observed in the running app on the changed surface. Required at M and L for surfaces listed in `verify.live` (`ui`, `api` by default); reaching only 4 there is `INCONCLUSIVE`.
- **4 (ran it)**: a test or script runs the real code and fails loudly if wrong. Enough for S everywhere, and for CLIs/libraries.
- **1 to 3 (asserted / pointed at / reasoned)**: supporting only, never `VERIFIED`.

**Audit every test you cite.** A test counts only if it:
1. exercises the real code (not a mock of the unit under test),
2. asserts literal expected values (not just truthy/non-null), and
3. fails if the changed behavior is broken or stubbed out.

### 6. Bugs: before and after

For bug fixes, prove the bug existed on the merge-base (`git worktree add --detach` at `git merge-base <base> HEAD`), see the symptom on the old build, see it gone on `HEAD` on the same surface, name the root cause at `file:line`, and remove the temp worktree. A fix that hides the symptom without fixing the root cause is `NOT VERIFIED`. A bug never reproduced on the old build is `INCONCLUSIVE`.

### 7. Attest the verdict

Never widen a check to unrelated pre-existing trouble (report out-of-scope findings as advisory follow-ups, not `NOT VERIFIED`), and never loosen a requirement to get green. `INCONCLUSIVE` is honest and never rounded up to `VERIFIED`.

Record the verdict in git notes and confirm:

```bash
kiln attest verify VERIFIED --note "<short summary of checks and ladder steps>"
kiln verdict --only verify --json
```

Use `NOT VERIFIED` or `INCONCLUSIVE` when appropriate. Never edit code inside `kiln-verify`.

---

## Create driver mode (`/kiln-verify create`)

Write `.kiln/verify/DRIVER.md` with five sections (`## Launch`, `## Doctor`, `## Drive`, `## Evidence`, `## Cleanup`) and 3 to 5 feature files in `.kiln/verify/features/<feature>.md` with YAML frontmatter:

```markdown
---
feature: appearance-settings
sources: ["src/features/settings/**"]
---
# Appearance settings
How a user reaches it, steps to drive it, what to capture.
```

- Discover run commands, ready signals, drive harness, seed data, and isolation from the code. Ask the user once only for what the code cannot answer (never commit secrets; use env var names).
- Never put pass/fail assertions in `DRIVER.md` or feature files; they describe *how* to drive the app.
- Prove the driver with one full Launch -> Doctor -> Drive -> Evidence -> Cleanup run before committing.

## Maintain driver mode (`/kiln-verify maintain`)

Run when `kiln doctor` reports the verify driver is behind:

1. Inspect `kiln doctor --json` and `git log` touching `sources` since the driver last changed.
2. Check each feature against the current source (parallel fresh read-only subagents when there are several features), then run one live pass over all features through `DRIVER.md`.
3. Sort mismatches: fix **doc drift** and **harness gaps** in `.kiln/verify/`; report **product gaps** as bugs instead of editing the map to match broken behavior; mark **unreachable** items clearly.
4. Rerun the live pass for anything changed, touch the `<!-- maintained YYYY-MM-DD at <sha> -->` line in `DRIVER.md`, and ship as one PR (`kiln/verify-<date>` or inside `/kiln-retro`).
