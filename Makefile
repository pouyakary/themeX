BINARY   := themex
DIST     := dist
SRC      := ./cmd/themex

PREFIX   ?= /usr/local
BINDIR   ?= $(PREFIX)/bin

GO       ?= go
# Packagers without git history pass VERSION in.
VERSION  ?= $(patsubst v%,%,$(shell git describe --tags --always --dirty 2>/dev/null || echo dev))
# The VS Code release to check color keys against. Its list is only downloaded if
# it is not the checked-in one, which it then replaces.
VSCODE_VERSION ?= 1.151.1
VSCODE_COLORS  := internal/adapter/vscode/known_colors
LDFLAGS  := -s -w -X main.version=$(VERSION)

.PHONY: all build install uninstall clean test fmt vet run help

all: build

$(VSCODE_COLORS)/%.json:
	curl -fsSL -o $@.tmp https://raw.githubusercontent.com/microsoft/vscode/$*/build/lib/stylelint/vscode-known-variables.json
	rm -f $(VSCODE_COLORS)/*.json
	mv $@.tmp $@

## Build the binary into dist/
build: $(VSCODE_COLORS)/$(VSCODE_VERSION).json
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
	@echo "Targets: build install uninstall test vet fmt run clean"
	@echo "  PREFIX=$(PREFIX)  (override: make install PREFIX=\$$HOME/.local)"