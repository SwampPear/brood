# brood

## Running it

```sh
make dev     # the backend and the site together, on ports asked of the OS
make test    # every check in both halves
```

`backend/` is the Go server, `frontend/` is the Next site, and `cli/` is `brood`, a command that runs both and shows the site's link; each has a README of its own.

To write an extension, a folder of web files brood shows in a tab, read `extensions/README.md`.
