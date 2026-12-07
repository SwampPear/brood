.PHONY: dev build start vet test clean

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

clean:
	rm -rf bin
