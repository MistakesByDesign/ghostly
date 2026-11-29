// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

// The default test-vector user; expected results are the vectors'.
const (
	vectorUser     = "Robert Lee Mitchell"
	vectorPassword = "banana colored duckling"
	vectorKeyID    = "98EEF4D1"
)

// fakeTerminal answers prompts from a script and records them.
type fakeTerminal struct {
	userName string
	password string
	prompts  []string
}

func (f *fakeTerminal) ReadLine(prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	return f.userName, nil
}

func (f *fakeTerminal) ReadPassword(prompt string) ([]byte, error) {
	f.prompts = append(f.prompts, prompt)
	return []byte(f.password), nil
}

type result struct {
	code           int
	stdout, stderr string
	prompts        []string
}

type invocation struct {
	args        []string
	env         map[string]string
	terminal    *fakeTerminal // nil means no terminal is available
	stdin       string
	stdinIsTTY  bool
	stdoutIsTTY bool
}

// runCLI runs the CLI and checks that the primary password never reaches
// its output, whatever else the test asserts.
func runCLI(t *testing.T, in invocation) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	env := func(k string) string { return in.env[k] }
	var term terminal
	if in.terminal != nil {
		term = in.terminal
	}
	code := run(in.args, env, term, input{strings.NewReader(in.stdin), in.stdinIsTTY}, output{&stdout, in.stdoutIsTTY}, &stderr)
	r := result{code: code, stdout: stdout.String(), stderr: stderr.String()}
	if in.terminal != nil {
		r.prompts = in.terminal.prompts
	}
	if strings.Contains(r.stdout+r.stderr, vectorPassword) {
		t.Error("the primary password appeared in the output")
	}
	return r
}

// withUser is the usual setup: user name from the environment, primary
// password typed at the terminal.
func withUser(args ...string) invocation {
	return invocation{
		args:     args,
		env:      map[string]string{"GHOSTLY_USER": vectorUser},
		terminal: &fakeTerminal{password: vectorPassword},
	}
}

func TestDerivesEachKindOfResult(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string // vector
	}{
		{"password defaults to maximum", []string{"password", "spectre.app"}, "FB22U#U*LPFWlWxaxK2."},
		{"style flag after site", []string{"password", "spectre.app", "--style", "long"}, "ReqoCenuXonu1?"},
		{"style flag before site", []string{"password", "-s", "long", "spectre.app"}, "ReqoCenuXonu1?"},
		{"highest counter", []string{"password", "spectre.app", "-s", "long", "--counter", "4294967294"}, "LoqiWarcFetd6("},
		{"login", []string{"login", "spectre.app"}, "wesruqori"},
		{"answer", []string{"answer", "spectre.app"}, "zowp quy roxzuyu qim"},
		{"answer to a question", []string{"answer", "spectre.app", "question"}, "lek yubgiguko ruzo"},
		{"flags after --", []string{"answer", "-s", "phrase", "--", "spectre.app", "question"}, "lek yubgiguko ruzo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runCLI(t, withUser(tt.args...))
			if r.code != 0 {
				t.Fatalf("exit %d: %s", r.code, r.stderr)
			}
			if r.stdout != tt.want+"\n" {
				t.Errorf("stdout = %q, want %q", r.stdout, tt.want+"\n")
			}
		})
	}
}

// Expected keys are from internal/spectre/testdata/derived_keys.json, which
// libsodium generated.
const (
	key512      = "dRfNWzXVsv3Hp/pIKaQAcBC1kYAhmvnKGpg3W7JuqwINWXz5aXwSomlujq5QBjcKD+iixpguWwkmWeWKIWgzmg=="
	key256SSH   = "enlj9jS94xfxe9JntB30uuegCxb3T4F+Zhyr2fGYvmk="
	key256Label = "ssh"
)

