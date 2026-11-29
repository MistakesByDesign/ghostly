---
name: verify
description: Run this repo's full check suite (vet, tests including the Spectre test vectors, lint, vulnerability scan, static build). Use before every commit and before calling a change done.
---

1. Run `make check`. It builds the `test`, `lint` and `vuln` Dockerfile stages.
2. Run `make dist`. It cross-compiles the static binaries and writes `dist/SHA256SUMS`.
3. Report the exact command output for any failure. The change is verified only when both commands exit 0. Fix failures and re-run both, rather than skipping a stage.

For a faster inner loop with a local Go toolchain, `go test ./internal/spectre -run <TestName>` runs one test. Even then, the Docker run above is the result that counts.
