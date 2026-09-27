BINDIR  := bin
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Resolve install destination: honour explicit GOBIN, then go env, then ~/go/bin.
GOBIN   ?= $(shell go env GOBIN)
ifeq ($(GOBIN),)
GOBIN   := $(shell go env GOPATH)/bin
endif

LDFLAGS := -s -w \
  -X github.com/jorgenosberg/agentsbx/internal/version.Version=$(VERSION) \
  -X github.com/jorgenosberg/agentsbx/internal/version.Commit=$(COMMIT) \
  -X github.com/jorgenosberg/agentsbx/internal/version.Date=$(DATE)

.PHONY: all build install uninstall check test vet fmt tidy clean help

all: build

## build: compile agentsbx into ./bin/
build:
	@mkdir -p $(BINDIR)
	go build -ldflags "$(LDFLAGS)" -o $(BINDIR)/agentsbx ./cmd/agentsbx

## install: build and install agentsbx to $(GOBIN)
install:
	go install -ldflags "$(LDFLAGS)" ./cmd/agentsbx
	@echo "installed to $(GOBIN)"

## uninstall: remove the installed binary from $(GOBIN)
uninstall:
	rm -f $(GOBIN)/agentsbx

## check: run vet and tests
check: vet test

## test: run all tests
test:
	go test -race -count=1 ./...

## vet: run go vet
vet:
	go vet ./...

## fmt: format all Go source files
fmt:
	gofmt -s -w .

## tidy: tidy and verify the module graph
tidy:
	go mod tidy
	go mod verify

## clean: remove build artefacts
clean:
	rm -rf $(BINDIR)

## help: list available targets
help:
	@grep -E '^## ' Makefile | sed 's/## /  /'
