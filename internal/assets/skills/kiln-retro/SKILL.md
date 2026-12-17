---
name: kiln-retro
description: Mines recent merged PRs, review threads, reverts and CI friction for recurring mistake classes, encodes fixes at the highest structural level (code, types, lint, executable checks.yaml, tests) before prose, prunes redundant markdown rules, maintains a drifted verify driver, and opens one PR.
disable-model-invocation: true
---

# kiln-retro

Turn recurring friction into permanent structure, and cut prose that no longer earns its keep. No task diaries needed: git history and merged PRs are the source of truth.

## Steps

1. **Create a retro worktree.**

   ```bash
   kiln start retro-$(date +%Y-%m-%d) --json
   ```

   Move into that worktree.

2. **Mine recent friction.** Look at the last 10 to 20 merged PRs and commits since the previous retro (or the last 30 days):

   ```bash
   git log --oneline -30
   gh pr list --state merged --limit 20 --json number,title,mergedAt,url
   ```

   Spot patterns: repeated review comments, fix-up commits, reverts, recurring CI failures, or mistakes the user had to correct more than once. Also run `kiln doctor --json` to see if `.kiln/verify/DRIVER.md` has drifted.

3. **Fix each mistake class at the highest structural level.** Walk this hierarchy top down and stop at the first level that prevents the mistake mechanically:
   1. **Architecture or types**: make the bad state unrepresentable.
   2. **Lint, CI, or executable standing check**: add a lint rule or a path-scoped check with a `run:` command in `.kiln/verify/checks.yaml`. Prove the check fails on the mistake and passes on `main` (`kiln checks --run`).
   3. **Automated test**: add a regression or invariant test.
   4. **Prose in `.kiln/PROJECT.md`**: last resort, only for irreducible judgment calls no check can catch.

4. **Prune dead prose.** Audit `.kiln/PROJECT.md`, `AGENTS.md`, `CLAUDE.md`, and any customized `.kiln/skills/` files:
   - Delete any rule that code, types, linters, tests, or `checks.yaml` already enforce. Never keep duplicate prose beside an automated check.
   - Delete claims that simply restate manifests or file trees.
   - Keep root instructions short and sharp.

5. **Maintain the verify driver if behind.** If `kiln doctor` reported driver drift, read `.kiln/skills/kiln-verify/SKILL.md` and run its **Maintain driver** steps on this branch.

6. **Ship one PR.** If nothing actionable was found, report that and remove the empty worktree (no empty PRs). Otherwise verify the repo's tests/lints pass, commit by explicit path (`🔧 chore(kiln): retro <date>`, no AI attribution), push, and open one ready PR summarizing each mistake class, the structural level chosen, any deleted prose, and any driver updates. Wait for a human yes before merging.
