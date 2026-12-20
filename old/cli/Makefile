.PHONY: build install vet test clean

build:
	cargo build --release

install:
	cargo install --path . --locked

vet:
	cargo fmt --check
	cargo clippy --all-targets -- -D warnings

test:
	cargo test

clean:
	cargo clean
