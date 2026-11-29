// Copyright (C) 2026 The spectre-go authors.
// SPDX-License-Identifier: GPL-3.0-or-later

package spectre

// Templates and character classes, copied verbatim from the reference's
// spectre_type_templates and spectre_class_characters (c/spectre-types.c).
// The order of templates within a style is significant: the site key indexes
// into it.

var templates = map[Style][]string{
	Maximum: {"anoxxxxxxxxxxxxxxxxx", "axxxxxxxxxxxxxxxxxno"},
	Long: {
		"CvcvnoCvcvCvcv", "CvcvCvcvnoCvcv", "CvcvCvcvCvcvno",
		"CvccnoCvcvCvcv", "CvccCvcvnoCvcv", "CvccCvcvCvcvno",
		"CvcvnoCvccCvcv", "CvcvCvccnoCvcv", "CvcvCvccCvcvno",
		"CvcvnoCvcvCvcc", "CvcvCvcvnoCvcc", "CvcvCvcvCvccno",
		"CvccnoCvccCvcv", "CvccCvccnoCvcv", "CvccCvccCvcvno",
		"CvcvnoCvccCvcc", "CvcvCvccnoCvcc", "CvcvCvccCvccno",
		"CvccnoCvcvCvcc", "CvccCvcvnoCvcc", "CvccCvcvCvccno",
	},
	Medium: {"CvcnoCvc", "CvcCvcno"},
	Short:  {"Cvcn"},
	Basic:  {"aaanaaan", "aannaaan", "aaannaaa"},
	PIN:    {"nnnn"},
	Name:   {"cvccvcvcv"},
	Phrase: {"cvcc cvc cvccvcv cvc", "cvc cvccvcvcv cvcv", "cv cvccv cvc cvcvccv"},
}

var characterClasses = map[byte]string{
	'V': "AEIOU",
	'C': "BCDFGHJKLMNPQRSTVWXYZ",
	'v': "aeiou",
	'c': "bcdfghjklmnpqrstvwxyz",
	'A': "AEIOUBCDFGHJKLMNPQRSTVWXYZ",
	'a': "AEIOUaeiouBCDFGHJKLMNPQRSTVWXYZbcdfghjklmnpqrstvwxyz",
	'n': "0123456789",
	'o': "@&%?,=[]_:-+*$#!'^~;()/.",
	'x': "AEIOUaeiouBCDFGHJKLMNPQRSTVWXYZbcdfghjklmnpqrstvwxyz0123456789!@#$%^&*()",
	' ': " ",
}

// render turns a site key into a result of the given style: the first byte
// selects the template, and each following byte selects one character of
// its class.
func render(siteKey [32]byte, style Style) string {
	family := templates[style]
	template := family[int(siteKey[0])%len(family)]

	out := make([]byte, len(template))
	for i := range len(template) {
		class := characterClasses[template[i]]
		out[i] = class[int(siteKey[i+1])%len(class)]
	}
	return string(out)
}
