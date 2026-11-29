---
status: superseded by ADR 0007
---

# Docker is the build system

Every check and every release binary comes from a stage in the `Dockerfile`, and the `Makefile` only invokes those stages. Contributors and CI then need Docker alone, and all runs use the same pinned Go, lint and govulncheck versions. A local Go toolchain is an optional convenience. Its results never stand in for the Docker run. Binaries are built with `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false` and an empty build ID, so they are statically linked and reproducible.
