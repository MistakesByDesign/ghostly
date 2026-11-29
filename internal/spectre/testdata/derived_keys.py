#!/usr/bin/env python3
# Copyright (C) 2026 The ghostly authors.
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Generates derived_keys.json, the acceptance test for derived keys.
# Upstream's spectre_tests.xml has no derived-key cases, so these come from
# the same libsodium function the C reference calls (spectre_kdf_blake2b in
# c/spectre-util.c): crypto_generichash_blake2b_salt_personal with an empty
# message, the 32-byte site key as key, and all-zero salt and personal.
#
#   python3 -I derived_keys.py > derived_keys.json   (needs libsodium)

import base64
import ctypes
import ctypes.util
import hashlib
import hmac
import json
import struct

sodium = ctypes.CDLL(ctypes.util.find_library("sodium") or "libsodium.so.23")
assert sodium.sodium_init() >= 0

USER, PASSWORD = "Robert Lee Mitchell", "banana colored duckling"
SCOPE = b"com.lyndir.masterpassword"  # derived keys use the password scope


def name(s):
    b = s.encode()
    return struct.pack(">I", len(b)) + b


user_key = hashlib.scrypt(PASSWORD.encode(), salt=SCOPE + name(USER), n=32768, r=8, p=2, dklen=64, maxmem=64 << 20)


def derived_key(site, counter, label, bits):
    salt = SCOPE + name(site) + struct.pack(">I", counter) + (name(label) if label else b"")
    site_key = hmac.new(user_key, salt, hashlib.sha256).digest()
    out = ctypes.create_string_buffer(bits // 8)
    rc = sodium.crypto_generichash_blake2b_salt_personal(
        out, ctypes.c_size_t(bits // 8), None, ctypes.c_ulonglong(0),
        site_key, ctypes.c_size_t(len(site_key)), bytes(16), bytes(16))
    assert rc == 0
    return out.raw


cases = [
    ("spectre.app", 1, "", 512),
    ("spectre.app", 1, "", 256),
    ("spectre.app", 1, "", 128),
    ("spectre.app", 1, "", 136),
    ("spectre.app", 2, "", 256),
    ("spectre.app", 4294967294, "", 256),
    ("⛄", 1, "", 256),
    ("spectre.app", 1, "ssh", 256),
    ("spectre.app", 1, "⛄", 256),
    ("spectre.app", 1, "", 504),
    ("spectre.app", 3, "ssh", 256),
]
print(json.dumps({
    "userName": USER,
    "primaryPassword": PASSWORD,
    "cases": [
        {"site": s, "counter": c, "label": l, "bits": b, "base64": base64.b64encode(derived_key(s, c, l, b)).decode()}
        for s, c, l, b in cases
    ],
}, ensure_ascii=False, indent=2))
