// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

// Command spectre derives site passwords, login names and security answers
// with the Spectre algorithm. Run "spectre --help" for usage.
//
// This is an unofficial implementation; see README.md.
package main

import (
	"os"

	xterm "golang.org/x/term"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	var term terminal
	if t, err := openTTY(); err == nil {
		term = t
	}
	stdin := input{os.Stdin, xterm.IsTerminal(int(os.Stdin.Fd()))} //nolint:gosec // file descriptors fit in an int
	os.Exit(run(os.Args[1:], os.Getenv, term, stdin, os.Stdout, os.Stderr))
}
