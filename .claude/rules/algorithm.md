---
paths:
  - "internal/spectre/**"
---

# Spectre algorithm rules

The C reference (`gitlab.com/spectre.app/api`, `c/spectre-algorithm_v0.c` to `_v3.c` and `c/spectre-types.c`) is the spec. The vectors in `testdata/spectre_tests.xml` are the acceptance test. The full specification, with a worked example, is in `docs/algorithm.md`; keep it in step with any change here.

- **Version:** only algorithm v3 is supported (ADR 0006). Don't add v0–v2 code paths or a version parameter.
- **Derivation:** scrypt N=32768, r=8, p=2, 64-byte user key; site key = HMAC-SHA-256 keyed with the full user key. Integers are uint32 big-endian, and strings carry no NUL terminator. The context segment is appended only when the context is non-empty.
- **Length encoding:** every name in a salt (user name, site, question) is prefixed with its length in **bytes**, not characters. The multibyte vectors catch a mistake here.
- **Rendering:** site-key byte 0 selects the template within the style (`% len`), and byte `i+1` selects character `i` within its class (`% len`), indexing by the plain unsigned byte.
- **Derived keys:** BLAKE2b keyed with the site key (password scope, label as context), over an empty message, `bits/8` bytes long, 128–512 bits in steps of 8. Verified against `testdata/derived_keys.json` (generated with libsodium), not the XML.
- **Counters:** valid counters run from 1 to 2³²−2, and 2³²−1 is rejected, matching upstream's current vectors. Upstream's counter-0 one-time codes are deliberately unsupported (ADR 0005). A zero `Options.Counter` means "not set" (counter 1), never a counter value.
- The code structure doesn't have to mirror the C reference. Model it for clarity; a refactor has to keep every vector green.
- Upstream identifiers (`userSecret`, `keyCounter`, `keyContext`, `keyPurpose`) belong only in the vector parser. Everywhere else, use the `GLOSSARY.md` terms.
