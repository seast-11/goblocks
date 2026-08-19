PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
CONFIG_DIR ?= $(HOME)/.config/goblocks
# XDG state dir for logs (same default the binary uses internally)
LOG_DIR ?= $(or $(XDG_STATE_HOME),$(HOME)/.local/state)/goblocks
BINARY ?= dwmblocks

all: build

# Build straight into the install dir: go build -o is atomic (temp + rename),
# so a failed build leaves the running binary in place, and no artifact
# ever lands in the source tree.
build:
	go build -o $(BINDIR)/$(BINARY) .

install: build
	-pkill $(BINARY) 2>/dev/null || true
	mkdir -p $(CONFIG_DIR) $(LOG_DIR)
	cp -n config.json $(CONFIG_DIR)/config.json 2>/dev/null || true
	# stderr redirect catches anything the logger itself doesn't (e.g. a
	# runtime crash), alongside the in-process log file output.
	$(BINDIR)/$(BINARY) 2>>$(LOG_DIR)/goblocks.log &

clean:
	rm -f $(BINDIR)/$(BINARY)

uninstall: clean
	rm -f $(CONFIG_DIR)/config.json

.PHONY: all build install clean uninstall