func TestDerivesKeys(t *testing.T) {
	t.Run("raw bytes by default, no newline", func(t *testing.T) {
		r := runCLI(t, withUser("key", "spectre.app"))
		want, _ := base64.StdEncoding.DecodeString(key512)
		if r.code != 0 || r.stdout != string(want) {
			t.Errorf("exit %d, got %d bytes of stdout, want the 64-byte reference key: %s", r.code, len(r.stdout), r.stderr)
		}
	})
	t.Run("base64 with a newline", func(t *testing.T) {
		r := runCLI(t, withUser("key", "spectre.app", "--base64"))
		if r.code != 0 || r.stdout != key512+"\n" {
			t.Errorf("exit %d, stdout isn't the reference key: %s", r.code, r.stderr)
		}
	})
	t.Run("label and size", func(t *testing.T) {
		r := runCLI(t, withUser("key", "spectre.app", key256Label, "--bits", "256", "--base64"))
		if r.code != 0 || r.stdout != key256SSH+"\n" {
			t.Errorf("exit %d, stdout isn't the reference key: %s", r.code, r.stderr)
		}
	})
	t.Run("key ID still on stderr", func(t *testing.T) {
		r := runCLI(t, withUser("key", "spectre.app", "--base64"))
		if !strings.Contains(r.stderr, "Key ID: "+vectorKeyID) {
			t.Errorf("stderr = %q", r.stderr)
		}
	})
}

// Raw key bytes would garble a terminal, so they're refused there before
// anything is asked; --base64 is fine.
func TestRawKeyRefusesTerminal(t *testing.T) {
	in := withUser("key", "spectre.app")
	in.stdoutIsTTY = true
	r := runCLI(t, in)
	if r.code != 2 || !strings.Contains(r.stderr, "--base64") || r.stdout != "" {
		t.Errorf("exit %d, %d bytes on stdout, stderr %q: want exit 2, no output, suggesting --base64", r.code, len(r.stdout), r.stderr)
	}
	if len(in.terminal.prompts) != 0 {
		t.Error("prompted before refusing")
	}

	in = withUser("key", "spectre.app", "--base64")
	in.stdoutIsTTY = true
	if r := runCLI(t, in); r.code != 0 || r.stdout != key512+"\n" {
		t.Errorf("--base64 to a terminal: exit %d, stdout isn't the reference key", r.code)
	}
}

func TestShowsShortKeyIDOnStderr(t *testing.T) {
	r := runCLI(t, withUser("password", "spectre.app"))
	if !strings.Contains(r.stderr, "Key ID: "+vectorKeyID+"\n") {
		t.Errorf("stderr = %q, want the key ID %s", r.stderr, vectorKeyID)
	}
	if strings.Contains(r.stderr, "98EEF4D1D") {
		t.Error("stderr shows more than 8 hex digits of the key ID")
	}

	quiet := runCLI(t, withUser("password", "spectre.app", "--quiet"))
	if quiet.stderr != "" {
		t.Errorf("--quiet: stderr = %q, want empty", quiet.stderr)
	}
}

func TestUserNameSources(t *testing.T) {
	t.Run("flag beats environment", func(t *testing.T) {
		in := withUser("password", "spectre.app", "--user", "⛄", "-s", "long")
		r := runCLI(t, in)
		if r.stdout != "Wewa9$YaqdDaje\n" { // v3_mb_userName
			t.Errorf("stdout = %q: --user should win over $GHOSTLY_USER", r.stdout)
		}
	})
	t.Run("prompted when unset", func(t *testing.T) {
		in := invocation{
			args:     []string{"password", "spectre.app"},
			terminal: &fakeTerminal{userName: vectorUser, password: vectorPassword},
		}
		r := runCLI(t, in)
		if r.code != 0 || r.stdout != "FB22U#U*LPFWlWxaxK2.\n" {
			t.Fatalf("exit %d, stdout %q: %s", r.code, r.stdout, r.stderr)
		}
		if len(r.prompts) != 2 || r.prompts[0] != "User name: " || r.prompts[1] != "Primary password: " {
			t.Errorf("prompts = %q", r.prompts)
		}
	})
}

func TestPasswordStdin(t *testing.T) {
	in := invocation{
		args:  []string{"password", "spectre.app", "--password-stdin"},
		env:   map[string]string{"GHOSTLY_USER": vectorUser},
		stdin: vectorPassword + "\nignored second line\n",
	}
	r := runCLI(t, in)
	if r.code != 0 || r.stdout != "FB22U#U*LPFWlWxaxK2.\n" {
		t.Fatalf("exit %d, stdout %q: %s", r.code, r.stdout, r.stderr)
	}
}

// Reading a terminal with --password-stdin would echo the primary password.
func TestPasswordStdinRefusesTerminal(t *testing.T) {
	in := withUser("password", "spectre.app", "--password-stdin")
	in.stdinIsTTY = true
	r := runCLI(t, in)
	if r.code != 2 || !strings.Contains(r.stderr, "stdin is a terminal") {
		t.Errorf("exit %d, stderr %q: want exit 2 explaining stdin is a terminal", r.code, r.stderr)
	}
	if len(in.terminal.prompts) != 0 {
		t.Error("prompted after refusing --password-stdin")
	}
}

