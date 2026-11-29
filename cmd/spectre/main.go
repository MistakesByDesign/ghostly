// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

// Command spectre derives site passwords with the Spectre algorithm.
//
// This is an unofficial implementation; see README.md.
package main

import (
	"flag"
	"fmt"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	showVersion := flag.Bool("V", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	fmt.Fprintln(os.Stderr, "spectre: password derivation is not implemented yet")
	os.Exit(2)
}
