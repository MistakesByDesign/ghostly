# The build. CI and releases run these same targets, so a green `make check`
# locally means a green CI run. The only prerequisite is Go: go.mod's
# toolchain line makes the go command fetch the pinned version itself.

# Tool versions; Renovate keeps them current (see renovate.json).
# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
GOLANGCI_LINT_VERSION ?= v2.15.0
# renovate: datasource=go depName=golang.org/x/vuln
GOVULNCHECK_VERSION ?= v1.10.0

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
TARGETS ?= linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)

# Static, reproducible binaries: no cgo, no file-system paths, no build ID.
export CGO_ENABLED := 0
LDFLAGS := -s -w -buildid= -X main.version=$(VERSION)

.PHONY: check test lint vuln dist install-test clean

## check: everything a change must pass before review
check: test lint vuln

## test: go vet and go test, including the test vectors
test:
	go vet ./...
	go test ./...

## lint: formatting and linters
lint:
	$(GOLANGCI_LINT) fmt --diff
	$(GOLANGCI_LINT) run
	@if command -v shellcheck >/dev/null; then shellcheck install.sh; \
	else echo "shellcheck not installed: skipped install.sh (CI runs it)"; fi

## vuln: known vulnerabilities in the code and its dependencies
vuln:
	$(GOVULNCHECK) ./...

## dist: static binaries for every target plus SHA256SUMS in ./dist
dist:
	rm -rf dist && mkdir -p dist
	set -e; for t in $(TARGETS); do \
	  os=$${t%/*}; arch=$${t#*/}; ext=; [ "$$os" = windows ] && ext=.exe; \
	  GOOS=$$os GOARCH=$$arch go build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" \
	    -o dist/ghostly-$$os-$$arch$$ext ./cmd/ghostly; \
	done
	cd dist && sha256sum ghostly-* > SHA256SUMS

## install-test: run install.sh against ./dist, and against a tampered copy,
## over local HTTP servers. gh is hidden: local builds carry no provenance.
install-test: dist
	@set -e; tmp=$$(mktemp -d); trap 'kill $$good $$bad 2>/dev/null; rm -rf "$$tmp"' EXIT; \
	cp -r dist "$$tmp/bad"; printf x >> "$$tmp/bad/ghostly-$$(go env GOOS)-$$(go env GOARCH)"; \
	(cd dist && exec python3 -m http.server 18765 --bind 127.0.0.1 >/dev/null 2>&1) & good=$$!; \
	(cd "$$tmp/bad" && exec python3 -m http.server 18766 --bind 127.0.0.1 >/dev/null 2>&1) & bad=$$!; \
	sleep 1; \
	kill -0 $$good && kill -0 $$bad || { echo "install-test: ports 18765/18766 are in use"; exit 1; }; \
	nogh="env -u GH_TOKEN -u GITHUB_TOKEN GH_CONFIG_DIR=$$tmp/gh"; \
	$$nogh GHOSTLY_DOWNLOAD_URL=http://127.0.0.1:18765 GHOSTLY_INSTALL_DIR="$$tmp/bin" sh ./install.sh; \
	test "$$("$$tmp/bin/ghostly" --version)" = "$(VERSION)"; \
	if $$nogh GHOSTLY_DOWNLOAD_URL=http://127.0.0.1:18766 GHOSTLY_INSTALL_DIR="$$tmp/bad-bin" sh ./install.sh 2>"$$tmp/err"; \
	then echo "install-test: install.sh accepted a tampered binary"; exit 1; fi; \
	grep -q "checksum mismatch" "$$tmp/err" || { cat "$$tmp/err"; echo "install-test: refused for the wrong reason"; exit 1; }; \
	test ! -e "$$tmp/bad-bin/ghostly"; \
	echo "install-test: installs a good release and refuses a tampered one"

clean:
	rm -rf dist
