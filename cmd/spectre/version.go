// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "runtime/debug"

// version is set at build time with -ldflags "-X main.version=...", as
// release builds do. Other builds resolve it in init.
var version = "dev"

func init() {
	info, ok := debug.ReadBuildInfo()
	version = resolveVersion(version, info, ok)
}

// resolveVersion picks the version to report. A version set with -ldflags
// wins. Otherwise it reports the module version Go recorded: the tag for
// `go install module@v0.1.0`, a pseudo-version for a commit, or, for a
// plain `go build` in a checkout, one derived from git (e.g. v0.1.0+dirty).
// Without any of those it reports "dev".
func resolveVersion(ldflags string, info *debug.BuildInfo, ok bool) string {
	if ldflags != "dev" {
		return ldflags
	}
	if ok && info != nil {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return "dev"
}
