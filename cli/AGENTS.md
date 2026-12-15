# CLI

Read [README.md](README.md) first.

- `make vet` and `make test` are the checks.
- `brood` is a binary crate with no library to import, so a test stays in a `#[cfg(test)]` module beside its code.
