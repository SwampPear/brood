# cli

`brood`, a command that runs the backend and the site together, as `make dev` does, and once the site answers shows a box in the terminal holding `brood` and the site's link under it. Both halves run on ports asked of the OS, each in a process group of its own, and their output goes to a log in the temp folder. Ctrl-C stops both; if either one stops first, the last lines of the log are shown and `brood` exits with 1.

The binary knows the checkout it was installed from, baked in at build time, and runs that checkout's backend and site wherever it is typed. Next runs one dev server per folder, so `brood` fails if that checkout's site is already running under `make dev`.

## Running it

```sh
make install   # brood into $GOBIN, or ~/go/bin
make build     # bin/brood
make vet       # gofmt and go vet
make test      # go test ./...
```

## Layout

```
cmd/brood/         The entry point
internal/launch/   Free ports, process groups, and waiting for a URL to answer
internal/screen/   The box drawn in the terminal
tests/             One folder per package under test
```
