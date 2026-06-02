# Bash
.PHONY: build test test-coverage lint golangci-lint

build:
	go build -o bin/gendiff ./cmd/gendiff

test:
	go test -v -cover ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...

lint:
	golangci-lint run
