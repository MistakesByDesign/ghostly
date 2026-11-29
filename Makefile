# Thin wrapper around the Dockerfile; Docker (with BuildKit) is the only prerequisite.
# Each target maps to one Dockerfile stage, so CI and local runs behave the same.

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
SOURCE_DATE_EPOCH ?= $(shell git log -1 --pretty=%ct 2>/dev/null || echo 0)
DOCKER_BUILD := SOURCE_DATE_EPOCH=$(SOURCE_DATE_EPOCH) docker build --progress=plain

.PHONY: check test lint vuln dist clean

## check: everything a change must pass before review (test + lint + vuln)
check: test lint vuln

## test: go vet and go test ./..., including the test vectors
test:
	$(DOCKER_BUILD) --target test .

## lint: golangci-lint fmt --diff and golangci-lint run
lint:
	$(DOCKER_BUILD) --target lint .

## vuln: govulncheck on the source
vuln:
	$(DOCKER_BUILD) --target vuln .

## dist: static binaries for every target plus SHA256SUMS in ./dist
dist:
	$(DOCKER_BUILD) --target artifacts --build-arg VERSION=$(VERSION) -o dist .

clean:
	rm -rf dist
