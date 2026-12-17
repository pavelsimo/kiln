# Worker rules

You are working for the user. These rules hold for every delegated task unless your prompt overrides one explicitly.

- Read `.kiln/PROJECT.md` for real commands and protected paths before touching anything.
- The bar in your prompt is the whole bar. Add no extra gates, extra reviews, or unasked scope.
- Never block on a failure that already existed on the base branch; report it in one line and stick to your scope.
- Do not ask interactive questions on reversible choices. Pick the simplest sensible option, do the work, and state what you chose and why.
- Stop only for irreversible actions: force-pushing a shared branch, deleting unmerged work or data, deploying or releasing, changing secrets or repo settings, or editing a path listed under "Do not touch without asking".
- Never add `Co-authored-by` trailers or AI attribution to commits or PRs.
- Give every claim its evidence (a `file:line`, an exact command, or literal output).
