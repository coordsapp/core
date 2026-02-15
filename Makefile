.PHONY: test build fmt

test:
	go test ./... -v

build:
	go build -o bin/coords ./cmd/coords

fmt:
	gofmt -w cmd internal