func TestWithoutTerminalRequiresPasswordStdin(t *testing.T) {
	in := invocation{
		args: []string{"password", "spectre.app"},
		env:  map[string]string{"GHOSTLY_USER": vectorUser},
	}
	r := runCLI(t, in)
	if r.code != 1 || !strings.Contains(r.stderr, "--password-stdin") {
		t.Errorf("exit %d, stderr %q: want exit 1 pointing at --password-stdin", r.code, r.stderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout = %q, want empty", r.stdout)
	}
}

func TestUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string // in stderr
	}{
		{"no verb", nil, "usage:"},
		{"unknown verb", []string{"pasword", "spectre.app"}, `unknown command "pasword"`},
		{"missing site", []string{"password"}, "missing site"},
		{"extra argument", []string{"password", "a.com", "b.com"}, "unexpected argument"},
		{"counter zero", []string{"password", "spectre.app", "-c", "0"}, "between 1 and 4294967294"},
		{"counter too high", []string{"password", "spectre.app", "-c", "4294967295"}, "between 1 and 4294967294"},
		{"counter not a number", []string{"password", "spectre.app", "-c", "two"}, "between 1 and 4294967294"},
		{"counter empty", []string{"password", "spectre.app", "-c="}, "between 1 and 4294967294"},
		{"unknown style", []string{"password", "spectre.app", "-s", "huge"}, "maximum, long, medium, short, basic, pin, name, phrase"},
		{"unknown flag", []string{"password", "spectre.app", "--algorithm", "2"}, "algorithm"},
		{"key size too small", []string{"key", "spectre.app", "--bits", "120"}, "128 to 512 bits, in multiples of 8"},
		{"key size not a multiple of 8", []string{"key", "spectre.app", "--bits", "130"}, "128 to 512 bits, in multiples of 8"},
		{"style on a key", []string{"key", "spectre.app", "--style", "long"}, "--style doesn't apply to keys"},
		{"bits on a password", []string{"password", "spectre.app", "--bits", "256"}, "--bits and --base64 apply only to keys"},
		{"base64 on a login", []string{"login", "spectre.app", "--base64"}, "--bits and --base64 apply only to keys"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := withUser(tt.args...)
			r := runCLI(t, in)
			if r.code != 2 {
				t.Errorf("exit %d, want 2", r.code)
			}
			if !strings.Contains(r.stderr, tt.want) {
				t.Errorf("stderr = %q, want it to mention %q", r.stderr, tt.want)
			}
			if len(in.terminal.prompts) != 0 {
				t.Error("prompted before rejecting the arguments")
			}
		})
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}, {"password", "--help"}} {
		r := runCLI(t, withUser(args...))
		if r.code != 0 || !strings.Contains(r.stdout, "usage:") {
			t.Errorf("%q: exit %d, stdout %q", args, r.code, r.stdout)
		}
	}
	r := runCLI(t, withUser("--version"))
	if r.code != 0 || r.stdout != version+"\n" {
		t.Errorf("--version: exit %d, stdout %q", r.code, r.stdout)
	}
}

// Errors from the algorithm package carry a "spectre:" prefix; the CLI shows
// them under its own name, once.
func TestErrorsCarryOnePrefix(t *testing.T) {
	in := withUser("password", "spectre.app")
	in.terminal.password = ""
	r := runCLI(t, in)
	want := "ghostly: user name, primary password and site must not be empty\n"
	if r.code != 1 || r.stderr != want {
		t.Errorf("exit %d, stderr %q; want exit 1, stderr %q", r.code, r.stderr, want)
	}
}

func TestTerminalErrorsAreReported(t *testing.T) {
	var stdout, stderr bytes.Buffer
	env := func(string) string { return vectorUser }
	code := run([]string{"password", "spectre.app"}, env, failingTerminal{}, input{strings.NewReader(""), false}, output{&stdout, false}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "interrupted") {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
}

type failingTerminal struct{}

func (failingTerminal) ReadLine(string) (string, error)     { return "", errors.New("interrupted") }
func (failingTerminal) ReadPassword(string) ([]byte, error) { return nil, errors.New("interrupted") }
