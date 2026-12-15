PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
HOST_ARCH := $(shell uname -m)

ifeq ($(HOST_ARCH),x86_64)
RELEASE_BINARY := $(PACKAGE_NAME)_linux_x86
else ifneq ($(filter aarch64 arm64,$(HOST_ARCH)),)
RELEASE_BINARY := $(PACKAGE_NAME)_linux_arm64
endif

.PHONY: all build install

all: build

build:
	@test -n "$(RELEASE_BINARY)" || { echo "Unsupported architecture: $(HOST_ARCH)" >&2; exit 1; }
	@test -s "$(RELEASE_BINARY)" || { echo "Missing release binary: $(RELEASE_BINARY)" >&2; exit 1; }

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 0755 "$(RELEASE_BINARY)" "$(DESTDIR)$(BINDIR)/$(BINARY_NAME)"
