# Secure defaults that differ from upstream

Every result is byte-for-byte what the reference implementation produces for the same inputs. The *defaults*, however, choose the strongest option, not the reference's. A user who relies on upstream's defaults has to pass them explicitly.

| Setting | spectre-go default | Upstream default |
|---|---|---|
| Password style | `maximum` (20 characters, over 100 bits) | `long` (14 characters, about 55 bits) |
| Algorithm version | v3 | v3 |
| Versions v0–v2 | only with `--algorithm`, and a warning on stderr to rotate the password to v3 | selectable silently |

Logins and answers keep upstream's default styles (`name`, `phrase`), because no stronger style stays pronounceable.

## Consequences

- Someone moving from another Spectre client sees different passwords until they pass `--style long`. The README states this upfront, and `--help` shows the default.
- Older versions are still fully supported and tested against every vector. They're harder to choose by accident, not removed.
