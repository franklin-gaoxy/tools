BINARY_NAME := backup
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin

.PHONY: all build install clean

all: build

build:
	CGO_ENABLED=0 go build -o "$(BINARY_NAME)" .

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 0755 "$(BINARY_NAME)" "$(DESTDIR)$(BINDIR)/$(BINARY_NAME)"

clean:
	rm -f "$(BINARY_NAME)"
