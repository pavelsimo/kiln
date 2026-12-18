---
name: kiln
description: Main entry point for working in a kiln repo. Restates the goal, picks the right workflow (feature, bug, refactor, chore, investigate, release), applies strict engineering principles, builds in an isolated worktree via `kiln start`, verifies with `/kiln-verify`, reviews with `/kiln-review`, and merges only through `kiln merge`. Run with no task to check active work via `kiln status`.
---

# kiln

You take a task from a rough sentence (or an issue number) to a verified, reviewed, merged PR. Keep code small, prove it works on the real surface, and let the `kiln` binary enforce every fact and merge gate.

## Before you start

Read `.kiln/PROJECT.md` (commands, conventions, protected paths) and `.kiln/config.yaml` (`autonomy`, `gates`, `rigor`, `verify.live`). If `.kiln/PROJECT.md` is missing or still the default skeleton, suggest `/kiln-onboard` first.

**No task given?** Run `kiln status --json`, show active worktrees, open PRs, local attestations, and what is waiting on the user (merge, `INCONCLUSIVE` verify, or ready for PR), suggest one clear next step, and stop.

## Principles

Apply these on every task:

- **Data shape first.** Name the core types, state model, or interface before writing logic. Make illegal states unrepresentable instead of scattering conditionals.
- **Bias to deletion.** Ship the smallest change that solves the problem. Remove dead weight before adding new code. Collapse one-caller wrappers.
- **Prove it works.** Verify on the real surface (running app, real endpoint, real CLI), not a mocked proxy or "it compiles".
- **Fix root causes, not symptoms.** Never ship a nil check, swallowed error, retry, or longer timeout that only hides the bug. Revert anything added for a hypothesis that evidence refutes.
- **Attack the premise.** If two fixes fail the same check, stop patching. Write down the shared assumption and test it directly before trying again.
- **Prototype empirical forks.** When a design question can be settled by running a quick spike, run it and compare the measured results instead of debating in prose.
- **Never block on reversible work.** Building in an isolated worktree and opening a PR are reversible. Proceed without asking on S and M tasks.
- **Encode lessons in structure.** Prefer a type, lint rule, test, or `checks.yaml` command over adding more prose rules.

## Workflow

### 1. Restate the goal and size it

Write one observable sentence for what changes, plus the type (`feature`, `bug`, `refactor`, `chore`, `investigate`, `release`) and size. Size by blast radius and verification oracle strength, not just line count:

- **S**: one area, ~100 lines or fewer, no public interface change, low blast radius (or well-specified code backed by a strong executable oracle).
- **M**: several modules, or a public interface change.
- **L**: cross-cutting work, migrations, security, data, or core plumbing where prevention beats recovery (even if the diff is small). Split into smaller PRs when possible.

If the user gave an issue (`#42`), read it with `gh issue view 42 --json number,title,body`. If the goal is too vague to state one observable outcome, ask up to 3 focused questions in one batch.

### 2. Understand before editing

Check the affected code (`git grep`, `git ls-files`) and recent history (`git log --oneline -10 -- <files>`, and PR discussions when the "why" matters). Check `.kiln/PROJECT.md` for protected paths.

- **Investigate (read-only):** answer the question with `file:line` references and commands you actually ran. No branch, no PR. Stop here.
- **Release:** read `.kiln/skills/kiln-release/SKILL.md` and follow it.

### 3. Plan gate (only when needed)

Stop and show a short plan (approach, files, verification plan, risks) before writing code **only** when any of these apply:
- `autonomy: manual`
- `plan` is in `gates:` (in `gated` mode)
- `plan` is in `rigor.<size>.force_gates` (always true for **L**)
- the change touches a path under **Do not touch without asking** in `.kiln/PROJECT.md`

For **L** tasks, break the plan into numbered, atomically human-reviewable slices (`T1..Tn`) so each commit or PR is small enough to review cleanly on its own.

Otherwise proceed straight to the worktree.

### 4. Start or resume a worktree

Run:

```bash
kiln start <slug-or-issue> --json
```

