# Counters start at 1; no one-time codes

Upstream treats counter 0 as a one-time code. The reference swaps it for the current time rounded down to five minutes, so the result changes every five minutes. spectre-go doesn't offer this mode. Valid counters run from 1 to 4294967294; upstream reserves 4294967295.

Dropping the mode loses no compatibility. A counter-0 result can't be reproduced after its five-minute window, so no password anyone relies on depends on it. Every result that can be re-derived, at counter 1 and up, stays byte-for-byte compatible. The mode isn't standard TOTP (RFC 6238) and no website verifies it, and offering it through a magic counter value would surprise users.

## Consequences

- In the library, a zero `Options.Counter` means "not set" and selects the default, counter 1. It is never a counter value.
- The CLI rejects `--counter 0` and any value above 4294967294 as a usage error, and its help text states the range.
- One-time codes would need their own verb (for example `spectre code <site>`) and a new ADR.
