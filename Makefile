.PHONY: all build test lint fmt

GO ?= go

all: build

build:
	mkdir -p build
	$(GO) build -o build/ggd ./cmd/ggd

test:
	$(GO) test ./...

lint:
	$(GO) vet ./...

fmt:
	gofmt -w $(shell $(GO) list -f '{{.Dir}}' ./...)
