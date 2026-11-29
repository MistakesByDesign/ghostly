#!/bin/sh
# Copyright (C) 2026 The spectre-go authors.
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Installs the spectre binary from a GitHub release, after verifying it.
#
#   curl -fsSL https://raw.githubusercontent.com/MistakesByDesign/spectre-go/main/install.sh | sh
#
# Environment:
#   SPECTRE_VERSION      release tag to install, e.g. v0.1.0 (default: latest)
#   SPECTRE_INSTALL_DIR  where to put the binary (default: ~/.local/bin)
#   SPECTRE_DOWNLOAD_URL base URL of the release assets (default: the GitHub
#                        release; for mirrors and the installer's own tests)
#
# The binary is checked against the release's SHA256SUMS, and the install
# aborts on any mismatch. If the GitHub CLI is installed and logged in, the
# signed build provenance is verified as well.

set -eu

repo="MistakesByDesign/spectre-go"
version="${SPECTRE_VERSION:-latest}"
install_dir="${SPECTRE_INSTALL_DIR:-$HOME/.local/bin}"

say() { printf 'spectre-install: %s\n' "$*" >&2; }
fail() {
	say "error: $*"
	exit 1
}

# Downloads URL to FILE, with whichever client is available. Only HTTPS is
# allowed, including on redirects, unless SPECTRE_DOWNLOAD_URL is set.
fetch() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL --proto "$protocols" --proto-redir "$protocols" -o "$2" "$1"
	elif command -v wget >/dev/null 2>&1; then
		if [ "$protocols" = "=https" ]; then
			case "$1" in https://*) ;; *) fail "refusing non-HTTPS URL $1" ;; esac
			wget -q --https-only -O "$2" "$1"
		else
			wget -q -O "$2" "$1"
		fi
	else
		fail "neither curl nor wget is installed"
	fi
}

# Prints the SHA-256 of FILE.
sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		fail "neither sha256sum nor shasum is installed, so the download can't be verified"
	fi
}

case "$(uname -s)" in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) fail "unsupported system $(uname -s); download a binary from https://github.com/$repo/releases" ;;
esac
case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) fail "unsupported CPU $(uname -m); download a binary from https://github.com/$repo/releases" ;;
esac
asset="spectre-$os-$arch"

protocols="=https"
if [ -n "${SPECTRE_DOWNLOAD_URL:-}" ]; then
	base="$SPECTRE_DOWNLOAD_URL"
	protocols="=https,http"
	version="from $base"
elif [ "$version" = latest ]; then
	base="https://github.com/$repo/releases/latest/download"
else
	base="https://github.com/$repo/releases/download/$version"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

say "downloading $asset ($version)"
fetch "$base/$asset" "$tmp/$asset" || fail "couldn't download $base/$asset"
fetch "$base/SHA256SUMS" "$tmp/SHA256SUMS" || fail "couldn't download $base/SHA256SUMS"

expected="$(awk -v f="$asset" '$2 == f || $2 == "*" f { print $1 }' "$tmp/SHA256SUMS")"
[ -n "$expected" ] || fail "SHA256SUMS has no entry for $asset"
actual="$(sha256 "$tmp/$asset")"
[ "$actual" = "$expected" ] || fail "checksum mismatch for $asset: expected $expected, got $actual. Nothing was installed."
say "checksum verified"

if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
	gh attestation verify "$tmp/$asset" --repo "$repo" >/dev/null ||
		fail "build provenance didn't verify for $asset. Nothing was installed."
	say "build provenance verified"
else
	say "note: install and log in to the GitHub CLI to also verify build provenance:"
	say "  gh attestation verify $install_dir/spectre --repo $repo"
fi

mkdir -p "$install_dir"
chmod 755 "$tmp/$asset"
mv -f "$tmp/$asset" "$install_dir/spectre"
say "installed $install_dir/spectre ($("$install_dir/spectre" --version))"

case ":$PATH:" in
*":$install_dir:"*) ;;
*) say "note: $install_dir isn't on your PATH; add it to your shell profile" ;;
esac
