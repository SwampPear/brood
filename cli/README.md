# cli

`brood`, a command that runs the daemon and the site together and, once the site answers, shows a box in the terminal holding `brood` and the site's link under it. Both halves run on ports asked of the OS, each in a process group of its own, and their output goes to a log in the temp folder. Ctrl-C stops both; if either one stops first, the last lines of the log are shown and `brood` exits with 1.

The binary knows the checkout it was built from, baked in by `build.rs`, and runs that checkout's `daemon/` and `frontend/` wherever it is typed. It is a Rust port of `old/cli`.

```sh
make install   # brood into ~/.cargo/bin
make build     # target/release/brood
make vet       # cargo fmt --check and clippy
make test      # cargo test
```

## Layout

```
build.rs                  Bakes in the repo root
src/main.rs               The entry point: start everything, then watch it
src/services/mod.rs       A service: its port, how to probe it, free ports
src/services/process.rs   A started service in a process group of its own
src/services/stack.rs     What brood runs: the daemon, the site, the site's packages, and the extensions, built as it starts
src/session/mod.rs        The log the services write to, and the failure message that points at it
src/session/watch.rs      Waits for a signal or a stopped service, and shows the link when all answer
src/session/screen.rs     The box drawn in the terminal
```
