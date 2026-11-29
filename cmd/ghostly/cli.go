// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bufio"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/MistakesByDesign/ghostly/internal/spectre"
)

// Exit codes.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

const usage = `usage: ghostly <command> <site> [options]

Commands:
  password <site>             the password for a site
  login <site>                a login name for the site
  answer <site> [question]    the answer to a site's security question
  key <site> [label]          a raw cryptographic key for the site; each
                              label gives a separate key

Options:
  -u, --user NAME      user name (default: $GHOSTLY_USER, else asked)
  -c, --counter N      increment to replace a site's result: 1 to 4294967294 (default 1)
  -s, --style STYLE    maximum, long, medium, short, basic, pin, name, phrase
                       (default: maximum for passwords, name for logins,
                       phrase for answers)
      --bits N         key size: 128 to 512, in multiples of 8 (default 512)
      --base64         print a key as base64 text instead of raw bytes
      --password-stdin read the primary password from the first line of stdin
  -q, --quiet          don't show the key ID
  -h, --help           show this help
  -V, --version        show the version

The primary password is asked for without echo. The result is the only
thing written to stdout. Keys are raw bytes with no newline unless --base64
is given, and raw bytes are never written to a terminal.
`

// terminal is where the user is asked for input. Prompts go to the terminal,
// not to stdout, so the result stays the only thing on stdout.
type terminal interface {
	ReadLine(prompt string) (string, error)
	ReadPassword(prompt string) ([]byte, error)
}

type namedStyle struct {
	name  string
	style spectre.Style
}

// styles in the order help and errors list them.
var styles = []namedStyle{
	{"maximum", spectre.Maximum},
	{"long", spectre.Long},
	{"medium", spectre.Medium},
	{"short", spectre.Short},
	{"basic", spectre.Basic},
	{"pin", spectre.PIN},
	{"name", spectre.Name},
	{"phrase", spectre.Phrase},
}

func styleByName(name string) (spectre.Style, bool) {
	i := slices.IndexFunc(styles, func(s namedStyle) bool { return s.name == strings.ToLower(name) })
	if i < 0 {
		return 0, false
	}
	return styles[i].style, true
}

func styleNames() []string {
	names := make([]string, len(styles))
	for i, s := range styles {
		names[i] = s.name
	}
	return names
}

// input is the process's stdin, and whether it is a terminal.
type input struct {
	io.Reader
	isTerminal bool
}

// output is the process's stdout, and whether it is a terminal.
type output struct {
	io.Writer
	isTerminal bool
}

// usageError is a mistake in the command line; it exits with exitUsage.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error {
	return usageError{fmt.Sprintf(format, a...)}
}

// request is a parsed command line.
type request struct {
	command       string
	site          string
	question      string
	user          string
	options       spectre.Options
	keyOptions    spectre.KeyOptions
	base64        bool
	passwordStdin bool
	quiet         bool
}

// run is the whole CLI. term is nil when no terminal is available.
func run(args []string, getenv func(string) string, term terminal, stdin input, stdout output, stderr io.Writer) int {
	req, help, err := parse(args)
	switch {
	case err != nil:
	case req.passwordStdin && stdin.isTerminal:
		// Reading a terminal in normal mode would echo the primary password.
		err = usagef("--password-stdin needs piped input, but stdin is a terminal; leave it off to be asked without echo")
	case req.command == "key" && !req.base64 && stdout.isTerminal:
		// Raw bytes would garble the terminal and could include control codes.
		err = usagef("refusing to write raw key bytes to a terminal; redirect stdout or use --base64")
	}
	switch {
	case help:
		_, _ = io.WriteString(stdout, usage)
		return exitOK
	case errors.Is(err, errVersion):
		_, _ = fmt.Fprintln(stdout, version)
		return exitOK
	case err != nil:
		_, _ = fmt.Fprintf(stderr, "ghostly: %s\n\n%s", message(err), usage)
		return exitUsage
	}

	result, keyID, err := derive(req, getenv, term, stdin)
	defer clear(result)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ghostly: %s\n", message(err))
		return exitError
	}
	if !req.quiet {
		_, _ = fmt.Fprintf(stderr, "Key ID: %s\n", keyID[:8])
	}
	if _, err := stdout.Write(result); err != nil {
		_, _ = fmt.Fprintf(stderr, "ghostly: writing the result: %v\n", err)
		return exitError
	}
	return exitOK
}

var errVersion = errors.New("version requested")

// message is err's text for the user. The algorithm package prefixes its
// errors with "spectre: ", which the CLI replaces with its own name.
func message(err error) string {
	return strings.TrimPrefix(err.Error(), "spectre: ")
}

