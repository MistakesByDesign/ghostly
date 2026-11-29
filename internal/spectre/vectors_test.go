// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre_test

import (
	"encoding/xml"
	"maps"
	"os"
	"strconv"
	"testing"

	"github.com/MistakesByDesign/spectre-go/internal/spectre"
)

// implemented lists the algorithm versions whose vectors must pass. Adding a
// version here is the red step for that version; until then its vectors are
// skipped and counted by TestVectorFile.
var implemented = map[spectre.Version]bool{spectre.V3: true}

// vectorKind classifies a test-vector case.
type vectorKind int

const (
	// derivation cases derive a result from user name, primary password and
	// site. They are the ones this package must pass.
	derivation vectorKind = iota
	// abstract cases only supply defaults for other cases.
	abstract
	// userFile cases round-trip upstream's .mpsites/.mpjson user files.
	// spectre-go stores nothing, so they are out of scope.
	userFile
	// stored cases encrypt a user-chosen password ("Personal" type).
	// spectre-go stores nothing, so they are out of scope.
	stored
)

// vector is one fully resolved case from spectre_tests.xml. Field names
// follow upstream's identifiers; see GLOSSARY.md for ours.
type vector struct {
	id     string
	fields map[string]string
}

func (v vector) kind() vectorKind {
	switch {
	case v.fields["algorithm"] == "-1":
		return abstract
	case v.fields["format"] != "none":
		return userFile
	case v.fields["resultType"] == "Personal":
		return stored
	default:
		return derivation
	}
}

// loadVectors parses spectre_tests.xml and resolves each case's parent
// chain, so that every vector carries all of its fields.
func loadVectors(t *testing.T) []vector {
	t.Helper()

	data, err := os.ReadFile("testdata/spectre_tests.xml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Cases []struct {
			ID     string `xml:"id,attr"`
			Parent string `xml:"parent,attr"`
			Fields []struct {
				XMLName xml.Name
				Value   string `xml:",chardata"`
			} `xml:",any"`
		} `xml:"case"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}

	raw := make(map[string]map[string]string, len(doc.Cases))
	parents := make(map[string]string, len(doc.Cases))
	order := make([]string, 0, len(doc.Cases))
	for _, c := range doc.Cases {
		if _, dup := raw[c.ID]; dup {
			t.Fatalf("duplicate case id %q", c.ID)
		}
		fields := make(map[string]string, len(c.Fields))
		for _, f := range c.Fields {
			fields[f.XMLName.Local] = f.Value
		}
		raw[c.ID] = fields
		parents[c.ID] = c.Parent
		order = append(order, c.ID)
	}

	var resolve func(id string, depth int) map[string]string
	resolve = func(id string, depth int) map[string]string {
		fields, ok := raw[id]
		if !ok {
			t.Fatalf("unknown parent case %q", id)
		}
		if depth > len(raw) {
			t.Fatalf("parent cycle at case %q", id)
		}
		resolved := map[string]string{}
		if p := parents[id]; p != "" {
			maps.Copy(resolved, resolve(p, depth+1))
		}
		maps.Copy(resolved, fields)
		return resolved
	}

	vectors := make([]vector, 0, len(order))
	for _, id := range order {
		vectors = append(vectors, vector{id: id, fields: resolve(id, 0)})
	}
	return vectors
}

// TestVectorFile guards the loader: a parsing or inheritance bug would
// otherwise silently drop or corrupt cases.
func TestVectorFile(t *testing.T) {
	vectors := loadVectors(t)

	counts := map[vectorKind]int{}
	perVersion := map[string]int{}
	for _, v := range vectors {
		counts[v.kind()]++
		if v.kind() == derivation {
			perVersion[v.fields["algorithm"]]++
		}
	}
	want := map[vectorKind]int{derivation: 60, abstract: 1, userFile: 171, stored: 8}
	for k, n := range want {
		if counts[k] != n {
			t.Errorf("kind %d: got %d cases, want %d", k, counts[k], n)
		}
	}
	for _, version := range []string{"0", "1", "2", "3"} {
		if perVersion[version] != 15 {
			t.Errorf("v%s: got %d derivation cases, want 15", version, perVersion[version])
		}
	}

	// v3 overrides only algorithm and result; everything else must come
	// from the default case.
	byID := map[string]vector{}
	for _, v := range vectors {
		byID[v.id] = v
	}
	wantV3 := map[string]string{
		"algorithm":  "3",
		"userName":   "Robert Lee Mitchell",
		"siteName":   "spectre.app",
		"resultType": "Long",
		"keyCounter": "1",
		"keyPurpose": "Authentication",
		"keyID":      "98EEF4D1DF46D849574A82A03C3177056B15DFFCA29BB3899DE4628453675302",
		"result":     "ReqoCenuXonu1?",
	}
	for field, value := range wantV3 {
		if got := byID["v3"].fields[field]; got != value {
			t.Errorf("v3.%s = %q, want %q", field, got, value)
		}
	}

	skipped := 0
	for version, n := range perVersion {
		if v, _ := strconv.Atoi(version); !implemented[spectre.Version(v)] {
			skipped += n
		}
	}
	t.Logf("derivation cases: %d run, %d skipped (version not implemented)", counts[derivation]-skipped, skipped)
}

// TestVectors derives every derivation case through the public API and
// compares the key ID and result with the reference implementation's.
func TestVectors(t *testing.T) {
	for _, v := range loadVectors(t) {
		if v.kind() != derivation {
			continue
		}
		t.Run(v.id, func(t *testing.T) {
			f := v.fields
			n, err := strconv.Atoi(f["algorithm"])
			if err != nil {
				t.Fatalf("algorithm %q: %v", f["algorithm"], err)
			}
			version := spectre.Version(n)
			if !implemented[version] {
				t.Skipf("v%d not implemented", n)
			}

			key, err := spectre.NewUserKey(f["userName"], f["userSecret"], version)
			if err != nil {
				t.Fatalf("NewUserKey: %v", err)
			}
			if got := key.ID(); got != f["keyID"] {
				t.Errorf("key ID = %s, want %s", got, f["keyID"])
			}

			counter, err := strconv.ParseUint(f["keyCounter"], 10, 32)
			if err != nil {
				t.Fatalf("keyCounter %q: %v", f["keyCounter"], err)
			}
			opts := spectre.Options{Counter: uint32(counter), Style: styleFor(t, f["resultType"])}

			var got string
			switch f["keyPurpose"] {
			case "Authentication":
				got, err = key.Password(f["siteName"], opts)
			case "Identification":
				got, err = key.Login(f["siteName"], opts)
			case "Recovery":
				got, err = key.Answer(f["siteName"], f["keyContext"], opts)
			default:
				t.Fatalf("unknown keyPurpose %q", f["keyPurpose"])
			}
			if err != nil {
				t.Fatalf("derive: %v", err)
			}
			if got != f["result"] {
				t.Errorf("result = %q, want %q", got, f["result"])
			}
		})
	}
}

// styleFor maps upstream's resultType names to styles.
func styleFor(t *testing.T, resultType string) spectre.Style {
	t.Helper()
	styles := map[string]spectre.Style{
		"Maximum": spectre.Maximum,
		"Long":    spectre.Long,
		"Medium":  spectre.Medium,
		"Short":   spectre.Short,
		"Basic":   spectre.Basic,
		"PIN":     spectre.PIN,
		"Name":    spectre.Name,
		"Phrase":  spectre.Phrase,
	}
	s, ok := styles[resultType]
	if !ok {
		t.Fatalf("unknown resultType %q", resultType)
	}
	return s
}
