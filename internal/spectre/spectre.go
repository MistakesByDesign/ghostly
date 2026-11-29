// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import "errors"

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
	// Counter replaces a site's result when incremented. Valid counters
	// are 1 to 4294967294. Zero means "not set" and selects 1; upstream's
	// counter-0 one-time codes are not supported (ADR 0005).
	Counter uint32
	Style   Style
}

// Errors. None of them carry user input, so they are safe to log.
var (
	// ErrNoKey is returned when deriving from a UserKey that wasn't made by
	// NewUserKey.
	ErrNoKey = errors.New("spectre: user key not initialized; use NewUserKey")
	// ErrEmptyInput is returned when a user name, primary password or site
	// is empty.
	ErrEmptyInput = errors.New("spectre: user name, primary password and site must not be empty")
	// ErrCounter is returned for counter 2³²−1, which upstream reserves.
	ErrCounter = errors.New("spectre: counter must be at most 4294967294")
	// ErrKeySize is returned for a key size outside 128 to 512 bits, or not
	// a multiple of 8.
	ErrKeySize = errors.New("spectre: key size must be 128 to 512 bits, in multiples of 8")
	// ErrStyle is returned for a Style value that is not one of the defined
	// styles.
	ErrStyle = errors.New("spectre: unknown style")
)