// parse reads the command line. Options may come before or after the
// positional arguments; "--" ends the options.
func parse(args []string) (req request, help bool, err error) {
	if len(args) == 0 {
		return req, false, usagef("missing command")
	}
	switch args[0] {
	case "-h", "--help", "help":
		return req, true, nil
	case "-V", "--version":
		return req, false, errVersion
	case "password", "login", "answer", "key":
		req.command = args[0]
	default:
		return req, false, usagef("unknown command %q", args[0])
	}

	fs := flag.NewFlagSet("ghostly", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	var counter, style, bits string
	counterSet, bitsSet := false, false
	for _, name := range []string{"u", "user"} {
		fs.StringVar(&req.user, name, "", "")
	}
	for _, name := range []string{"c", "counter"} {
		// A Func, not a StringVar, so that an empty value counts as given.
		fs.Func(name, "", func(v string) error { counter, counterSet = v, true; return nil })
	}
	for _, name := range []string{"s", "style"} {
		fs.StringVar(&style, name, "", "")
	}
	for _, name := range []string{"q", "quiet"} {
		fs.BoolVar(&req.quiet, name, false, "")
	}
	for _, name := range []string{"h", "help"} {
		fs.BoolVar(&help, name, false, "")
	}
	fs.BoolVar(&req.passwordStdin, "password-stdin", false, "")
	fs.Func("bits", "", func(v string) error { bits, bitsSet = v, true; return nil })
	fs.BoolVar(&req.base64, "base64", false, "")

	rest := args[1:]
	var positional, afterDashes []string
	if i := slices.Index(rest, "--"); i >= 0 {
		rest, afterDashes = rest[:i], rest[i+1:]
	}
	for {
		if err := fs.Parse(rest); err != nil {
			return req, false, usagef("%v", strings.TrimPrefix(err.Error(), "flag provided but not defined: "))
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		rest = fs.Args()[1:]
	}
	if help {
		return req, true, nil
	}
	positional = append(positional, afterDashes...)

	isKey := req.command == "key"
	switch {
	case isKey && style != "":
		return req, false, usagef("--style doesn't apply to keys")
	case !isKey && (bitsSet || req.base64):
		return req, false, usagef("--bits and --base64 apply only to keys")
	}

	maxPositional := 1
	if req.command == "answer" || isKey {
		maxPositional = 2
	}
	switch {
	case len(positional) == 0 || positional[0] == "":
		return req, false, usagef("missing site")
	case len(positional) > maxPositional:
		return req, false, usagef("unexpected argument %q", positional[maxPositional])
	}
	req.site = positional[0]
	if len(positional) == 2 {
		req.question = positional[1]
	}

	if counterSet {
		n, err := strconv.ParseUint(counter, 10, 32)
		if err != nil || n == 0 || n == math.MaxUint32 {
			return req, false, usagef("counter must be a number between 1 and 4294967294")
		}
		req.options.Counter = uint32(n)
	}
	if bitsSet {
		n, err := strconv.Atoi(bits)
		if err != nil || n < 128 || n > 512 || n%8 != 0 {
			return req, false, usagef("key size must be 128 to 512 bits, in multiples of 8")
		}
		req.keyOptions.Bits = n
	}
	req.keyOptions.Counter = req.options.Counter
	if style != "" {
		s, ok := styleByName(style)
		if !ok {
			return req, false, usagef("unknown style %q; use one of %s", style, strings.Join(styleNames(), ", "))
		}
		req.options.Style = s
	}
	return req, false, nil
}

// derive asks for whatever the command line didn't provide and derives the
// result, as the exact bytes to write to stdout. It returns the key ID so the
// user can spot a mistyped primary password.
func derive(req request, getenv func(string) string, term terminal, stdin input) (result []byte, keyID string, err error) {
	user := req.user
	if user == "" {
		user = getenv("GHOSTLY_USER")
	}
	if user == "" {
		if term == nil {
			return nil, "", errors.New("no terminal to ask for the user name; use --user or $GHOSTLY_USER")
		}
		if user, err = term.ReadLine("User name: "); err != nil {
			return nil, "", err
		}
	}

	var password []byte
	switch {
	case req.passwordStdin:
		line, err := bufio.NewReader(stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, "", fmt.Errorf("reading the primary password from stdin: %w", err)
		}
		password = []byte(strings.TrimRight(line, "\r\n"))
	case term == nil:
		return nil, "", errors.New("no terminal to ask for the primary password; use --password-stdin")
	default:
		if password, err = term.ReadPassword("Primary password: "); err != nil {
			return nil, "", err
		}
	}
	defer clear(password)

	key, err := spectre.NewUserKey(user, string(password))
	if err != nil {
		return nil, "", err
	}
	var text string
	switch req.command {
	case "password":
		text, err = key.Password(req.site, req.options)
	case "login":
		text, err = key.Login(req.site, req.options)
	case "answer":
		text, err = key.Answer(req.site, req.question, req.options)
	case "key":
		var raw []byte
		if raw, err = key.Key(req.site, req.question, req.keyOptions); err != nil {
			return nil, "", err
		}
		if !req.base64 {
			return raw, key.ID(), nil
		}
		text = base64.StdEncoding.EncodeToString(raw)
		clear(raw)
	}
	if err != nil {
		return nil, "", err
	}
	return []byte(text + "\n"), key.ID(), nil
}
