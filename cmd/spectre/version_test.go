// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	built := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	tests := []struct {
		name    string
		ldflags string
		info    *debug.BuildInfo
		ok      bool
		want    string
	}{
		{"release build: -ldflags wins", "v0.1.0", built("v0.0.9"), true, "v0.1.0"},
		{"go install @v0.1.0", "dev", built("v0.1.0"), true, "v0.1.0"},
		{"go install @commit", "dev", built("v0.1.1-0.20261129170000-abcdef123456"), true, "v0.1.1-0.20261129170000-abcdef123456"},
		{"go build in a checkout", "dev", built("(devel)"), true, "dev"},
		{"empty module version", "dev", built(""), true, "dev"},
		{"no build info", "dev", nil, false, "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.ldflags, tt.info, tt.ok); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
