// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"golang.org/x/term"
)

// tty is the controlling terminal. Prompts are written to it directly, so
// they never mix with the result on stdout, even when stdout is piped.
type tty struct {
	in, out *os.File
}

// openTTY opens the controlling terminal, or returns an error if there is
// none (for example under cron or in CI).
func openTTY() (*tty, error) {
	inPath, outPath := "/dev/tty", "/dev/tty"
	if runtime.GOOS == "windows" {
		inPath, outPath = "CONIN$", "CONOUT$"
	}
	in, err := os.OpenFile(inPath, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	if !term.IsTerminal(int(in.Fd())) { //nolint:gosec // file descriptors fit in an int
		_ = in.Close()
		return nil, fmt.Errorf("%s is not a terminal", inPath)
	}
	out := in
	if outPath != inPath {
		if out, err = os.OpenFile(outPath, os.O_WRONLY, 0); err != nil {
			_ = in.Close()
			return nil, err
		}
	}
	return &tty{in: in, out: out}, nil
}

func (t *tty) ReadLine(prompt string) (string, error) {
	_, _ = fmt.Fprint(t.out, prompt)
	line, err := bufio.NewReader(t.in).ReadString('\n')
	return strings.TrimRight(line, "\r\n"), err
}

// ReadPassword reads without echo. If the user presses Ctrl-C meanwhile, it
// restores echo before exiting, so the shell isn't left without it.
func (t *tty) ReadPassword(prompt string) ([]byte, error) {
	fd := int(t.in.Fd()) //nolint:gosec // file descriptors fit in an int
	state, err := term.GetState(fd)
	if err != nil {
		return nil, err
	}
	interrupted := make(chan os.Signal, 1)
	// Every signal that the terminal can send, or that ends the process,
	// while echo is off. Ctrl-\ (SIGQUIT) would otherwise dump goroutines and
	// exit with echo still off.
	signal.Notify(interrupted, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGHUP)
	done := make(chan struct{})
	defer func() {
		signal.Stop(interrupted)
		close(done)
	}()
	go func() {
		select {
		case <-interrupted:
			_ = term.Restore(fd, state)
			_, _ = fmt.Fprintln(t.out)
			os.Exit(130)
		case <-done:
		}
	}()

	_, _ = fmt.Fprint(t.out, prompt)
	password, err := term.ReadPassword(fd)
	_, _ = fmt.Fprintln(t.out)
	return password, err
}
