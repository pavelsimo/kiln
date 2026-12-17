---
name: kiln-onboard
description: Teaches kiln your repo once after `kiln init`. Detects the stack and runs real test, lint, typecheck, build and e2e commands, writes .kiln/PROJECT.md, seeds executable standing checks in .kiln/verify/checks.yaml, builds .kiln/verify/DRIVER.md via kiln-verify, and opens one PR.
disable-model-invocation: true
---

# kiln-onboard

Run once per repo after `kiln init`. Everything you write lands in one PR for the human to review.

## Steps

1. **Preflight.** Confirm `.kiln/config.yaml` exists and run `kiln doctor`. If `.kiln/PROJECT.md` already has real project content (not the default skeleton), stop: update it through `/kiln-retro` or a normal edit instead.

2. **Branch.** From an up-to-date default branch, create `kiln/onboard` (any uncommitted `kiln init` files ride along):

   ```bash
   git switch -c kiln/onboard
   ```

3. **Detect stack and real commands.** Read manifests (`package.json`, `go.mod`, `Cargo.toml`, `pyproject.toml`, `Makefile`, etc.) and `.github/workflows/*.yml`. Run each candidate command (test, lint, typecheck, build, e2e) once on this clean checkout. Never write down a command you did not observe and run. If a command fails on `main` today, note that honestly.

4. **Confirm protected paths.** Propose candidate paths for **Do not touch without asking** (auth, billing, migrations, release workflows, infra) and ask the human once to confirm, trim, or add.

5. **Write `.kiln/PROJECT.md`.** Keep it short and factual: stack, verified commands, real conventions visible in code or linters (no aspirations, no rules already enforced by a linter unless a short pointer helps), and the confirmed protected paths.

6. **Wire CI (only if kiln created it).** If `.github/workflows/ci.yml` still has kiln's placeholder step, fill in the real setup and check commands (including `kiln checks --run` if helpful). Never overwrite a workflow the repo already had.

7. **Seed `.kiln/verify/checks.yaml`.** Add path-scoped standing checks with real executable `run:` commands (such as migration checks, schema/codegen checks, or doc lints). Verify every `paths` glob matches real files (`git ls-files ':(glob)<glob>'`) and test with `kiln checks --run`. Zero seeded checks is fine.

8. **Build the verify driver.** Read `.kiln/skills/kiln-verify/SKILL.md` and run its **Create driver** flow on this branch to write and prove `.kiln/verify/DRIVER.md` and 3 to 5 feature files under `.kiln/verify/features/`.

9. **Check health and open one PR.** Run `kiln doctor`, fix anything onboarding owns, stage explicit paths (never `.kiln/verify/evidence/`), commit with `🔧 chore(kiln): onboard <repo>` (no AI attribution), push, and open one ready PR. Because `kiln/onboard` is a housekeeping branch, CI is the gate; still wait for a human yes before merging.