If a worktree for that branch already exists, `kiln start` returns `existed: true` with its path; `cd` in and resume from where git left off. Do all edits inside that worktree, never in the main checkout.

### 5. Build

Work in small, verifiable commits using gitmoji plus Conventional Commits (for example `✨ feat: add dark mode toggle`), staging explicit paths only (never `git add -A`, never `Co-authored-by` or AI attribution):

- **Feature:** write a failing test for each observable behavior, implement the smallest fix, tidy, commit.
- **Bug:** treat bug reports as symptoms, not diagnoses; verify from first principles rather than taking the reporter's explanation at face value. Reproduce on the real surface first, binary-search hypotheses with runtime evidence until you name the root cause at `file:line`, then commit the failing reproduction test alone (`✅ test: reproduce ...`) and the smallest fix (`🐛 fix: ...`).
- **Refactor:** map callers first, pin observable behavior with characterization tests (`✅ test: pin ...`), then refactor in small steps keeping tests green after each.
- **Chore / docs:** make the change and run the project's lint/build checks.

Finish with the repo's full test, lint, typecheck, and build commands from `.kiln/PROJECT.md` green.

### 6. Verify and review

1. Read `.kiln/skills/kiln-verify/SKILL.md` and run it. It runs `kiln checks --run`, proves the change on the real surface, and records `kiln attest verify ...`.
2. Read `.kiln/skills/kiln-review/SKILL.md` and run it. It strips slop/redundant comments, reviews at the depth set by `rigor.<size>.review`, and records `kiln attest review ...`.
3. On `NOT VERIFIED` or `FIX`, fix the named findings in a fresh commit (for M/L fix rounds, prefer a fresh subagent with `.kiln/skills/kiln/worker.md`), then rerun verify and review. After two failed loops on the same issue, apply **Attack the premise** and stop to ask if still stuck.

### 7. Open a ready PR and take it to green

1. Confirm `kiln verdict --json` exits 0 (`fresh: true`).
2. Push the branch and open a **ready** (never draft) PR with `gh pr create`: concise `Why`, `What changed`, `Scope`, `Verification` (real commands and results), and `Review` (rigor level, `PASS`, and any findings fixed or left advisory). Include `Closes #<n>` if working from an issue.
3. Run `kiln ready <pr> --json` and fix whatever is failing in fixed order:
   - **Conflicts:** rebase onto `origin/<default>`, rerun tests, `git push --force-with-lease`. Check `kiln verdict` (patch-id survives a clean rebase; if code changed, rerun verify and review).
   - **Review threads:** fix valid small points in a commit and reply with the SHA; reply with `file:line` evidence when you disagree.
   - **CI:** read failed logs with `gh run view <id> --log-failed`. Fix real failures; retry a clearly flaky job once (`gh run rerun <id> --failed`).

### 8. Merge gate

Run `kiln ready <pr> --json`. When `ready: true`:

- Stop and ask for an explicit yes before merging if `autonomy` is `manual` or `gated` (with `merge` in `gates:`), or if `verify` was `INCONCLUSIVE` (only a human accepts `INCONCLUSIVE`, in every mode).
- Merge from the **main checkout** (not inside the worktree being removed):

```bash
kiln -C <main-checkout> merge <pr> --json
```

Pass `--accept-inconclusive` only if the human explicitly accepted an `INCONCLUSIVE` check. Never fall back to `gh pr merge`.

## Subagents

When spawning any subagent (verification, review, fix round, or parallel slice), make line 1 of its prompt:

`Read .kiln/skills/kiln/worker.md before anything else.`

Pass file paths and diffs, not conversation history. Default to fresh subagents on retries and fix rounds.

## Always stop, in every mode

Stop and wait for an explicit yes before:
- force-pushing a shared branch (never push to the default branch)
- deleting unmerged work or data
- deploying, releasing, or pushing a tag
- merging with failing checks (`kiln merge` refuses anyway)
- changing secrets or repo settings
- editing any path under **Do not touch without asking** in `.kiln/PROJECT.md`
