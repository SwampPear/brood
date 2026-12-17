# tests

End-to-end tests of brood, the daemon and the frontend together in a browser, written with [e2e](https://e2e.com/docs) on Playwright's Chromium. No test calls a model: every step is a locator or an assertion.

## Running it

```sh
make test                                  # builds both halves, runs every test
make test ARGS=daemon/config.e2e.ts     # one file
E2E_KEEP_SANDBOX=1 make test               # keep each test's sandbox and print where it is
```

`make test` builds the daemon (`../daemon/target/release/brood-daemon`) the extensions (`../extensions/dist`) and the frontend, and runs `next start` for the length of the run. The frontend is built twice: for `next start`, and as the static site the daemon serves itself, which `daemon/site.e2e.ts` opens. Run output (logs, traces) lands in `.e2e/`.

## Sandboxes

Every test gets a fresh temp folder holding `userData/`, and a daemon of its own pointed at it through `BROOD_USER_DATA_DIR`, so no test sees another's state and none touches the real user data directory. A stand-in `gh` on the daemon's `PATH` answers for GitHub with what a test writes to `sandbox.openedOnGitHub`. The folder and the daemon go away when the test ends, pass or fail.

## Layout

```
e2e.config.ts        The target: the built frontend, on a port the Makefile picks
fixtures/brood.ts    sandbox, daemon and disk: the fixtures every test builds on
fixtures/helpers.ts  Steps and types more than one test file uses
<feature>/           One folder per feature in frontend/src/components, one *.e2e.ts per subject
```
