# Hands-free dependency updates, deliberate releases

Renovate keeps every pinned version current: Go modules, the `go.mod` toolchain, golangci-lint and govulncheck in the `Makefile`, and the GitHub Actions, which are pinned to commit SHAs. Minor, patch and digest updates merge themselves once both conditions hold:

1. The release has been public for **3 days**. Most compromised or broken releases are caught and yanked within that window.
2. The required `check` job passes. It runs vet, tests (including every vector), lint, govulncheck and the full cross-build, and the `main` ruleset enforces it.

Major updates wait for a human, because they can break behaviour CI doesn't exercise, such as the release workflow. A weekly scheduled `govulncheck` catches vulnerabilities published against unchanged code.

Releases stay a deliberate step. Pushing a `v*` tag runs the checks again, builds every target, writes `SHA256SUMS`, attests build provenance and publishes the GitHub Release. An auto-merged update can reach `main` without anyone looking, but never users. Someone has to choose to tag.

## Consequences

- This relies on repository settings that live outside the code:
  - the Renovate GitHub App installed;
  - "Allow auto-merge" switched on;
  - a ruleset on `main` requiring a PR and the `check` status (without it, auto-merge would merge untested changes);
  - a `release tags` ruleset that stops `v*` tags being deleted or moved;
  - immutable releases, so published binaries and `SHA256SUMS` can't be replaced;
  - Dependabot alerts on (its security-update PRs off), which Renovate uses for vulnerability-driven updates.
- Anyone can check a release binary's origin with `gh attestation verify <file> --repo MistakesByDesign/spectre-go`.
