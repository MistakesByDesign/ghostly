# The Spectre algorithm, version 3

This is ghostly's description of the algorithm it implements, written for this repository. It covers v3, the only version ghostly supports ([ADR 0006](adr/0006-v3-only.md)). Terms follow [GLOSSARY.md](../GLOSSARY.md).

If this document and the [sources](#sources) ever disagree, the official test vectors win, and the C reference breaks a tie.

## The idea

A password manager usually keeps state, an encrypted vault, and you depend on it. If the vault is lost, unavailable or stolen, so are your passwords. Spectre keeps no state. Each result is a pure function of things you can supply from memory:

```
(user name, primary password)           → user key
(user key, site, counter, kind, question) → site key → result
```

The same inputs give the same result on any machine, in any client, forever. Nothing is stored, so there's nothing to sync, back up or steal.

## Inputs and outputs

| Input | Notes |
|---|---|
| User name | Any non-empty UTF-8 string. It salts the user key. |
| Primary password | Any non-empty UTF-8 string. The only secret. |
| Site | Any non-empty UTF-8 string, conventionally the site's domain. |
| Counter | 1 to 4294967294. Increment it to replace a site's result. |
| Kind | A password, a login (name) or an answer (to a security question). |
| Question | Optional, answers only. Each question gets its own answer. |
| Style | Which family of templates shapes the result (see [Styles](#styles)). |

## Encoding conventions

Every salt is built by concatenating fields:

- **Strings** are their UTF-8 bytes, with no terminator.
- **Integers** are 32-bit unsigned, big-endian.
- **Names** (the user name, site and question) are prefixed with their length **in bytes**, as a 32-bit integer. For `⛄` that is 3, not 1.

Each kind of result has a **scope**, a fixed string that keeps the salts apart:

| Kind | Scope |
|---|---|
| Password, and the user key itself | `com.lyndir.masterpassword` |
| Login | `com.lyndir.masterpassword.login` |
| Answer | `com.lyndir.masterpassword.answer` |

The scopes keep the project's original name. Changing them would change every result.

## Step 1: user key

```
salt     = scope(password) ‖ len(user name) ‖ user name
user key = scrypt(primary password, salt, N = 32768, r = 8, p = 2, length = 64 bytes)
key ID   = SHA-256(user key), as uppercase hex
```

scrypt with these parameters uses 128 · N · r = 32 MiB of memory. This is the deliberately slow, memory-hard step that makes guessing a primary password expensive.

The key ID lets a person recognise their key without exposing it. ghostly shows its first 8 hex digits.

## Step 2: site key

```
salt     = scope(kind) ‖ len(site) ‖ site ‖ counter [‖ len(question) ‖ question]
site key = HMAC-SHA-256(key = user key (all 64 bytes), message = salt)   → 32 bytes
```

The question segment is appended **only when the question is non-empty**. An empty question and no question give the same result.

## Step 3: render the result

A **style** is a list of templates, and a **template** is a string of character classes. Rendering uses the site key bytes as indices:

```
template = templates(style)[site key[0] mod count]
result[i] = characters(template[i])[site key[i + 1] mod size]    for each position i
```

The bytes are read as unsigned (0–255). The order of templates within a style, and of characters within a class, is part of the algorithm.

### Character classes

| Class | Characters | Size |
|---|---|---|
| `V` | `AEIOU` | 5 |
| `C` | `BCDFGHJKLMNPQRSTVWXYZ` | 21 |
| `v` | `aeiou` | 5 |
| `c` | `bcdfghjklmnpqrstvwxyz` | 21 |
| `A` | `AEIOUBCDFGHJKLMNPQRSTVWXYZ` | 26 |
| `a` | `AEIOUaeiouBCDFGHJKLMNPQRSTVWXYZbcdfghjklmnpqrstvwxyz` | 52 |
| `n` | `0123456789` | 10 |
| `o` | ``@&%?,=[]_:-+*$#!'^~;()/.`` | 24 |
| `x` | `AEIOUaeiouBCDFGHJKLMNPQRSTVWXYZbcdfghjklmnpqrstvwxyz0123456789!@#$%^&*()` | 72 |
| ` ` | a space | 1 |

### Styles

| Style | Templates | Example template | ghostly default for |
|---|---|---|---|
| `maximum` | 2 | `anoxxxxxxxxxxxxxxxxx` | passwords |
| `long` | 21 | `CvcvnoCvcvCvcv` | |
| `medium` | 2 | `CvcnoCvc` | |
| `short` | 1 | `Cvcn` | |
| `basic` | 3 | `aaanaaan` | |
| `pin` | 1 | `nnnn` | |
| `name` | 1 | `cvccvcvcv` | logins |
| `phrase` | 3 | `cvcc cvc cvccvcv cvc` | answers |

The complete lists, in order, are in [`internal/spectre/templates.go`](../internal/spectre/templates.go), which copies them verbatim from the C reference. Other clients default passwords to `long`. ghostly defaults to `maximum` ([ADR 0004](adr/0004-secure-defaults.md)).

### Derived keys

The "key" result type turns the site key into a cryptographic key instead of text. It uses the password scope, and an optional **label** goes where the question goes (ghostly's term; other clients call it the key context).

```
site key = HMAC-SHA-256(user key, scope(password) ‖ len(site) ‖ site ‖ counter [‖ len(label) ‖ label])
key      = BLAKE2b(key = site key, message = empty, output length = bits / 8)
```

- **Size:** `bits` is 128 to 512, in multiples of 8. The reference defaults to 512.
- **Unrelated sizes:** BLAKE2b's output length is part of its parameters, so a 256-bit key isn't the first half of the 512-bit one.
- **Reference call:** libsodium's `crypto_generichash_blake2b_salt_personal`, with an all-zero salt and personalisation, which is identical to plain keyed BLAKE2b.
- **Display:** other clients show the key base64-encoded, and ghostly writes raw bytes unless asked for base64 ([ADR 0010](adr/0010-derived-keys.md)).

For the default vector user, site `spectre.app` and counter 1, the 512-bit key is `dRfNWzXVsv3Hp/pIKaQAcBC1kYAhmvnKGpg3W7JuqwINWXz5aXwSomlujq5QBjcKD+iixpguWwkmWeWKIWgzmg==` (base64). Upstream ships no vectors for derived keys, so ghostly's come from libsodium itself: see `internal/spectre/testdata/derived_keys.py`.

## Worked example

These are the vectors' default inputs (test case `v3`), so every value here is public and checkable. The intermediate values were computed by a model written independently of ghostly's code, and they reproduce the vector's key ID and result.

| Input | Value |
|---|---|
| User name | `Robert Lee Mitchell` |
| Primary password | `banana colored duckling` |
| Site | `spectre.app` |
| Counter | 1 |
| Kind, style | password, `long` |

**User-key salt** (48 bytes) is the scope, then length 19, then the user name:

```
636f6d2e6c796e6469722e6d617374657270617373776f7264   "com.lyndir.masterpassword"
00000013                                             19
526f62657274204c6565204d69746368656c6c               "Robert Lee Mitchell"
```

**User key** (64 bytes):

```
184c2ace25bb71817acaa4864b719315b159113234b2a2bf5690e87d67ac2afb
c3480f6dc2671ccee6f0c085e6e24020c3a6aff2367bd9f23ac2cd68a84a5fc2
```

**Key ID:** `98EEF4D1DF46D849574A82A03C3177056B15DFFCA29BB3899DE4628453675302` (ghostly shows `98EEF4D1`).

**Site-key salt** (44 bytes) is the scope, then length 11, then the site, then counter 1:

```
636f6d2e6c796e6469722e6d617374657270617373776f7264   "com.lyndir.masterpassword"
0000000b                                             11
737065637472652e617070                               "spectre.app"
00000001                                             1
```

**Site key** (32 bytes):

```
e90de236c69488dc45125d9d636f1b799579e9025fe16ce9987a344685c4b9e5
```

**Template:** byte 0 is `0xe9` = 233, and 233 mod 21 = 2, so it's the third `long` template, `CvcvCvcvCvcvno`.

**Characters**, from bytes 1–14:

| i | Class | Byte | Index | Character |
|---|---|---|---|---|
| 0 | `C` | 13 | 13 mod 21 = 13 | `R` |
| 1 | `v` | 226 | 226 mod 5 = 1 | `e` |
| 2 | `c` | 54 | 54 mod 21 = 12 | `q` |
| 3 | `v` | 198 | 198 mod 5 = 3 | `o` |
| 4 | `C` | 148 | 148 mod 21 = 1 | `C` |
| 5 | `v` | 136 | 136 mod 5 = 1 | `e` |
| 6 | `c` | 220 | 220 mod 21 = 10 | `n` |
| 7 | `v` | 69 | 69 mod 5 = 4 | `u` |
| 8 | `C` | 18 | 18 mod 21 = 18 | `X` |
| 9 | `v` | 93 | 93 mod 5 = 3 | `o` |
| 10 | `c` | 157 | 157 mod 21 = 10 | `n` |
| 11 | `v` | 99 | 99 mod 5 = 4 | `u` |
| 12 | `n` | 111 | 111 mod 10 = 1 | `1` |
| 13 | `o` | 27 | 27 mod 24 = 3 | `?` |

**Result:** `ReqoCenuXonu1?`, the vector's expected password.

## Where ghostly differs from other clients

Only in what it offers. Every result it produces is byte-for-byte what any v3 client gives for the same inputs.

- **v3 only.** Versions 0–2, which encode name lengths differently, aren't supported ([ADR 0006](adr/0006-v3-only.md)).
- **Stronger default style** for passwords: `maximum`, not `long` ([ADR 0004](adr/0004-secure-defaults.md)).
- **No one-time codes.** Upstream treats counter 0 as a five-minute time window; ghostly's counters start at 1 ([ADR 0005](adr/0005-no-one-time-codes.md)).
- **No stored state.** Upstream's user files and stored ("personal") passwords are out of scope.

## Sources

| Source | Licence | Role |
|---|---|---|
| Derived-key vectors, [`internal/spectre/testdata/derived_keys.json`](../internal/spectre/testdata/), generated by `derived_keys.py` with libsodium | GPL-3.0-or-later (ours) | The acceptance test for derived keys, which upstream lacks |
| C reference, [`gitlab.com/spectre.app/api`](https://gitlab.com/spectre.app/api) at commit `a508df65729c1912fd1cba563056ae6176297b15` (2026-11-15): `c/spectre-algorithm_v3.c`, `_v2.c`, `_v1.c` and `c/spectre-types.c` | GPL-3.0-or-later | Tie-breaker for exact behaviour |
| Test vectors, [`internal/spectre/testdata/spectre_tests.xml`](../internal/spectre/testdata/) (provenance in its README) | GPL-3.0-or-later | The acceptance test |
| [*Master Password: an algorithm for freedom*](https://spectre.app/spectre-algorithm.pdf), Maarten Billemont, 2018, 8 pages. [Archived copy](https://web.archive.org/web/20261129170233/https://spectre.app/spectre-algorithm.pdf), SHA-256 `e191dfd3d770e7eca9a3169f6e35361a283af08a732651dd0f52002b5789a2b9` | © 2010–2018 Maarten Billemont, all rights reserved; linked, not copied | The author's own explanation |
| [Blog post on the algorithm](https://spectre.app/blog/2018-01-06-algorithm/) | © Maarten Billemont | Background |

The PDF's SHA-256 identifies the exact document that was read. The archived copy was checked against it on 2026-11-29.
