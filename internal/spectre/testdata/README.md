# Test vectors

`spectre_tests.xml` is the official Spectre test-vector file. It's copied unmodified from the reference CLI and is licensed GPL-3.0-or-later, like this repo. The harness runs only its v3 derivation cases; the rest (v0–v2, user files, stored passwords) are counted and skipped as out of scope.

| | |
|---|---|
| Source | https://gitlab.com/spectre.app/cli/-/raw/main/spectre_tests.xml |
| Upstream commit | `b3715a87a46f72c14ea982c7d017e862d56aa3e1` (2026-10-09) |
| Blob SHA | `8b92f1b0f014955a2754685aad0137bedbb4dc80` (`git hash-object`) |

To refresh it, download the file at a pinned commit, record the commit and blob SHA above, and diff it against the previous copy. Upstream audit commits have changed cases before; for example, the counter ceiling moved from 4294967295 to 4294967294 in Oct 2026.
