PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
DATADIR ?= $(PREFIX)/share

.PHONY: install

install: install\ docker.sh template.sh
	install -d "$(DESTDIR)$(BINDIR)" "$(DESTDIR)$(DATADIR)/install_scripts"
	install -m 0755 "install docker.sh" "$(DESTDIR)$(BINDIR)/install-docker"
	install -m 0644 template.sh "$(DESTDIR)$(DATADIR)/install_scripts/template.sh"
