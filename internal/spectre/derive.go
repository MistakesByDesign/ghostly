// Copyright (C) 2026 The ghostly authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

import (
	"crypto/hmac"
	"crypto/sha256"
	"math"
)

// Password derives the password for site.
func (k *UserKey) Password(site string, o Options) (string, error) {
	return k.derive(scopePassword, site, "", o, Maximum)
}

// Login derives a login name for site.
func (k *UserKey) Login(site string, o Options) (string, error) {
	return k.derive(scopeLogin, site, "", o, Name)
}

// Answer derives the answer to question for site. An empty question yields
// the site's general answer.
func (k *UserKey) Answer(site, question string, o Options) (string, error) {
	return k.derive(scopeAnswer, site, question, o, Phrase)
}

// derive computes the site key for scope, site, counter and question, and
// renders it in the requested style, or in defaultStyle if none was given.
func (k *UserKey) derive(scope, site, question string, o Options, defaultStyle Style) (string, error) {
	style := o.Style
	if style == styleDefault {
		style = defaultStyle
	}
	if _, ok := templates[style]; !ok {
		return "", ErrStyle
	}
	siteKey, err := k.siteKey(scope, site, o.Counter, question)
	if err != nil {
		return "", err
	}
	defer clear(siteKey[:])
	return render(siteKey, style), nil
}

// siteKey computes HMAC-SHA-256(user key, scope ‖ len(site) ‖ site ‖
// counter [‖ len(context) ‖ context]). A zero counter means 1, and the
// context segment is added only when context is non-empty.
func (k *UserKey) siteKey(scope, site string, counter uint32, context string) ([32]byte, error) {
	var siteKey [32]byte
	if k.secret == nil {
		return siteKey, ErrNoKey
	}
	if site == "" {
		return siteKey, ErrEmptyInput
	}
	switch counter {
	case 0:
		counter = 1
	case math.MaxUint32:
		return siteKey, ErrCounter
	}

	salt := saltBuilder{}
	salt.text(scope)
	salt.name(site)
	salt.number(counter)
	if context != "" {
		salt.name(context)
	}

	mac := hmac.New(sha256.New, k.secret.key[:])
	mac.Write(salt.bytes())
	mac.Sum(siteKey[:0])
	return siteKey, nil
}
