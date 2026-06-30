.PHONY: build fmt test vet help

GO ?= go

help:
	@$(GO) run ./cmd/homectl --help

build:
	$(GO) build -o bin/homectl ./cmd/homectl

fmt:
	$(GO) fmt ./...

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...
