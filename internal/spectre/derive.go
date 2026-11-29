// Copyright (C) 2026 The spectre-go authors.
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
	if k.secret == nil {
		return "", ErrNoKey
	}
	if site == "" {
		return "", ErrEmptyInput
	}
	counter := o.Counter
	switch counter {
	case 0:
		counter = 1
	case math.MaxUint32:
		return "", ErrCounter
	}
	style := o.Style
	if style == styleDefault {
		style = defaultStyle
	}
	if _, ok := templates[style]; !ok {
		return "", ErrStyle
	}

	salt := saltBuilder{}
	salt.text(scope)
	salt.name(site)
	salt.number(counter)
	if question != "" {
		salt.name(question)
	}

	mac := hmac.New(sha256.New, k.secret.key[:])
	mac.Write(salt.bytes())
	var siteKey [32]byte
	mac.Sum(siteKey[:0])

	return render(siteKey, style), nil
}
