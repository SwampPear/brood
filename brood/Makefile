.PHONY: dev build vet test clean

dev:
	go run . serve

build:
	go build -o bin/brood .

vet:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...

test:
	go test ./...

clean:
	rm -rf bin
