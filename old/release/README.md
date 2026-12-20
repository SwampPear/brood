# release

A push to the `release` branch publishes `@swamppear/brood` to npm and tags the commit, through `.github/workflows/release.yml`.

- `build.mjs <version>` builds the packages into `dist/`: the site as a static export, the daemon for each Mac chip, and a launcher that picks the one for the machine. `@swamppear/brood-darwin-arm64` and `@swamppear/brood-darwin-x64` hold the daemon, the site and, in `extensions/`, the extensions brood ships with, which the launcher names to the daemon as `BROOD_EXTENSIONS_DIR`; `@swamppear/brood` is the launcher and depends on both. `make package` at the root runs it and the smoke test; it needs both Rust targets: `rustup target add aarch64-apple-darwin x86_64-apple-darwin`.
- `next-version.mjs <current> [message]` is the version after current: a patch, or a minor or major when the commit message holds a line that is only `release:minor` or `release:major`.
- `smoke.mjs` starts the built launcher, with the package for this machine linked where npm would install it, and checks the page, the api and the terminal socket the way a person's browser would reach them; the workflow runs it before anything is tagged or published.
- `launcher/` is the launcher's own files.

The daemon serves the site itself when `BROOD_SITE_DIR` names a folder holding it, so one port carries both, and the site's calls to the daemon are to its own address.

npm publishes by trusted publishing, so no token is stored: each of the three packages lists `SwampPear/brood` and `release.yml` as its trusted publisher in npm's package settings.

The tag is pushed before the publish, so a run that fails partway is followed by a run that takes the next version and publishes all three packages again, rather than one stuck on versions npm already holds. Protect the `release` branch: whatever is pushed there is published, on the strength of `make test` and the smoke test. The end-to-end suite runs in `ci.yml`, on pull requests and on `main`, so release only a `main` that passed it.

The first run needs a `v*` tag to start from, or else it starts from the version npm holds for `@swamppear/brood`; every package must already exist on npm for trusted publishing to be set up on it.
