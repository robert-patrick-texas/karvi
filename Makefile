GO ?= go
# The commit a build and the HTML footers name: COMMIT when given, on the
# command line or in the environment (a release passes
# source-release-vVERSION); else the checkout's own, git describe --always
# --dirty, when .git is in the tree's root; else development. Taken once.
ifeq ($(origin COMMIT),undefined)
COMMIT := $(shell if [ -e .git ]; then git describe --always --dirty 2>/dev/null || echo development; else echo development; fi)
endif
HTMLDIR ?= ../html
GOOS ?= linux
GOARCH ?= amd64

# What bin/ holds, written once. Each command has an executable named for
# the platform, and a link to it by the command's name. Each tool is one
# file. CHECKSUMS.sha256 lists every file. The targets below read these
# lists. The release's bin/ check, scripts/build-deb.sh, and
# scripts/check-deb.sh read them through bin-list. Four files keep their
# own list of the commands, and scripts/lib/lab-test.sh checks each
# against CMDS: verify-shipped.sh, install.sh, debian/rules, and
# sysutil-smoke-test.sh.
CMDS := karvi karvi-askpass karvi-prune karvi-audit
TOOLS := secret-scan
# The name of a command's executable for the platform, once in this file:
# $(call exe,karvi) is karvi-linux-amd64.
exe = $(1)-$(GOOS)-$(GOARCH)
EXES := $(foreach c,$(CMDS),bin/$(call exe,$(c)))
# Every file bin/ holds: the executables, then the tools.
FILES := $(EXES) $(foreach t,$(TOOLS),bin/$(t))

# A line break: the value between define and endef, less the last newline.
# A foreach in a recipe ends each command with it, so that make runs, and
# prints, one command a line.
define newline


endef

MODULE := github.com/robert-patrick-texas/karvi
LDFLAGS := -s -w \
	-X $(MODULE)/internal/buildinfo.Commit=$(COMMIT)

.PHONY: all fmt generate generated-clean deps vendor test vet build checksums html deb tools-build bin-list clean

all: generate test vet build

# Fetch and authenticate the exact dependencies declared by go.mod. Run this
# only on an approved Internet-connected build host or through an internal Go
# module proxy.
deps:
	$(GO) mod download
	$(GO) mod verify

# Materialize an offline dependency tree for a release source bundle.
vendor: deps
	$(GO) mod vendor

fmt:
	find . -path './vendor' -prune -o -name '*.go' -type f -print0 | xargs -0 gofmt -w

generate:
	$(GO) run ./tools/configgen
	$(GO) run ./tools/errorcodegen
	$(GO) run ./tools/mangen

# Every comparison counts: set -e, since the recipe is one shell line and
# its exit would otherwise be the last command's alone. The scratch folder
# goes at any end, a Ctrl-C included (scripts/lib/exit.sh), and Go's work
# folders with it (GOTMPDIR).
generated-clean:
	@set -e; . ./scripts/lib/exit.sh; tmp=$$(test_tmp generated); t=$${tmp#/tmp/}; on_exit 'rm -rf "/tmp/$${t:?}"'; export GOTMPDIR="$$tmp"; \
	$(GO) run ./tools/configgen -schema "$$tmp/config-schema.json" -reference "$$tmp/reference.toml"; \
	$(GO) run ./tools/errorcodegen -output "$$tmp/ERROR-CODES.md"; \
	$(GO) run ./tools/mangen -dir "$$tmp/man"; \
	cmp schema/config-schema.json "$$tmp/config-schema.json"; \
	cmp configs/reference.toml "$$tmp/reference.toml"; \
	cmp docs/ERROR-CODES.md "$$tmp/ERROR-CODES.md"; \
	for f in "$$tmp"/man/*; do cmp "packaging/man/$${f##*/}" "$$f"; done

# The documentation as HTML (tools/md-to-html): every Markdown file of the
# tree, an index, and images/, in HTMLDIR beside the tree, replaced whole.
# The footers name COMMIT, as a build does.
html:
	$(GO) run ./tools/md-to-html -src . -out "$(HTMLDIR)" -commit "$(COMMIT)"

# The Debian package of the tree as it stands, bin/'s executables as they
# are, into dist/ (scripts/build-deb.sh).
deb:
	./scripts/build-deb.sh

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

# build, and all through it, alone writes bin/'s executables: no suite is a
# target. A suite runs by its shebang against bin/, or the executable KARVI
# names, and scripts/lib/suites.sh's run_suites runs them all.
build:
	mkdir -p bin
	$(foreach c,$(CMDS),CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) build -buildvcs=false -trimpath -ldflags '$(LDFLAGS)' -o bin/$(call exe,$(c)) ./cmd/$(c)$(newline))
	$(foreach c,$(CMDS),ln -sfn $(call exe,$(c)) bin/$(c)$(newline))

# The sums of every file bin/ holds. The tools are built from the tree first,
# so no older build of a tool is summed. A missing executable stops it, and
# CHECKSUMS.sha256 stays as it was.
checksums: tools-build
	@$(foreach f,$(FILES),test -x $(f) || { echo '$(f) is missing or not executable; run make build' >&2; exit 1; }$(newline))
	sha256sum $(FILES) > CHECKSUMS.sha256

# The scan the canary suite and device-qualification.sh run,
# bin/secret-scan, for the executables' GOOS and GOARCH.
tools-build:
	mkdir -p bin
	$(foreach t,$(TOOLS),CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) GOTOOLCHAIN=local $(GO) build -buildvcs=false -trimpath -o bin/$(t) ./tools/$(t)$(newline))

# What bin/ holds after make build tools-build, one entry a line: "f
# bin/NAME" for a file, "l bin/NAME -> TARGET" for a link. Run it as make
# -s --no-print-directory bin-list, so that make prints nothing else.
bin-list:
	@printf 'f %s\n' $(FILES)
	@printf 'l %s\n' $(foreach c,$(CMDS),'bin/$(c) -> $(call exe,$(c))')

clean:
	set -e; for f in $(CMDS) $(patsubst bin/%,%,$(EXES)); do rm -f "bin/$${f:?}"; done
