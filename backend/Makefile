.PHONY: dev build start vet test bench clean

dev:
	go run ./cmd/server

build:
	go build -o bin/brood-backend ./cmd/server

start: dev

vet:
	gofmt -l . | tee /dev/stderr | (! read)
	go vet ./...

test:
	go test ./...

bench:
	go test -run '^$$' -bench . -benchmem ./tests/automation ./tests/procedure

clean:
	rm -rf bin
