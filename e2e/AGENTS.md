# e2e

Read [README.md](README.md) first.

- A test file goes in `tests/<feature>/`, the folder named for the feature under `frontend/src/components/` that owns what it checks (`explorer/branches.e2e.ts`, `terminal/terminal.e2e.ts`), and is named for its subject. A file name is unique across the suite, so a bare name still picks one file. Workspace-wide behaviour (first run, config on disk) goes in `workspace/`. A file that has outgrown one subject is split into its feature's folder, never left at the top of `tests/`.
- Import `test` from `fixtures/brood.ts`, never from `e2e` or `@e2e-dev/web`: the sandbox and its backend come with it, and a test without them would run against the real data directories.
- A helper a second test file needs moves to `fixtures/helpers.ts`, and a file imports it from there rather than keeping a copy. `Fixtures` and `Screen` come from there too.
- Arrange through `api` or by writing into the sandbox, act through the UI, and assert on the screen and on `disk`. A change the UI makes is checked on disk as well.
- To start from files on disk (a seeded `settings.json`, a broken `config.json`), write them into the sandbox and call `backend.restart()`.
- Clean nothing up by hand inside a test: the sandbox fixture removes it all. Anything a test starts outside the sandbox is a fixture with its teardown after `use`.
- Find elements by role, label or text, the way a person would; add a `data-testid` only when none of those can name it.
- No `agent` steps: the suite runs without a model.
- Runs share `frontend/.next` and `.e2e/bin`, so `make e2e` holds `.e2e/lock` and a second run waits. A lock left by a killed run is removed with `rmdir e2e/.e2e/lock`.
