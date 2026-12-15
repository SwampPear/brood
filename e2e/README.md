# e2e

End-to-end tests of brood, the backend and the site together in a browser, written with [e2e](https://e2e.com/docs) on Playwright's Chromium. No test calls a model: every step is a locator or an assertion.

## Running it

```sh
make e2e                                  # from the repo root: builds both halves, runs every test
make e2e ARGS=tests/project/projects.e2e.ts  # one file
E2E_KEEP_SANDBOX=1 make e2e               # keep each test's sandbox and print where it is
```

`make e2e` builds the backend into `.e2e/bin/`, builds the extensions brood ships with into `extensions/dist/`, which every test's backend is pointed at, builds the site with the backend's address baked in, and runs `next start` for the length of the run. Run output (logs, traces) lands in `.e2e/`.

## Sandboxes

Every test gets a fresh temp folder holding `userData/` and `projects/`, and a backend of its own pointed at `userData/` through `BROOD_USER_DATA_DIR`, so no test sees another's state and none touches the real user data directory. `api.createProject` makes its project in `projects/`, `sandbox.projectsDir`. A test fails before it starts if the backend does not announce the sandbox as its settings folder. The folder and the backend go away when the test ends, pass or fail. The backend finds a stand-in `osascript` and `zenity` in the sandbox's `bin/` first on its `PATH`, so the native folder dialog never opens: it answers with the path a test writes to `sandbox.chosenFolder`, and is cancelled while nothing is written there. The backend's GitHub is `gitHub`, a stand-in each test gets of its own, polled every second, so no test reaches the real one. The backend's git reads `sandbox.gitConfig` as its only config, which signs commits as a test identity; a test that empties it sees brood with no git identity.

## Layout

```
e2e.config.ts        The target: the built site, on a port the Makefile picks
fixtures/brood.ts    sandbox, gitHub, backend, api and disk: the fixtures every test builds on
fixtures/helpers.ts  Steps and types more than one test file uses: row, git, run, waitForFile and the like
tests/<feature>/     One folder per feature in frontend/src/components, one *.e2e.ts per subject
```
