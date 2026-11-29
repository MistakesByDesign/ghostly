// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import (
	"encoding/base64"
	"encoding/hex"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// These tests keep docs/algorithm.md, the public specification, in step
// with the code: its tables must match templates.go, and every number in
// its worked example must be what the code computes.

func readSpec(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/algorithm.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSpecCharacterClasses(t *testing.T) {
	spec := readSpec(t)
	rows := regexp.MustCompile("(?m)^\\| `(.)` \\| `+(.+?)`+ \\| (\\d+) \\|$").FindAllStringSubmatch(spec, -1)
	space := regexp.MustCompile("(?m)^\\| ` ` \\| a space \\| 1 \\|$").MatchString(spec)

	if len(rows)+boolInt(space) != len(characterClasses) {
		t.Fatalf("spec lists %d character classes, code has %d", len(rows)+boolInt(space), len(characterClasses))
	}
	for _, r := range rows {
		class, chars, size := r[1][0], r[2], r[3]
		if characterClasses[class] != chars {
			t.Errorf("class %c: spec lists %q, code has %q", class, chars, characterClasses[class])
		}
		if size != strconv.Itoa(len(chars)) {
			t.Errorf("class %c: spec says size %s, it has %d characters", class, size, len(chars))
		}
	}
	if characterClasses[' '] != " " {
		t.Error("code has no space class, but the spec lists one")
	}
}

func TestSpecStyles(t *testing.T) {
	names := map[string]Style{
		"maximum": Maximum, "long": Long, "medium": Medium, "short": Short,
		"basic": Basic, "pin": PIN, "name": Name, "phrase": Phrase,
	}
	rows := regexp.MustCompile("(?m)^\\| `([a-z]+)` \\| (\\d+) \\| `([^`]+)` \\|").FindAllStringSubmatch(readSpec(t), -1)
	if len(rows) != len(templates) {
		t.Fatalf("spec lists %d styles, code has %d", len(rows), len(templates))
	}
	seen := map[Style]bool{}
	for _, r := range rows {
		style, ok := names[r[1]]
		if !ok {
			t.Errorf("spec lists unknown style %q", r[1])
			continue
		}
		if seen[style] {
			t.Errorf("spec lists style %s twice", r[1])
		}
		seen[style] = true
		if r[2] != strconv.Itoa(len(templates[style])) {
			t.Errorf("%s: spec says %s templates, code has %d", r[1], r[2], len(templates[style]))
		}
		if r[3] != templates[style][0] {
			t.Errorf("%s: spec's example template %q isn't the first one, %q", r[1], r[3], templates[style][0])
		}
	}
}

// TestSpecWorkedExample recomputes the worked example, whose inputs are the
// public test-vector user, and checks every value the spec prints.
func TestSpecWorkedExample(t *testing.T) {
	spec := readSpec(t)
	const user, password, site = "Robert Lee Mitchell", "banana colored duckling", "spectre.app"

	key, err := NewUserKey(user, password)
	if err != nil {
		t.Fatal(err)
	}
	userSalt := saltBuilder{}
	userSalt.text(scopePassword)
	userSalt.name(user)
	siteSalt := saltBuilder{}
	siteSalt.text(scopePassword)
	siteSalt.name(site)
	siteSalt.number(1)
	siteKey, err := key.siteKey(scopePassword, site, 1, "")
	if err != nil {
		t.Fatal(err)
	}

	for _, block := range []struct {
		heading string
		want    []byte
	}{
		{"**User-key salt**", userSalt.bytes()},
		{"**User key**", key.secret.key[:]},
		{"**Site-key salt**", siteSalt.bytes()},
		{"**Site key**", siteKey[:]},
	} {
		if got := hexBlockAfter(t, spec, block.heading); got != hex.EncodeToString(block.want) {
			t.Errorf("%s: the spec's hex doesn't match the code", block.heading)
		}
	}

	if !strings.Contains(spec, "**Key ID:** `"+key.ID()+"`") {
		t.Error("the spec's key ID doesn't match the code")
	}

	family := templates[Long]
	index := int(siteKey[0]) % len(family)
	wantTemplate := "byte 0 is `0x" + hex.EncodeToString(siteKey[:1]) + "` = " + strconv.Itoa(int(siteKey[0])) +
		", and " + strconv.Itoa(int(siteKey[0])) + " mod " + strconv.Itoa(len(family)) + " = " + strconv.Itoa(index)
	if !strings.Contains(spec, wantTemplate) || !strings.Contains(spec, "`"+family[index]+"`.") {
		t.Error("the spec's template selection doesn't match the code")
	}

	rows := regexp.MustCompile("(?m)^\\| (\\d+) \\| `(.)` \\| (\\d+) \\| (\\d+) mod (\\d+) = (\\d+) \\| `(.)` \\|$").FindAllStringSubmatch(spec, -1)
	template := family[index]
	if len(rows) != len(template) {
		t.Fatalf("spec's character table has %d rows, the template has %d positions", len(rows), len(template))
	}
	seen := make([]bool, len(template))
	for _, r := range rows {
		i, err := strconv.Atoi(r[1])
		if err != nil || i < 0 || i >= len(template) || seen[i] {
			t.Errorf("spec's character table has a missing, repeated or out-of-range row %s", r[1])
			continue
		}
		seen[i] = true
		class := characterClasses[template[i]]
		b := int(siteKey[i+1])
		want := []string{string(template[i]), strconv.Itoa(b), strconv.Itoa(b), strconv.Itoa(len(class)), strconv.Itoa(b % len(class)), string(class[b%len(class)])}
		if got := r[2:]; strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("character %d: the spec's row doesn't match the code", i)
		}
	}

	password1, err := key.Password(site, Options{Style: Long})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spec, "**Result:** `"+password1+"`") {
		t.Error("the spec's result doesn't match the code")
	}

	derived, err := key.Key(site, "", KeyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(spec, "the 512-bit key is `"+base64.StdEncoding.EncodeToString(derived)+"`") {
		t.Error("the spec's derived-key example doesn't match the code")
	}
}

// hexBlockAfter returns the hex in the first fenced block after heading:
// the first token of each line, concatenated.
func hexBlockAfter(t *testing.T, spec, heading string) string {
	t.Helper()
	start := strings.Index(spec, heading)
	if start < 0 {
		t.Fatalf("spec has no %s", heading)
	}
	rest := spec[start:]
	open := strings.Index(rest, "```\n")
	if open < 0 {
		t.Fatalf("no code block after %s", heading)
	}
	body := rest[open+4:]
	end := strings.Index(body, "```")
	if end < 0 {
		t.Fatalf("code block after %s isn't closed", heading)
	}
	var out strings.Builder
	for _, line := range strings.Split(body[:end], "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			out.WriteString(fields[0])
		}
	}
	return out.String()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
