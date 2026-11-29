// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/scrypt"
)

// scrypt cost parameters, identical in every algorithm version. They cost
// about 32 MiB of memory per user key, by design.
const (
	scryptN      = 32768
	scryptR      = 8
	scryptP      = 2
	userKeyBytes = 64
)

// UserKey is the secret key derived from a user name and primary password.
// Every result for that user derives from it.
//
// The zero UserKey holds no key and refuses to derive.
type UserKey struct {
	// The key material lives behind a pointer: fmt can't call Format on an
	// unexported UserKey field and prints it by reflection, which for a
	// pointer shows only an address.
	secret *userKeySecret
}

type userKeySecret struct {
	version Version
	key     [userKeyBytes]byte
}

// NewUserKey derives the user key for userName and primaryPassword under
// algorithm version v.
func NewUserKey(userName, primaryPassword string, v Version) (*UserKey, error) {
	if v != V3 {
		return nil, ErrNotImplemented
	}
	if userName == "" || primaryPassword == "" {
		return nil, ErrEmptyInput
	}

	salt := saltBuilder{}
	salt.text(scopePassword)
	salt.name(userName)

	derived, err := scrypt.Key([]byte(primaryPassword), salt.bytes(), scryptN, scryptR, scryptP, userKeyBytes)
	if err != nil {
		return nil, err
	}
	secret := &userKeySecret{version: v}
	copy(secret.key[:], derived)
	clear(derived)
	return &UserKey{secret: secret}, nil
}

// ID returns the key ID: an uppercase hex fingerprint of the user key that
// lets a user spot a mistyped primary password without revealing the key.
// The zero UserKey has an empty ID.
func (k *UserKey) ID() string {
	if k.secret == nil {
		return ""
	}
	sum := sha256.Sum256(k.secret.key[:])
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// Format prints the key as spectre.UserKey(<key ID>) for every verb, so the
// key itself can't reach a log or error message by accident.
func (k UserKey) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprintf(f, "spectre.UserKey(%s)", k.ID())
}
