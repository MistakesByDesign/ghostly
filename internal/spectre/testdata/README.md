# Test vectors

`derived_keys.json` is ghostly's own acceptance test for derived keys, because upstream ships none. `derived_keys.py` generates it by calling the libsodium function that the C reference uses (`crypto_generichash_blake2b_salt_personal`, via `spectre_kdf_blake2b`). To check or extend it, run `python3 -I derived_keys.py > derived_keys.json` with libsodium installed; the output must not change for existing cases.

`spectre_tests.xml` is the official Spectre test-vector file. It's copied unmodified from the reference CLI and is licensed GPL-3.0-or-later, like this repo. The harness runs only its v3 derivation cases; the rest (v0–v2, user files, stored passwords) are counted and skipped as out of scope.

| | |
|---|---|
| Source | https://gitlab.com/spectre.app/cli/-/raw/main/spectre_tests.xml |
| Upstream commit | `b3715a87a46f72c14ea982c7d017e862d56aa3e1` (2026-10-09) |
| Blob SHA | `8b92f1b0f014955a2754685aad0137bedbb4dc80` (`git hash-object`) |

To refresh it, download the file at a pinned commit, record the commit and blob SHA above, and diff it against the previous copy. Upstream audit commits have changed cases before; for example, the counter ceiling moved from 4294967295 to 4294967294 in Oct 2026.
