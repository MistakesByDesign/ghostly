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

.PHONY: check test lint vuln dist clean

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

## vuln: known vulnerabilities in the code and its dependencies
vuln:
	$(GOVULNCHECK) ./...

## dist: static binaries for every target plus SHA256SUMS in ./dist
dist:
	rm -rf dist && mkdir -p dist
	set -e; for t in $(TARGETS); do \
	  os=$${t%/*}; arch=$${t#*/}; ext=; [ "$$os" = windows ] && ext=.exe; \
	  GOOS=$$os GOARCH=$$arch go build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" \
	    -o dist/spectre-$$os-$$arch$$ext ./cmd/spectre; \
	done
	cd dist && sha256sum spectre-* > SHA256SUMS

clean:
	rm -rf dist
