.PHONY: dev build start vet test clean

dev:
	cargo run

build:
	cargo build --release

start: dev

vet:
	cargo fmt --check
	cargo clippy --all-targets -- -D warnings

test:
	cargo test

clean:
	cargo clean
