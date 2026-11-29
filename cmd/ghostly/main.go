// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

// Command ghostly derives site passwords, login names and security answers
// with the Spectre algorithm. Run "ghostly --help" for usage.
//
// This is an unofficial implementation; see README.md.
package main

import (
	"os"

	xterm "golang.org/x/term"
)

func main() {
	var term terminal
	if t, err := openTTY(); err == nil {
		term = t
	}
	stdin := input{os.Stdin, xterm.IsTerminal(int(os.Stdin.Fd()))}     //nolint:gosec // file descriptors fit in an int
	stdout := output{os.Stdout, xterm.IsTerminal(int(os.Stdout.Fd()))} //nolint:gosec // file descriptors fit in an int
	os.Exit(run(os.Args[1:], os.Getenv, term, stdin, stdout, os.Stderr))
}
