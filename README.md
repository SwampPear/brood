# brood

## Running it

```sh
make dev     # the backend and the site together, on ports asked of the OS
make test    # every check in both halves
```

`make dev` prints the address of each once it starts. `backend/` is the Go server, `frontend/` is the Next site, and `cli/` is `brood`, a command that runs both and shows the site's link; each has a README of its own.

To write an extension, a folder of web files brood shows in a tab or in place of the editor for a kind of file, read `extensions/README.md`. `extensions/jupyter/` is the one brood ships with, which shows a notebook as its cells.
