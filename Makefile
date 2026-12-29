BINARY   := themex
DIST     := dist
SRC      := ./cmd/themex

PREFIX   ?= /usr/local
BINDIR   ?= $(PREFIX)/bin

GO       ?= go
# Packagers without git history pass VERSION in.
VERSION  ?= $(patsubst v%,%,$(shell git describe --tags --always --dirty 2>/dev/null || echo dev))
# Set to a VS Code release to check color keys against it, not the checked-in list.
VSCODE_VERSION ?= 1.151.1
LDFLAGS  := -s -w -X main.version=$(VERSION)

.PHONY: all build known-colors install uninstall clean test fmt vet run help

all: build

## Rewrite the list of VS Code color keys, e.g. `make known-colors VSCODE_VERSION=1.151.1`
known-colors:
	@test -n "$(VSCODE_VERSION)" || { echo "set VSCODE_VERSION to a VS Code release"; exit 1; }
	cd internal/adapter/vscode && $(GO) run gen_known_colors.go $(VSCODE_VERSION)

## Build the binary into dist/
build: $(if $(VSCODE_VERSION),known-colors)
	@mkdir -p $(DIST)
	$(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST)/$(BINARY) $(SRC)
	@echo "built $(DIST)/$(BINARY)"

## Install the binary system-wide into /usr/local/bin
## (needs sudo: `sudo make install`)
install: build
	install -d $(BINDIR)
	install -m 0755 $(DIST)/$(BINARY) $(BINDIR)/$(BINARY)
	@echo "installed $(BINDIR)/$(BINARY)"

## Remove the installed binary
uninstall:
	rm -f $(BINDIR)/$(BINARY)

## Run unit tests
test:
	$(GO) test ./...

## Run go vet
vet:
	$(GO) vet ./...

## Format all sources
fmt:
	gofmt -w cmd internal

## Build and run with the given args, e.g. `make run ARGS="test"`
run: build
	$(DIST)/$(BINARY) $(ARGS)

## Remove build artifacts
clean:
	rm -rf $(DIST)

help:
	@echo "Targets: build known-colors install uninstall test vet fmt run clean"
	@echo "  PREFIX=$(PREFIX)  (override: make install PREFIX=\$$HOME/.local)"