# brood

A folder of markdown and the code repositories it is about, side by side, in your browser. The files on disk are the source of truth: brood reads and writes them, and runs your terminal agents beside them.

```sh
npx @swamppear/brood
```

This needs a Mac and Node 18 or later. It starts brood on a port the system picks, prints its link and opens it.

## Working on it

This needs Rust and Node 24 or later.

```sh
make -C cli install   # `brood`, which runs this checkout's daemon and site
make test             # every package's checks but the end-to-end suite
make e2e              # the end-to-end suite
make package          # the npm packages, built and tried out
```

- [`daemon/`](daemon/README.md): the Rust backend.
- [`frontend/`](frontend/README.md): the site, in Next.js.
- [`cli/`](cli/README.md): the `brood` command that runs a checkout.
- [`extensions/`](extensions/README.md): pages brood shows in place of the editor, such as charts.
- [`tests/`](tests/README.md): the end-to-end suite.
- [`release/`](release/README.md): the npm packages, and how a push to `release` publishes them.

[MIT](LICENSE)
