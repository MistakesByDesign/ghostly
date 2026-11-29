---
paths:
  - "internal/spectre/**"
---

# Spectre algorithm rules

The C reference (`gitlab.com/spectre.app/api`, `c/spectre-algorithm_v0.c` to `_v3.c` and `c/spectre-types.c`) is the spec. The vectors in `testdata/spectre_tests.xml` are the acceptance test. Background is in `docs/research/go-cli-project-conventions.md` §5.

- **Shared by all versions:** scrypt N=32768, r=8, p=2, 64-byte user key; site key = HMAC-SHA-256 keyed with the full user key. Integers are uint32 big-endian, and strings carry no NUL terminator. The context segment is appended only when the context is non-empty.
- **Length encoding** of a name in a salt:
  - v0 and v1: UTF-8 character counts for everything.
  - v2: byte length for the site name and context; the user name is still a character count.
  - v3: byte length for everything.
- **v0 seed quirk:** each site-key byte `b` becomes a 16-bit seed, `b<<8` when `b < 0x80`, else `(b<<8)|0xFF`. That's the C reference's signed char, sign-extended and then byte-swapped. Template and character indices use `seed % len`. Implement it as a named function with a comment; v1+ indexes by the plain unsigned byte.
- **Counters:** valid counters run from 1 to 2³²−2, and 2³²−1 is rejected, matching upstream's current vectors. Upstream's counter-0 one-time codes are deliberately unsupported (ADR 0005). A zero `Options.Counter` means "not set" (counter 1), never a counter value.
- The code structure doesn't have to mirror the C reference. Model it for clarity, but make each version quirk explicit and named, never folded away. A refactor has to keep every vector green.
- Upstream identifiers (`userSecret`, `keyCounter`, `keyContext`, `keyPurpose`) belong only in the vector parser. Everywhere else, use the `GLOSSARY.md` terms.
