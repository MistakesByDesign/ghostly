// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre_test

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/MistakesByDesign/ghostly/internal/spectre"
)

// TestDerivedKeys checks every case in derived_keys.json, which
// derived_keys.py generates with libsodium, the library the C reference
// calls. Upstream ships no derived-key vectors.
func TestDerivedKeys(t *testing.T) {
	data, err := os.ReadFile("testdata/derived_keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		UserName        string `json:"userName"`
		PrimaryPassword string `json:"primaryPassword"`
		Cases           []struct {
			Site    string `json:"site"`
			Counter uint32 `json:"counter"`
			Label   string `json:"label"`
			Bits    int    `json:"bits"`
			Base64  string `json:"base64"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Cases) != 11 {
		t.Fatalf("got %d cases, want 11", len(file.Cases))
	}
	key, err := spectre.NewUserKey(file.UserName, file.PrimaryPassword)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range file.Cases {
		t.Run(fmt.Sprintf("%s/%d/%q/%d", c.Site, c.Counter, c.Label, c.Bits), func(t *testing.T) {
			got, err := key.Key(c.Site, c.Label, spectre.KeyOptions{Counter: c.Counter, Bits: c.Bits})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != c.Bits/8 {
				t.Fatalf("got %d bytes, want %d", len(got), c.Bits/8)
			}
			// Compare encodings only: the expected values are public test
			// data, but report the mismatch without echoing key material.
			if base64.StdEncoding.EncodeToString(got) != c.Base64 {
				t.Error("derived key differs from the libsodium reference")
			}
		})
	}
}

// ADR 0004: the zero KeyOptions give the strongest key, 512 bits.
func TestDerivedKeyDefaults(t *testing.T) {
	key := mustTestKey(t)
	def, err := key.Key(testSite, "", spectre.KeyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	explicit, err := key.Key(testSite, "", spectre.KeyOptions{Counter: 1, Bits: 512})
	if err != nil {
		t.Fatal(err)
	}
	if len(def) != 64 || string(def) != string(explicit) {
		t.Error("zero KeyOptions should mean counter 1 and 512 bits")
	}
}

func TestDerivedKeyRejectsInvalidInput(t *testing.T) {
	key := mustTestKey(t)
	for _, bits := range []int{-8, 8, 120, 130, 520, 1024} {
		if _, err := key.Key(testSite, "", spectre.KeyOptions{Bits: bits}); !errors.Is(err, spectre.ErrKeySize) {
			t.Errorf("bits %d: got %v, want ErrKeySize", bits, err)
		}
	}
	if _, err := key.Key("", "", spectre.KeyOptions{}); !errors.Is(err, spectre.ErrEmptyInput) {
		t.Errorf("empty site: got %v, want ErrEmptyInput", err)
	}
	if _, err := key.Key(testSite, "", spectre.KeyOptions{Counter: math.MaxUint32}); !errors.Is(err, spectre.ErrCounter) {
		t.Errorf("counter 2³²−1: got %v, want ErrCounter", err)
	}
	var zero spectre.UserKey
	if _, err := zero.Key(testSite, "", spectre.KeyOptions{}); !errors.Is(err, spectre.ErrNoKey) {
		t.Errorf("zero UserKey: got %v, want ErrNoKey", err)
	}
}
