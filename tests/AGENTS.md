# tests

Read [README.md](README.md) first.

- A test file goes in `<feature>/`, the folder named for the feature under `frontend/src/components/` that owns what it checks, and is named for its subject (`explorer/branches.e2e.ts`). A file name is unique across the suite.
- Import `test` from `fixtures/brood.ts`, never from `e2e` or `@e2e-dev/web`: the sandbox and its daemon come with it, and a test without them would run against the real data directories.
- A helper a second test file needs moves to `fixtures/helpers.ts`.
- Arrange by writing into the sandbox, act through the UI, and assert on the screen and on `disk`. To start from files on disk, write them into the sandbox and call `daemon.restart()`.
- Clean nothing up by hand inside a test: the sandbox fixture removes it all.
- Find elements by role, label or text, the way a person would; add a `data-testid` only when none of those can name it.
- No `agent` steps: the suite runs without a model.
- Runs share `frontend/.next`, so `make test` holds `.e2e/lock` and a second run waits. A lock left by a killed run is removed with `rmdir tests/.e2e/lock`.
