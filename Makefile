GO      ?= go
PREFIX  ?= $(HOME)/maze-install
BUILD   := build
EXT     := $(if $(filter Windows_NT,$(OS)),.exe,)
BIN     := $(BUILD)/maze$(EXT)
DOCS    := $(BUILD)/doc
DIST    := maze-1.0

.PHONY: all install uninstall clean dvi dist tests

all: $(BIN)

$(BIN):
	$(GO) build -o $(BIN) ./cmd/maze

# Install into $(PREFIX)/bin; override with: make install PREFIX=/any/dir
install: all
	mkdir -p $(PREFIX)/bin
	cp $(BIN) $(PREFIX)/bin/

uninstall:
	rm -f $(PREFIX)/bin/maze$(EXT)

clean:
	rm -rf $(BUILD) $(DIST).tar.gz coverage.out

# Documentation generated from the Go doc comments.
dvi:
	mkdir -p $(DOCS)
	$(GO) doc -all ./maze > $(DOCS)/maze.txt

dist:
	rm -rf $(BUILD)/$(DIST)
	mkdir -p $(BUILD)/$(DIST)
	cp -r cmd maze go.mod go.sum Makefile $(BUILD)/$(DIST)/
	tar -czf $(DIST).tar.gz -C $(BUILD) $(DIST)

tests:
	$(GO) test -cover ./...
