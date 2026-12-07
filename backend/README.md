# backend

brood's server, in Go. For now it answers `GET /api/health` on `127.0.0.1:4242`, or on `$BROOD_PORT`.

## Running it

```sh
make dev     # run the server
make build   # bin/brood-backend
make vet     # gofmt and go vet
make test    # go test ./...
```

## Layout

```
cmd/server/      The entry point
internal/api/    The HTTP server and its routes
tests/           One folder per package under test
```
