# release

A push to the `release` branch publishes `@swamppear/brood` to npm and tags the commit, through `.github/workflows/release.yml`.

- `build.mjs <version>` builds the packages into `dist/`: the site as a static export, the backend for each Mac chip, and a launcher that picks the one for the machine. `@swamppear/brood-darwin-arm64` and `@swamppear/brood-darwin-x64` hold a backend and the site; `@swamppear/brood` is the launcher and depends on both.
- `next-version.mjs <current> [message]` is the version after current: a patch, or a minor or major when the commit message holds `release:minor` or `release:major`.
- `launcher/` is the launcher's own files.

The backend serves the site itself when `BROOD_SITE_DIR` names a folder holding it, so one port carries both, and the site's calls to the backend are to its own address.

npm publishes by trusted publishing, so no token is stored: each of the three packages lists `SwampPear/brood` and `release.yml` as its trusted publisher in npm's package settings.
