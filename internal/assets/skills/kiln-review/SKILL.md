---
name: kiln-review
description: Cleans up AI slop and redundant comments, then reviews a branch at depth set by size (S self-review, M fresh reviewer subagent, L parallel adversarial reviewers whose findings must reproduce), recording PASS or FIX with `kiln attest review`.
disable-model-invocation: true
---

# kiln-review

Clean the diff of slop first, then judge whether the change is solid, with rigor matching its size. Record `PASS` or `FIX` on the exact reviewed commit with `kiln attest review`.

## Steps

### 1. Pre-review cleanup (slop and comment strip)

Before reviewing, inspect `git diff <base>...HEAD` and clean up:
- redundant or narrating comments that restate what the code already says (keep only comments explaining a non-obvious *why* or external constraint)
- dead code, unused helpers, debug prints, stray files
- defensive cargo-cult guards for impossible internal states
- one-caller wrappers that add indirection without clarity

If you removed anything, rerun tests and commit the cleanup (`♻️ refactor: tighten diff before review`), then re-verify if behavior changed.

### 2. Pin a clean commit

Confirm `git status --porcelain` is empty. Run `kiln verdict --only review --json`; if a fresh `PASS` already exists for `HEAD`, report it and stop.

### 3. Review by size (`rigor.<size>.review`)

Generate the diff from `git diff <base>...HEAD`.

- **S (`self`):** check every item with a `file:line` or `n/a`:
  - change matches the goal and stays in scope
  - new behavior has a test that fails without the change
  - errors are handled, not swallowed; no silent retries or blanket nil guards
  - no secrets, debug output, or protected paths edited without approval
  - user-facing changes feel clean to use (no unnecessary flags, config knobs, extra steps, or cryptic errors)
  - no public interface changed (if one did, review as **M**)
- **M (`independent`):** spawn one fresh subagent. Line 1: `Read .kiln/skills/kiln/worker.md before anything else.` Give it **only** the goal, the diff, and `.kiln/PROJECT.md` (no build conversation). Ask it to check correctness, maintainability, and user ergonomics (flagging changes that work on paper but add unnecessary friction or feel clunky to use), returning findings as `severity (blocker, major, minor, nit) · file:line · what is wrong · why it matters`, ending with `PASS` or `FIX`. Blockers and majors must cite exact code.
- **L (`adversarial`):** spawn 3 fresh subagents in parallel with the same clean inputs and distinct lenses:
  1. correctness, edge cases, and data shapes
  2. security, auth, data integrity, and migrations
  3. blast radius, user ergonomics, and regressions against existing callers
  Tell each adversary: *try to break this change; attach an exact command (failing test, script, or curl) that reproduces every finding, with expected vs actual output; drop anything you did not run.* Rerun every repro command yourself on `HEAD`. **Only findings that actually reproduce count.** List dropped findings in one line.

### 4. Decide and attest

- **PASS**: zero confirmed blockers or majors (minors and nits are reported as advisory).
- **FIX**: at least one confirmed blocker or major (and reproduced at L).

Record the result on `HEAD`:

```bash
kiln attest review PASS --note "<self | independent | adversarial>"
kiln verdict --json
```

Use `FIX` instead of `PASS` when blockers or majors stand. Never edit code inside `kiln-review`; hand confirmed findings back to build, then rerun verify and review on the new commit.
