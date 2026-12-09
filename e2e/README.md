# e2e

End-to-end tests of brood, the backend and the site together in a browser, written with [e2e](https://e2e.com/docs) on Playwright's Chromium. No test calls a model: every step is a locator or an assertion.

## Running it

```sh
make e2e                                  # from the repo root: builds both halves, runs every test
make e2e ARGS=tests/projects.e2e.ts       # one file
E2E_KEEP_SANDBOX=1 make e2e               # keep each test's sandbox and print where it is
```

`make e2e` builds the backend into `.e2e/bin/`, builds the site with the backend's address baked in, and runs `next start` for the length of the run. Run output (logs, traces) lands in `.e2e/`.

## Sandboxes

Every test gets a fresh temp folder holding `userData/` and `home/`, and a backend of its own pointed at `userData/` through `BROOD_USER_DATA_DIR` and at `home/` through `BROOD_HOME`, so no test sees another's state and none touches the real user data directory or brood home. A profile is `home/<profile>/`, and `api.createProject` makes its project in the open profile's folder, `sandbox.profileDir(profile)`. A test fails before it starts if the backend does not announce the sandbox as its settings folder. The folder and the backend go away when the test ends, pass or fail. The backend's git reads `sandbox.gitConfig` as its only config, which signs commits as a test identity; a test that empties it sees brood with no git identity.

## Layout

```
e2e.config.ts      The target: the built site, on a port the Makefile picks
fixtures/brood.ts  sandbox, backend, api and disk: the fixtures every test builds on
tests/             One file per area, *.e2e.ts
```
