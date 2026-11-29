// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import "golang.org/x/crypto/blake2b"

// Derived key sizes, in bits, as the reference allows them.
const (
	minKeyBits     = 128
	maxKeyBits     = 512
	defaultKeyBits = maxKeyBits
)

// KeyOptions adjust a key derivation. The zero value selects counter 1 and
// a 512-bit key.
type KeyOptions struct {
	// Counter replaces a site's key when incremented, as for passwords.
	Counter uint32
	// Bits is the key size: 128 to 512, in multiples of 8. Zero means 512.
	Bits int
}

// Key derives a raw cryptographic key for site. With an empty label it is
// the key any Spectre v3 client derives for the site (result type "key");
// each non-empty label yields a separate, unrelated key.
//
// The key is BLAKE2b keyed with the site key, over an empty message, with
// an output length of Bits/8 bytes. That is what the reference's
// crypto_generichash_blake2b_salt_personal call computes with its all-zero
// salt and personalisation. Different sizes are unrelated keys, not
// prefixes of one another, because BLAKE2b's output length is an input to
// the hash.
func (k *UserKey) Key(site, label string, o KeyOptions) ([]byte, error) {
	bits := o.Bits
	if bits == 0 {
		bits = defaultKeyBits
	}
	if bits < minKeyBits || bits > maxKeyBits || bits%8 != 0 {
		return nil, ErrKeySize
	}
	siteKey, err := k.siteKey(scopePassword, site, o.Counter, label)
	if err != nil {
		return nil, err
	}
	defer clear(siteKey[:])

	h, err := blake2b.New(bits/8, siteKey[:])
	if err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}
