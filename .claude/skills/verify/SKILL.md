---
name: verify
description: Run this repo's full check suite (vet, tests including the Spectre test vectors, lint, vulnerability scan, static build). Use before every commit and before calling a change done.
---

1. Run `make check`. It runs vet, the tests (including the vectors), golangci-lint and govulncheck, exactly as CI does.
2. Run `make install-test`. It runs `make dist` (the static binaries and `dist/SHA256SUMS`), then checks that `install.sh` installs them and refuses a tampered copy.
3. Report the exact command output for any failure. The change is verified only when both commands exit 0. Fix failures and re-run both, rather than skipping a stage.

For a faster inner loop, `go test ./internal/spectre -run <TestName>` runs one test. The full `make check` above is the result that counts.
