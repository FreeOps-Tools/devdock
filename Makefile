.PHONY: build test fmt lint

build:
	go build ./cmd/devdock

test:
	go test ./...

fmt:
	gofmt -w cmd internal pkg test

lint:
	golangci-lint run
