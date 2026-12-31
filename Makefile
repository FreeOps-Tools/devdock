.PHONY: build test fmt lint

build:
	go build ./cmd/devdock

test:
	go test ./...

fmt:
	gofmt -w .

lint:
	golangci-lint run
