# backend

brood's server, in Go. For now it answers `GET /api/health` on `127.0.0.1:4242`, or on `$BROOD_PORT`.

On start it sets up its user data directory, the way VS Code does: `brood/` in the OS's config directory (`~/Library/Application Support/brood` on macOS, `$XDG_CONFIG_HOME/brood` or `~/.config/brood` on Linux, `%AppData%\brood` on Windows), or `$BROOD_USER_DATA_DIR`. Settings live in `User/settings.json`, written as `{}` the first time and never overwritten.

## Running it

```sh
make dev     # run the server
make build   # bin/brood-backend
make vet     # gofmt and go vet
make test    # go test ./...
```

## Layout

```
cmd/server/        The entry point
internal/api/      The HTTP server and its routes
internal/settings/ The user data directory and the settings file in it
tests/             One folder per package under test
```
