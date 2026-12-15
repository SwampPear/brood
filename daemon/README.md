# daemon

The one brood backend that runs locally on the machine. It ports over most of the old backend (`old/backend`), but as a single process serving every project instead of one backend per project.

- `cmd/daemon`: entrypoint. Listens on `127.0.0.1:$BROOD_PORT` (default 4000); `GET /api/health` reports it is up.
- `internal/`: packages ported over from the old backend, one at a time.

`make dev` runs it, `make build` writes `bin/brood-daemon`, `make vet` and `make test` check it.
