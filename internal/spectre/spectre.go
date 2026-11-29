// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import "errors"

// Version is a Spectre algorithm version. Each version fixes how names are
// encoded into salts; older versions exist only to reproduce results created
// with them.
type Version int

// Algorithm versions.
const (
	V0 Version = iota
	V1
	V2
	V3

	// Latest is the current algorithm version.
	Latest = V3
)

// Style is the shape of a derived result. The zero value selects the default
// style for the kind of result: Maximum for passwords, Name for logins and
// Phrase for answers.
type Style int

// Styles.
const (
	styleDefault Style = iota
	Maximum
	Long
	Medium
	Short
	Basic
	PIN
	Name
	Phrase
)

// Options adjust a derivation. The zero value selects the defaults: counter 1
// and the default style for the kind of result.
type Options struct {
	// Counter replaces a site's result when incremented. Zero means 1.
	Counter uint32
	Style   Style
}

// ErrNotImplemented is returned while derivation is being built.
var ErrNotImplemented = errors.New("spectre: not implemented")

// UserKey is the secret key derived from a user name and primary password.
// Every result for that user derives from it.
type UserKey struct{}

// NewUserKey derives the user key for userName and primaryPassword under
// algorithm version v.
func NewUserKey(userName, primaryPassword string, v Version) (*UserKey, error) { //nolint:revive // stub; parameters are used once derivation lands
	return nil, ErrNotImplemented
}

// ID returns the key ID: an uppercase hex fingerprint of the user key that
// lets a user spot a mistyped primary password without revealing the key.
func (k *UserKey) ID() string {
	return ""
}

// Password derives the password for site.
func (k *UserKey) Password(site string, o Options) (string, error) { //nolint:revive // stub; parameters are used once derivation lands
	return "", ErrNotImplemented
}

// Login derives a login name for site.
func (k *UserKey) Login(site string, o Options) (string, error) { //nolint:revive // stub; parameters are used once derivation lands
	return "", ErrNotImplemented
}

// Answer derives the answer to question for site. An empty question yields
// the site's general answer.
func (k *UserKey) Answer(site, question string, o Options) (string, error) { //nolint:revive // stub; parameters are used once derivation lands
	return "", ErrNotImplemented
}
