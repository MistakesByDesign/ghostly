// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import "encoding/binary"

// Scopes keep the salts for each kind of result apart. They are upstream's
// historical identifiers and must not change.
const (
	scopePassword = "com.lyndir.masterpassword" //nolint:gosec // a public salt scope, not a credential
	scopeLogin    = "com.lyndir.masterpassword.login"
	scopeAnswer   = "com.lyndir.masterpassword.answer"
)

// saltBuilder assembles a salt the way the reference does: strings are
// appended without a terminator, integers as 32-bit big-endian.
type saltBuilder struct {
	buf []byte
}

// text appends s as-is.
func (b *saltBuilder) text(s string) {
	b.buf = append(b.buf, s...)
}

// number appends n as a 32-bit big-endian integer.
func (b *saltBuilder) number(n uint32) {
	b.buf = binary.BigEndian.AppendUint32(b.buf, n)
}

// name appends s prefixed with its length in bytes.
func (b *saltBuilder) name(s string) {
	b.number(uint32(len(s))) //nolint:gosec // names are far below 4 GiB
	b.text(s)
}

func (b *saltBuilder) bytes() []byte {
	return b.buf
}
