// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/MistakesByDesign/spectre-go/internal/spectre"
)

// The default test-vector user. Expected results below are the vectors'.
const (
	testUserName = "Robert Lee Mitchell"
	testPassword = "banana colored duckling"
	testSite     = "spectre.app"
)

var testKey = sync.OnceValues(func() (*spectre.UserKey, error) {
	return spectre.NewUserKey(testUserName, testPassword, spectre.V3)
})

func mustTestKey(t *testing.T) *spectre.UserKey {
	t.Helper()
	key, err := testKey()
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// ADR 0004: the zero Options select the strongest password style, and the
// pronounceable defaults for logins and answers.
func TestDefaults(t *testing.T) {
	key := mustTestKey(t)
	tests := []struct {
		name   string
		derive func() (string, error)
		want   string // vector
	}{
		{"password is maximum", func() (string, error) { return key.Password(testSite, spectre.Options{}) }, "FB22U#U*LPFWlWxaxK2."},              // v3_type_maximum
		{"login is name", func() (string, error) { return key.Login(testSite, spectre.Options{}) }, "wesruqori"},                                  // v3_loginName
		{"answer is phrase", func() (string, error) { return key.Answer(testSite, "", spectre.Options{}) }, "zowp quy roxzuyu qim"},               // v3_securityAnswer
		{"counter zero is one", func() (string, error) { return key.Password(testSite, spectre.Options{Style: spectre.Long}) }, "ReqoCenuXonu1?"}, // v3
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.derive()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewUserKeyRejectsEmptyInput(t *testing.T) {
	for _, tt := range []struct{ name, userName, password string }{
		{"empty user name", "", testPassword},
		{"empty primary password", testUserName, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := spectre.NewUserKey(tt.userName, tt.password, spectre.V3); err == nil {
				t.Error("got nil error")
			}
		})
	}
}

func TestDeriveRejectsInvalidInput(t *testing.T) {
	key := mustTestKey(t)
	if _, err := key.Password("", spectre.Options{}); err == nil {
		t.Error("empty site: got nil error")
	}
	// 2³²−1 is reserved upstream; 2³²−2 is the highest valid counter.
	if _, err := key.Password(testSite, spectre.Options{Counter: math.MaxUint32}); !errors.Is(err, spectre.ErrCounter) {
		t.Errorf("counter 2³²−1: got %v, want ErrCounter", err)
	}
	if _, err := key.Password(testSite, spectre.Options{Style: spectre.Style(99)}); err == nil {
		t.Error("unknown style: got nil error")
	}
}

// Formatting a key, however it reaches a log or error, shows only its ID.
func TestUserKeyFormattingHidesKey(t *testing.T) {
	key := mustTestKey(t)
	want := "spectre.UserKey(" + key.ID() + ")"
	// Failure messages name the verb only: printing the output would leak
	// the key bytes this test guards.
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%x", "%q"} {
		if got := fmt.Sprintf(verb, key); !strings.Contains(got, want) || len(got) > len(want)+2 {
			t.Errorf("Sprintf(%s, key) shows more than the key ID", verb)
		}
		if got := fmt.Sprintf(verb, *key); !strings.Contains(got, want) || len(got) > len(want)+2 {
			t.Errorf("Sprintf(%s, *key) shows more than the key ID", verb)
		}
	}

	// fmt can't call Format on an unexported field and prints it by
	// reflection instead, so the key bytes must not live in the struct.
	type holder struct{ k spectre.UserKey }
	if got := fmt.Sprintf("%+v", holder{*key}); strings.Contains(got, "[") {
		t.Error("a struct holding a UserKey, formatted with plus-v, exposes key bytes")
	}
}

func TestZeroUserKeyRefusesToDerive(t *testing.T) {
	var key spectre.UserKey
	if _, err := key.Password(testSite, spectre.Options{}); !errors.Is(err, spectre.ErrNoKey) {
		t.Errorf("got %v, want ErrNoKey", err)
	}
}
