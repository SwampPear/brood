.PHONY: build install vet test clean

repo_root := $(abspath ..)
ldflags := -X main.repoRoot=$(repo_root)

build:
	go build -ldflags "$(ldflags)" -o bin/brood ./cmd/brood

install:
	go install -ldflags "$(ldflags)" ./cmd/brood

vet:
	gofmt -l . | tee /dev/stderr | (! read)
	go vet ./...

test:
	go test ./...

clean:
	rm -rf bin
