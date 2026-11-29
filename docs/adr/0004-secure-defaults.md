# Secure defaults that differ from upstream

Every result is byte-for-byte what the reference implementation produces for the same inputs. The *defaults*, however, choose the strongest option, not the reference's. A user who relies on upstream's defaults has to pass them explicitly.

| Setting | spectre-go default | Upstream default |
|---|---|---|
| Password style | `maximum` (20 characters, over 100 bits) | `long` (14 characters, about 55 bits) |
| Algorithm version | v3, the only version supported (ADR 0006) | v3 |

Logins and answers keep upstream's default styles (`name`, `phrase`), because no stronger style stays pronounceable.

## Consequences

- Someone moving from another Spectre client sees different passwords until they pass `--style long`. The README states this upfront, and `--help` shows the default.
- Algorithm versions v0–v2 were originally opt-in with a warning. ADR 0006 superseded that and removed them.
