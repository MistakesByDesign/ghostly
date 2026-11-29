# The build is plain Go

Supersedes ADR 0002. Checks and release binaries come from the `Makefile`, which calls the go command directly. CI and the release workflow run the same targets. The Docker build added a daemon, a root-equivalent `docker` group and a slower inner loop, while Go already provides everything the container was for:

- **Pinned toolchain:** `go.mod`'s `toolchain` line makes the go command fetch and use exactly that version. CI's `setup-go` reads the same line.
- **Pinned tools:** golangci-lint and govulncheck run through `go run pkg@version`, with the versions set in the `Makefile`.
- **Static, reproducible binaries:** `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false` and an empty build ID.
- **Cross-compiling:** `GOOS` and `GOARCH`, with no emulation.

The only prerequisite for contributors is Go.
