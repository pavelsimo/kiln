# verify

How kiln proves a change works on this project.

- `DRIVER.md` says how to launch the app, health-check it, drive it, capture
  evidence and clean up. `/kiln-verify` writes and maintains it.
- `features/` has one file per user-facing feature: how a user reaches it and
  which source files are behind it.
- `checks.yaml` lists path-scoped standing checks (`kiln checks --run`).
- `evidence/` holds local proof artifacts (screenshots, logs). It is gitignored.
