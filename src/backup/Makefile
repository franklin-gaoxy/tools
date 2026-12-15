BINARY_NAME := backup
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin

.PHONY: all build install clean

all: build

ifeq ($(wildcard go.mod),)
HOST_ARCH := $(shell uname -m)
ifeq ($(HOST_ARCH),x86_64)
INSTALL_BINARY := $(BINARY_NAME)_linux_x86
else ifneq ($(filter aarch64 arm64,$(HOST_ARCH)),)
INSTALL_BINARY := $(BINARY_NAME)_linux_arm64
endif

build:
	@test -n "$(INSTALL_BINARY)" || { echo "Unsupported architecture: $(HOST_ARCH)" >&2; exit 1; }
	@test -f "$(INSTALL_BINARY)" || { echo "Missing release binary: $(INSTALL_BINARY)" >&2; exit 1; }
else
INSTALL_BINARY := $(BINARY_NAME)

build:
	CGO_ENABLED=0 go build -o "$(BINARY_NAME)" .
endif

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 0755 "$(INSTALL_BINARY)" "$(DESTDIR)$(BINDIR)/$(BINARY_NAME)"

clean:
	rm -f "$(BINARY_NAME)"
