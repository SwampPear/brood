# e2e

Read [README.md](README.md) first.

- Import `test` from `fixtures/brood.ts`, never from `e2e` or `@e2e-dev/web`: the sandbox and its backend come with it, and a test without them would run against the real data directories.
- Arrange through `api` or by writing into the sandbox, act through the UI, and assert on the screen and on `disk`. A change the UI makes is checked on disk as well.
- To start from files on disk (a seeded `settings.json`, a broken `config.json`), write them into the sandbox and call `backend.restart()`.
- Clean nothing up by hand inside a test: the sandbox fixture removes it all. Anything a test starts outside the sandbox is a fixture with its teardown after `use`.
- Find elements by role, label or text, the way a person would; add a `data-testid` only when none of those can name it.
- No `agent` steps: the suite runs without a model.
- Runs share `frontend/.next` and `.e2e/bin`, so `make e2e` holds `.e2e/lock` and a second run waits. A lock left by a killed run is removed with `rmdir e2e/.e2e/lock`.
