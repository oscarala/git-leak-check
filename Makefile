BINARY   := git-leak-check
MODULE   := github.com/oscarala/git-leak-check
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  := -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build test run lint clean install

## build: compile the binary into ./bin/
build:
	@mkdir -p bin
	go build $(LDFLAGS) -o bin/$(BINARY) .

## test: run all unit tests with coverage report
test:
	go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | tail -1

## run: build and run with the first argument as the GitHub username
##      usage: make run USER=torvalds
run: build
	./bin/$(BINARY) $(USER)

## lint: run golangci-lint (install it once with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
lint:
	golangci-lint run ./...

## install: install the binary to $GOPATH/bin
install:
	go install $(LDFLAGS) .

## clean: remove build artefacts
clean:
	rm -rf bin coverage.out

## tidy: tidy go.mod and go.sum
tidy:
	go mod tidy

## help: print this message
help:
	@grep -E '^##' $(MAKEFILE_LIST) | sed 's/## //'
