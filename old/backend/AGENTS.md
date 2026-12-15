# Backend

Read [README.md](README.md) first.

- `make vet` and `make test` are the checks.
- Tests go in `tests/<package>/` as an external test package with a dot import. A test stays beside its code in `internal/` only when it reaches for an unexported name.
