# syntax=docker/dockerfile:1
# Copyright (C) 2026 The spectre-go authors.
# SPDX-License-Identifier: GPL-3.0-or-later
#
# The single source of truth for checks and release binaries. Run it via the Makefile.
# Pin the base images by digest before cutting a release.

ARG GO_VERSION=1.27.4
ARG ALPINE_VERSION=3.24
ARG GOLANGCI_LINT_VERSION=v2.15.0
ARG GOVULNCHECK_VERSION=v1.10.0

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS base
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum* ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .

# `docker build --target test .` runs vet and the full test suite, including the vectors.
FROM base AS test
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go vet ./... && go test ./...

# `docker build --target lint .` checks formatting and runs the linters.
FROM golangci/golangci-lint:${GOLANGCI_LINT_VERSION}-alpine AS lint
WORKDIR /src
ENV CGO_ENABLED=0
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/root/.cache/golangci-lint \
    golangci-lint fmt --diff && golangci-lint run

# `docker build --target vuln .` scans the source for known vulnerabilities.
FROM base AS vuln
ARG GOVULNCHECK_VERSION
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go install golang.org/x/vuln/cmd/govulncheck@${GOVULNCHECK_VERSION} && govulncheck ./...

# Cross-compiles the static binaries. Pure-Go cross-compiling needs no emulation.
FROM test AS build
ARG VERSION=dev
ARG TARGETS="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64"
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    set -e; for t in $TARGETS; do \
      os=${t%/*}; arch=${t#*/}; ext=; [ "$os" = windows ] && ext=.exe; \
      GOOS=$os GOARCH=$arch go build -buildvcs=false \
        -ldflags "-s -w -buildid= -X main.version=${VERSION}" \
        -o /out/spectre-${os}-${arch}${ext} ./cmd/spectre; \
    done; \
    cd /out && sha256sum spectre-* > SHA256SUMS

# `docker build --target artifacts -o dist .` exports the binaries and SHA256SUMS.
FROM scratch AS artifacts
COPY --from=build /out/ /
