# Go CLI project conventions for spectre-go (research, 2026-11-29)

> Snapshot research (2026-11-29). Versions and counts here go stale; the repo's config and ADRs are authoritative.

Research date: 2026-11-29. Sources were fetched on that date, and every claim cites the URL it came from. "Verified" means the claim was checked by downloading the source or running code. Anything I could not check is marked **(unverified)** and listed in the last section.

## Summary of recommendations

1. **Layout:** use one module. Put the algorithm in `internal/spectre/`, the CLI in `cmd/spectre/main.go` (or `main.go` at the root, see §1), and the vectors in `internal/spectre/testdata/spectre_tests.xml`. Do not publish a public package yet, because `internal/` keeps the API free to change. Do not create a `pkg/` directory.
2. **Go:** build with Go 1.27.4 (latest stable, 2026-11-10). In `go.mod`, write `go 1.26.0`. That is the floor: current `x/crypto` and `x/term` already require it. Omit the `toolchain` line, or set it to `toolchain go1.27.4` for reproducible local builds. In Docker, pin `golang:1.27.4-alpine3.24` (by digest for releases).
3. **Dependencies:** use `golang.org/x/crypto/scrypt` (v0.59.0), stdlib `crypto/hmac` and `crypto/sha256`, `golang.org/x/term` (v0.48.0) for the password prompt, and stdlib `crypto/aes` and `crypto/cipher` (CBC) if you support the "Personal" type. The stdlib has no scrypt in Go 1.27. Everything listed is pure Go and cgo-free (verified by running it against the vectors).
4. **CLI parsing:** use stdlib `flag`. It is enough to mirror the reference CLI's short flags (`-u -t -c -a -p -C -P -n -s`), and it adds no dependencies to a security-sensitive binary. Use kong if subcommands appear later. Cobra is overkill here.
5. **Tooling:** run `gofmt`/`goimports` (via `golangci-lint fmt`), `go vet`, golangci-lint v2.15.0 (which bundles staticcheck), and `govulncheck` v1.10.0 in both source mode and `-mode binary` on the release artifact.
6. **Build:** a multi-stage Dockerfile with `FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine3.24`, BuildKit cache mounts, `CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -buildid= -X main.version=$VERSION"`, a loop over `GOOS`/`GOARCH` in one stage, and a `FROM scratch` export stage pulled out with `docker build --output type=local,dest=dist .`. Add an optional `gcr.io/distroless/static-debian13:nonroot` image stage if you also want a container image. A thin `Makefile` wrapper is customary but optional.
7. **Spectre:** the de facto spec is the C reference implementation at `gitlab.com/spectre.app/api` (`c/spectre-algorithm_v{0..3}.c`, `c/spectre-types.c`). The vectors are in `gitlab.com/spectre.app/cli`, file `spectre_tests.xml`. Both repos are **GPL-3.0**, with a trademark carve-out on the name "Spectre". If you copy the XML into `testdata/`, the simplest consistent choice is to license spectre-go as GPL-3.0-or-later. My Python model of the algorithm (§5.7) reproduces all **178/178** template-password vectors across v0–v3 (verified by running it against the vectors).

---

## 1. Module and directory layout

The primary source is the official guide at https://go.dev/doc/modules/layout:
- **Basic command:** all files can live in `package main` at the module root, installed with `go install github.com/someuser/modname@latest`.
- **Supporting packages:** move helpers into `internal/`, which "prevents other modules from depending on packages we don't necessarily want to expose and support for external uses". The guide also says "It's recommended to keep packages in `internal` as much as possible."
- **Commands plus packages:** "A common convention is placing all commands in a repository into a `cmd` directory." Install then becomes `go install …/cmd/prog@latest`.
- **Exporting later:** if a package later becomes useful to others, "it's best to split these off to separate modules".

The `internal` rule is enforced by the go tool: "Code in or below a directory named "internal" is importable only by code that shares the same import path…" (https://pkg.go.dev/cmd/go). Directories named `testdata` are excluded from `./...`, so fixtures there are never treated as packages (same source).

golang-standards/project-layout is **not** official. Russ Cox opened "This is not a standard Go project layout" (issue #117, 2021-04-09), which says "the vast majority of packages in the Go ecosystem do not put the importable packages in a `pkg` subdirectory" (https://github.com/golang-standards/project-layout/issues/117).

**Recommendation for spectre-go:**
```
go.mod  go.sum  LICENSE  README.md  Dockerfile  .dockerignore  .golangci.yml  [Makefile]
cmd/spectre/main.go            # flag parsing, prompt, I/O only
internal/spectre/              # UserKey, SiteKey, templates, v0–v3 quirks
internal/spectre/testdata/spectre_tests.xml
internal/spectre/vectors_test.go
internal/term/ (optional)      # /dev/tty password prompt + signal-safe restore
```
- `cmd/spectre` gives the binary the name `spectre` while the module and repo are named `spectre-go`. With `main.go` at the root, `go install` would name the binary after the last path element, `spectre-go`.
- Keep the library in `internal/` until there is a reason to commit to an API. A public `spectre` package is a semver promise, and the layout guide favors `internal` (https://go.dev/doc/modules/layout).

## 2. Go version, toolchain lines, tooling

**Versions:**
- **Go 1.27** is the latest stable major, released 2026-08-19. The latest patch is go1.27.4, released 2026-11-10 "includes security fixes to cgo, the `go` command, the compiler, the linker, and the `net/http` package" (https://go.dev/doc/devel/release). go1.26.11 also shipped on 2026-11-10.
- `https://go.dev/VERSION?m=text` returns `go1.27.4`.
- Support policy: "Each major Go release is supported until there are two newer major releases" (https://go.dev/doc/devel/release). Today that means 1.26 and 1.27.

**`go.mod` lines** (https://go.dev/doc/toolchain):
- `go` is a hard minimum: "The Go toolchain refuses to load a module … that declares a minimum required Go version greater than the toolchain's own version." It also sets the language version.
- `toolchain` is only a suggestion and is implied as `go<V>` from the `go` line when omitted. Commands that bump `go` rewrite `toolchain`. Remove it with `go get toolchain@none`.
- The main module's `go` line must be ≥ every dependency's `go` line (same page). Verified: `golang.org/x/crypto@v0.59.0/go.mod` and `golang.org/x/term@v0.48.0/go.mod` both say `go 1.26.0` (https://proxy.golang.org/golang.org/x/crypto/@v/v0.59.0.mod, https://proxy.golang.org/golang.org/x/term/@v/v0.48.0.mod). **So spectre-go needs `go 1.26.0` or later.**
- Since Go 1.26, `go mod init` writes `go 1.(N-1).0`, which is `go 1.26.0` under Go 1.27 (https://go.dev/doc/go1.26). That default is fine as is.
- The official `golang` images set `ENV GOTOOLCHAIN=local` (verified in https://raw.githubusercontent.com/docker-library/golang/master/1.27/alpine3.24/Dockerfile). The image's Go version is therefore what builds, and a newer `go` line fails instead of downloading a toolchain. This is good for hermetic builds.
- Go 1.27 for modules declaring `go 1.27`: `go mod tidy` merges require blocks, and `go test` runs the `stdversion` vet check by default (https://go.dev/doc/go1.27).
- Go 1.27 requires macOS 13 or later, which affects darwin binaries (https://go.dev/doc/go1.27).

**Formatting and vet:**
- Use `gofmt` and `go vet` (stdlib). `go fix` was rebuilt in Go 1.26 as the "home of Go's modernizers" on the same analysis framework as vet (https://go.dev/doc/go1.26).
- Note: "running gofmt from Go 1.27 on previously formatted code may produce minor whitespace changes" (https://go.dev/doc/go1.27). Pin one Go version for CI formatting checks.

**staticcheck:**
- Latest release is 2026.2 (https://staticcheck.dev/changes/).
- The proxy shows `honnef.co/go/tools@v0.8.2` = tag `2026.2.2`, dated 2026-10-12 (https://proxy.golang.org/honnef.co/go/tools/@latest).

**golangci-lint v2** (latest v2.15.0, 2026-10-16):
- Sources: https://proxy.golang.org/github.com/golangci/golangci-lint/v2/@latest and https://golangci-lint.run/docs/welcome/install/local/.
- Config must start with `version: "2"`. `linters.default` is one of `standard|all|none|fast`. Formatters (`gofmt`, `goimports`, `gofumpt`, `gci`, `golines`) live in a separate `formatters:` section. `linters.exclusions.presets` is available (https://golangci-lint.run/docs/configuration/file/).
- `golangci-lint migrate` converts v1 configs. `stylecheck`, `gosimple` and `staticcheck` were merged into `staticcheck` (https://golangci-lint.run/docs/product/migration-guide/).
- Install as a binary (`curl -sSfL https://golangci-lint.run/install.sh | sh -s v2.15.0`) or use the image `golangci/golangci-lint:v2.15.0`. Upstream says "We don't recommend using `go tool`" and discourages `go install` (https://golangci-lint.run/docs/welcome/install/local/).
- Suggested config:
  ```yaml
  version: "2"
  linters:
    default: standard          # errcheck, govet, ineffassign, staticcheck, unused (unverified list)
    enable: [gosec, errorlint, misspell, unconvert, revive]
  formatters:
    enable: [gofmt, goimports]
  ```
- `gosec` exists in v2 ("Inspects source code for security problems") (https://golangci-lint.run/docs/linters/).

**govulncheck:**
- Install and run with `go install golang.org/x/vuln/cmd/govulncheck@latest`, then `govulncheck ./...` (https://go.dev/doc/security/vuln/). The latest is v1.10.0, dated 2026-11-17 (proxy).
- `govulncheck -mode binary ./dist/spectre-linux-amd64` scans the shipped artifact. Exit status is non-zero when vulnerabilities are found, except with `-json`, `-format sarif` or `-format openvex` (https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck).
- If symbols cannot be extracted from a binary, "vulnerabilities are reported for all modules", which is relevant for `-s -w` binaries (same page).
- Tools such as staticcheck and govulncheck can be tracked with the Go 1.24 `tool` directive (`go get -tool …`, then `go tool staticcheck`) (https://go.dev/doc/go1.24). golangci-lint upstream advises against doing this for golangci-lint itself.

## 3. CLI framework and password input

| Option | Version (proxy) | Direct deps (from its go.mod) | Fit |
|---|---|---|---|
| stdlib `flag` | Go 1.27 | none | Single command with short flags. Zero supply-chain surface. No `-abc` flag grouping and no GNU long and short pairs. |
| `github.com/spf13/cobra` | v1.10.2 (2025-12-03) | pflag, mousetrap, go-md2man, go.yaml.in/yaml/v3 | Built for multi-command tools (kubectl style) and generates completions. Heaviest option. |
| `github.com/urfave/cli/v3` | v3.14.0 (2026-10-02) | testify (test only), yaml (indirect) | Mid-weight. Builder API. |
| `github.com/alecthomas/kong` | v1.17.0 (2026-10-30) | alecthomas/assert, repr (test only) | Declarative struct tags with zero runtime deps. Best choice if subcommands arrive. |

Sources: https://proxy.golang.org/github.com/spf13/cobra/@v/v1.10.2.mod, https://proxy.golang.org/github.com/urfave/cli/v3/@v/v3.14.0.mod, https://proxy.golang.org/github.com/alecthomas/kong/@v/v1.17.0.mod. A test-only require still appears in the module graph but is not linked into the binary. That is my reading of Go module semantics and was not separately cited.

**Recommendation:** use stdlib `flag`. The reference CLI's interface is one command plus short options (https://gitlab.com/spectre.app/cli/-/raw/main/src/spectre-cli.c):
- `-u user-name`
- `-s fd` (read the secret from a file descriptor)
- `-S secret` ("unsafe, for use in testing only")
- `-t` type: `x, l, m, b, s, i, n, p`, plus `K` key and `P` personal
- `-P param`, `-c counter` (default 1), `-a version` 0–3 (default 3)
- `-p purpose`: `a|i|r`
- `-C context`, `-n` (no trailing newline), `-v`/`-q`, `[site-name]`
- environment variables `SPECTRE_USERNAME`, `SPECTRE_ALGORITHM`, `SPECTRE_FORMAT` and `SPECTRE_ASKPASS` (from https://gitlab.com/spectre.app/cli/-/raw/main/spectre-cli-tests)

Mirroring these flags lets you reuse the 201 `spectre_expect` cases in `spectre-cli-tests` as CLI acceptance tests.

**Reading the password** (`golang.org/x/term` v0.48.0):
- `func ReadPassword(fd int) ([]byte, error)` "reads a line of input from a terminal without local echo". Pair it with `IsTerminal(fd int) bool` (https://pkg.go.dev/golang.org/x/term).
- Verified: v0.48.0 has implementations for unix, windows and plan9, plus an "unsupported" stub, and no cgo.
- On unix it disables ECHO but **keeps ISIG** and restores the state in a `defer` (`term_unix.go`). If Ctrl-C arrives during the prompt, the process can exit with echo still off (Go issue https://golang.org/issue/31180). Save the state with `term.GetState`, and restore it from an `os/signal` handler before exiting.
- When stdin is piped, open `/dev/tty` (`CONIN$` on Windows) for the prompt and keep stdout clean for the result. `age` does this in `internal/term` (https://sources.debian.org/src/age/1.3.1-3/internal/term/term.go).
- Keep the secret as `[]byte` and zero it after use, as best effort.
- Never accept the secret in argv except for an explicit test flag, because argv is visible in `ps`. The reference CLI's `-S` help text says the same.
- Go 1.26 added the experimental `runtime/secret` (`GOEXPERIMENT=runtimesecret`, linux amd64/arm64 only) for erasing temporaries (https://go.dev/doc/go1.26). Go 1.27 extended it to child goroutines (https://go.dev/doc/go1.27). It is still an experiment, so do not depend on it for a portable binary.

## 4. Crypto dependencies

**scrypt:**
- `golang.org/x/crypto/scrypt` v0.59.0 (2026-11-11): `func Key(password, salt []byte, N, r, p, keyLen int) ([]byte, error)`.
- N must be "a power of two greater than 1", with "r * p < 2³⁰". There is no deprecation notice (https://pkg.go.dev/golang.org/x/crypto/scrypt).
- Verified from the module zip: `scrypt.go` imports only `crypto/sha256`, `encoding/binary`, `errors`, `math/bits` and `golang.org/x/crypto/pbkdf2`. It has its own pure-Go `salsaXOR` and does **not** use the `salsa20/salsa` assembly. No file contains `import "C"`.
- `x/crypto/pbkdf2` is now "a wrapper for the PBKDF2 implementation in the [crypto/pbkdf2] package" and is frozen. Its `Key` **panics** on "FIPS 140 enforcement, or an invalid key length" (`pbkdf2/pbkdf2.go` in v0.59.0). Do not run with `GODEBUG=fips140=only`, because scrypt is not a FIPS algorithm anyway.

**Stdlib status:**
- Go 1.24 added `crypto/pbkdf2`, `crypto/hkdf`, `crypto/sha3` and `crypto/mlkem`. The first three are "based on pre-existing golang.org/x/crypto/... packages" (https://go.dev/doc/go1.24).
- Go 1.26 added `crypto/hpke` and experimental `runtime/secret` (https://go.dev/doc/go1.26).
- Go 1.27 added `crypto/mldsa` (https://go.dev/doc/go1.27).
- **There is no `crypto/scrypt` in Go 1.27.** Proposal #65269 (move most of x/crypto into std) is accepted, and #16971 (a cleaner scrypt/argon2 API) is related (https://github.com/golang/go/issues/65269, https://golang.org/issue/16971). Neither has delivered scrypt to std.

**Other primitives:**
- HMAC-SHA-256 comes from stdlib `crypto/hmac` and `crypto/sha256`, which are pure Go (with assembly), so `CGO_ENABLED=0` is fine.
- Only if you implement the "Personal" (stored, encrypted) type: AES-128-CBC with a zero IV and PKCS#7 padding, keyed by the first 16 bytes of the 64-byte user key, base64-encoded (`spectre_aes` in https://gitlab.com/spectre.app/api/-/raw/main/c/spectre-util.c, `#define AES128 1` in `c/aes.h`). Verified with `openssl enc -d -aes-128-cbc`: the vectors `IfzlLN4J7XNazwSa17xB7A==` → `password` and `det+TQ+yVcDxLZ30EE7hMw==` → `⛄` decrypt correctly. Use stdlib `crypto/aes` with `cipher.NewCBCDecrypter`.
- Only if you implement type `K` (derived key): BLAKE2b keyed with the site key, zero salt and zero personalization, output 128–512 bits (default 512), base64-encoded (`spectre_site_derived_password_v0` and `spectre_kdf_blake2b`). Use `golang.org/x/crypto/blake2b`, which is pure Go plus assembly. **No vector covers `K`** (unverified).
- Cgo itself: Go 1.20+ disables cgo by default when no C compiler is found (https://go.dev/doc/go1.20), which is the case on alpine. The `golang:*-trixie` image ships `gcc`, so cgo would default **on** there. Always set `CGO_ENABLED=0` explicitly. Go 1.27 still "generates static binaries with internal linking by default" for programs without cgo (https://go.dev/doc/go1.27).

## 5. The Spectre algorithm

### 5.1 Where things live
- **Current home:** https://gitlab.com/spectre.app. The legacy GitHub repo `Lyndir/MasterPassword` is described as "Project moved to https://gitlab.com/spectre.app" and was last pushed 2022-06-03 (GitHub API).
- **Reference implementation:** https://gitlab.com/spectre.app/api, described as "The algorithm's reference implementation and API library" in its README.
  - Files: `c/spectre-algorithm.c` (dispatcher), `c/spectre-algorithm_v0.c`–`_v3.c` (per-version code), `c/spectre-types.c` (templates, character classes, scopes), `c/spectre-util.c` (encoding, KDF wrappers).
  - Head at research time: `a508df65729c1912fd1cba563056ae6176297b15` (2026-11-15).
  - The Java code in this repo now wraps the C code through JNI (`impl/Native.java`).
- **Prose spec:** https://spectre.app/blog/2018-01-06-algorithm/. It gives the formulas, N/r/p/dkLen, templates, classes and scopes, but not byte encodings or version differences. **The C source is the spec.** The www README says the algorithm is "fully documented" but links only to the license (https://gitlab.com/spectre.app/www/-/raw/main/README.md).
- **Official test vectors:** **https://gitlab.com/spectre.app/cli/-/raw/main/spectre_tests.xml**.
  - 52,378 bytes, blob `8b92f1b0f014955a2754685aad0137bedbb4dc80`, cli head `725716202652230d016763a3f590982737a10924` (2026-10-14).
  - The api repo's `java/tests/src/main/resources/mpw_tests.xml` is a **dangling symlink** (mode 120000, pointing at `../../../../../c/cli/mpw_tests.xml`) and is useless.
  - The legacy vectors at https://github.com/Lyndir/MasterPassword/blob/master/platform-independent/c/cli/mpw_tests.xml (61 cases) use `fullName`/`masterPassword`/`siteCounter` and siteName `masterpasswordapp.com`. They make useful extra cases.
- **CLI-level expectations:** https://gitlab.com/spectre.app/cli/-/raw/main/spectre-cli-tests is a bash script with 201 `spectre_expect` calls.

### 5.2 Vector file format
- `<tests><case id=… parent=…>` with inheritance. Children override parent fields, so resolve the `parent` chain.
- The root `default` case sets:
  - `algorithm -1` (abstract)
  - `userName "Robert Lee Mitchell"`, `userSecret "banana colored duckling"`
  - `keyID 98EEF4D1…675302` (SHA-256 of the user key, uppercase hex)
  - `siteName "spectre.app"`, `resultType Long`, `keyCounter 1`, `keyPurpose Authentication`, `format none`
- Other fields: `keyContext`, `resultParam`, `result`, `error`, `input` (CDATA user files).
- 240 cases in total:
  - 47 per version v0/v1/v2, and 94 under v3 including the marshalling cases.
  - 172 cases carry `<format>flat|json>`. These are user-file marshalling tests (round-trip and error cases), added in the cli commit `b3715a87` "Deep code audit…" (2026-10-09). Skip them unless you implement `.mpsites`/`.mpjson`.
- In that same audit commit, the counter-ceiling cases changed from `4294967295` to `4294967294`. The reference now reserves `UINT32_MAX` as an error sentinel (`SpectreCounterLast = UINT32_MAX - 1`, `c/spectre-types.h`). Reject counter 2³²−1 to match.
- Counter `0` is `SpectreCounterTOTP`. The reference replaces it with `(time/300)*300` (`Spectre_otp_window 5*60`, in each `_vN.c`). No vector covers it.

### 5.3 Parameters (identical in all four versions)
- scrypt `N = 32768`, `r = 8`, `p = 2`, `dkLen = 64`. These are `#define Spectre_N 32768LU / Spectre_r 8U / Spectre_p 2U` in each of `c/spectre-algorithm_v0.c`…`_v3.c`, and `bytes[512 / 8]` in `SpectreUserKey` in `c/spectre-types.h`. They match the blog spec. Memory use is 128·N·r = 32 MiB, and Python's `hashlib.scrypt` needs `maxmem` above its 32 MiB default.
- Password input = the user secret's UTF-8 bytes.
- `userKeySalt = scope ‖ uint32_be(len(userName)) ‖ userName`.
- Site key = `HMAC-SHA-256(key = full 64-byte userKey, msg = scope ‖ uint32_be(len(siteName)) ‖ siteName ‖ uint32_be(counter) [‖ uint32_be(len(context)) ‖ context])`.
  - The context part is appended only when the context is non-empty. Empty is normalized to NULL in `spectre_site_key` in `c/spectre-algorithm.c`.
  - Integers are big-endian (`spectre_uint32` in `c/spectre-util.c`). Strings are pushed without a NUL terminator (`spectre_buf_push_str`).
- `keyID = SHA-256(userKey)` (`spectre_id_buf`).

### 5.4 Key scopes (`spectre_purpose_scope`, `c/spectre-types.c`)
- Authentication: `com.lyndir.masterpassword`. This scope is always used for the user key.
- Identification: `com.lyndir.masterpassword.login`
- Recovery: `com.lyndir.masterpassword.answer`

### 5.5 Templates (`spectre_type_templates`) and character classes (`spectre_class_characters`), `c/spectre-types.c`
- **Maximum** (`x`): `anoxxxxxxxxxxxxxxxxx`, `axxxxxxxxxxxxxxxxxno`
- **Long** (`l`, default): 21 templates.
  - `CvcvnoCvcvCvcv CvcvCvcvnoCvcv CvcvCvcvCvcvno`
  - `CvccnoCvcvCvcv CvccCvcvnoCvcv CvccCvcvCvcvno`
  - `CvcvnoCvccCvcv CvcvCvccnoCvcv CvcvCvccCvcvno`
  - `CvcvnoCvcvCvcc CvcvCvcvnoCvcc CvcvCvcvCvccno`
  - `CvccnoCvccCvcv CvccCvccnoCvcv CvccCvccCvcvno`
  - `CvcvnoCvccCvcc CvcvCvccnoCvcc CvcvCvccCvccno`
  - `CvccnoCvcvCvcc CvccCvcvnoCvcc CvccCvcvCvccno`
- **Medium** (`m`): `CvcnoCvc`, `CvcCvcno`
- **Short** (`s`): `Cvcn`
- **Basic** (`b`): `aaanaaan`, `aannaaan`, `aaannaaa`
- **PIN** (`i`): `nnnn`
- **Name** (`n`, default for Identification): `cvccvcvcv`
- **Phrase** (`p`, default for Recovery): `cvcc cvc cvccvcv cvc`, `cvc cvccvcvcv cvcv`, `cv cvccv cvc cvcvccv`
- **Character classes:**
  - `V` `AEIOU`
  - `C` `BCDFGHJKLMNPQRSTVWXYZ`
  - `v` `aeiou`
  - `c` `bcdfghjklmnpqrstvwxyz`
  - `A` `AEIOUBCDFGHJKLMNPQRSTVWXYZ`
  - `a` `AEIOUaeiouBCDFGHJKLMNPQRSTVWXYZbcdfghjklmnpqrstvwxyz`
  - `n` `0123456789`
  - `o` ``@&%?,=[]_:-+*$#!'^~;()/.``
  - `x` `AEIOUaeiouBCDFGHJKLMNPQRSTVWXYZbcdfghjklmnpqrstvwxyz0123456789!@#$%^&*()`
  - `' '` is a literal space
- **Rendering (v1+):** `template = templates[siteKey[0] % len]`, then `pw[i] = class[siteKey[i+1] % len(class)]`.
- **Result type codes** (`c/spectre-types.h`): class Template = `1<<4`, so Maximum is 0x10, Long 0x11, Medium 0x12, Short 0x13, Basic 0x14, PIN 0x15, Name 0x1E, Phrase 0x1F. Stateful Personal and Device and Derive Key are separate classes.

### 5.6 Version differences (the quirks to keep)

| | user-key salt `len(userName)` | site-key salt `len(siteName)`, `len(context)` | template/char seed |
|---|---|---|---|
| **v0** (2012-03) | UTF-8 **character count** (`spectre_utf8_char_count`) | character count | **quirk:** 16-bit seed from a signed byte, byte-swapped (see below) |
| **v1** (2012-07) | character count (calls v0) | character count (calls v0) | plain unsigned byte `siteKey[i]` |
| **v2** (2014-09) | character count (calls v1) | **byte length** (`strlen`) | as v1 |
| **v3** (2015-01) | **byte length** | byte length (calls v2) | as v1 |

Sources: https://gitlab.com/spectre.app/api/-/raw/main/c/spectre-algorithm_v0.c, `_v1.c`, `_v2.c`, `_v3.c`. The dates come from `spectre_algorithm_long_name` in `c/spectre-types.c`.

The counting differences only matter for non-ASCII input. That is why the vectors include `⛄` cases for `userName`, `userSecret` and `siteName`.

**The v0 seed quirk:**
- The code is `spectre_uint16((uint16_t)_siteKey[c], (uint8_t *)&seedByte)`, where `_siteKey` is `const char *`.
- The byte is sign-extended to 16 bits, then written **big-endian** into a `uint16_t` that is read back natively (little-endian).
- Net effect for each site-key byte `b`: `seed = b<<8` if `b < 0x80`, else `(b<<8) | 0xFF`. The template index and each character index are `seed % len`.
- My model reproduces every v0 vector this way (§5.7). Implement it as an explicit function with a comment, not as "byte as uint16".

Everything else is shared across versions: scrypt parameters, scopes, templates, classes, and the AES "Personal" state (v1–v3 call v0).

### 5.7 Verification against the vectors
- I wrote an independent Python model (`hashlib.scrypt`, `hmac`) from the above. It was run against `spectre_tests.xml` at the cli head above.
- Result: **178/178 template-password cases pass**, with `keyID` matching too, across v0–v3. That covers multibyte userName, userSecret and siteName, all 8 template types, the Identification and Recovery purposes, `keyContext`, and counter 4294967294.
- The only "failures" were 3 `read_json_state_*` marshalling cases that have no derivation result.
- The two Personal cases were checked with openssl (§4).
- Expected v3 default: `ReqoCenuXonu1?`. Expected v0 default: `NejoKecuMocx6@`.

### 5.8 Licensing
- `gitlab.com/spectre.app/api` and `gitlab.com/spectre.app/cli` both ship the full **GNU GPL v3** `LICENSE` (verified).
- File headers say "Spectre is free software. You can modify it under the terms of the GNU General Public License, either version 3 or any later version" (GPL-3.0-or-later). They add: "**Note: this grant does not include any rights for use of Spectre's trademarks.**" (`c/spectre-algorithm.c`).
- `spectre_tests.xml` has no header of its own, so it falls under the repo's GPLv3.
- GitHub reports `GPL-3.0` for the legacy repo too.
- The blog spec page shows only "Copyright © 2011 Maarten Billemont" and no license (https://spectre.app/blog/2018-01-06-algorithm/).
- **Implications:**
  1. Copying `spectre_tests.xml` into `testdata/` means distributing GPLv3 material. Keep its provenance (URL, commit, blob SHA) in a `testdata/README` and the GPL notice. The least ambiguous choice is to license spectre-go as **GPL-3.0-or-later**.
  2. A clean-room Go port written from the source still closely follows GPL code. If you want a permissive license, get legal advice first (unverified).
  3. The product name "Spectre" is trademark-reserved. Calling the binary or repo `spectre` and `spectre-go` may need the author's permission or a disclaimer such as "unofficial, compatible with Spectre".

## 6. Docker-built static binaries

**Building blocks, with sources:**
- **Cache mounts:**
  ```
  RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build …
  ```
  Use the `# syntax=docker/dockerfile:1` header (https://docs.docker.com/build/cache/optimize/).
- **Cross-compiling:** use `FROM --platform=$BUILDPLATFORM golang… AS build`, `ARG TARGETOS TARGETARCH`, `GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build` (https://docs.docker.com/build/building/multi-platform/). For plain binaries you can also loop over GOOS/GOARCH pairs in one stage, because pure-Go cross-compiling needs no emulation.
- **Exporting:**
  - `-o outdir` uses the local exporter, `-o -` writes a tar to stdout, and `type=local,dest=path` is the explicit form. `--target` selects a stage (https://docs.docker.com/reference/cli/docker/buildx/build/).
  - Multi-platform local exports go into `linux_amd64/`-style subdirectories unless `platform-split=false` (https://docs.docker.com/build/exporters/local-tar/).
  - Multiple `--platform` values need the `docker-container` driver (https://docs.docker.com/reference/cli/docker/buildx/build/).
- **Flags:**
  - `-trimpath` "remove[s] all file system paths from the resulting executable" (https://pkg.go.dev/cmd/go).
  - `-s` "Omit the symbol table and debug information" and implies `-w` (DWARF).
  - `-X importpath.name=value` works only on string vars that are uninitialized or initialized to a constant.
  - `-buildid id` sets the build id (https://pkg.go.dev/cmd/link).
- **Reproducibility:** "`CGO_ENABLED=0 go build -trimpath`" is the simple recipe for reproducible pure-Go builds. Timestamps and paths are the usual hidden inputs (https://go.dev/blog/rebuild).
  - BuildKit applies `SOURCE_DATE_EPOCH` to file timestamps in `local` and `tar` exports (https://raw.githubusercontent.com/moby/buildkit/master/docs/build-repro.md). Set it from `git log -1 --pretty=%ct` (https://docs.docker.com/build/ci/github-actions/reproducible-builds/).
- **VCS stamping:** `-buildvcs` defaults to auto (https://pkg.go.dev/cmd/go). The alpine golang image has no `git`, so builds fail when `.git` is in the context. Either use `-buildvcs=false` and inject the version with `-X`, or exclude `.git` with `.dockerignore`. (I know the failure from experience; see open questions.)
- **Final stage:**
  - `scratch` for artifact export.
  - `gcr.io/distroless/static-debian13:nonroot` if you publish an image. It is for "Statically compiled applications (Go) that do not require libc" and contains CA certs, `/etc/passwd`, `/tmp` and tzdata (https://raw.githubusercontent.com/GoogleContainerTools/distroless/main/base/README.md).
  - Tags `latest`, `nonroot` and `debug-nonroot` exist for amd64, arm64, arm, ppc64le, riscv64 and s390x (gcr.io registry tag list).
- **Base images:** tags `golang:1.27.4`, `1.27.4-alpine`, `-alpine3.24`, `-alpine3.23`, `-trixie` and `-bookworm` exist (Docker Hub registry). Pin by digest for release builds.

**Recommended shape:**
```dockerfile
# syntax=docker/dockerfile:1
ARG GO_VERSION=1.27.4
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine3.24 AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=bind,source=go.mod,target=go.mod \
    --mount=type=bind,source=go.sum,target=go.sum \
    go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go vet ./... && go test ./...
ARG VERSION=dev
ARG TARGETS="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    for t in $TARGETS; do os=${t%/*}; arch=${t#*/}; ext=; [ "$os" = windows ] && ext=.exe; \
      GOOS=$os GOARCH=$arch go build -buildvcs=false \
        -ldflags "-s -w -buildid= -X main.version=${VERSION}" \
        -o /out/spectre-${os}-${arch}${ext} ./cmd/spectre; done && \
    cd /out && sha256sum spectre-* > SHA256SUMS

FROM scratch AS artifacts
COPY --from=build /out/ /

FROM gcr.io/distroless/static-debian13:nonroot AS image
ARG TARGETOS TARGETARCH
COPY --from=build /out/spectre-${TARGETOS}-${TARGETARCH} /spectre
ENTRYPOINT ["/spectre"]
```
Usage:
```
docker build --target artifacts --build-arg VERSION=$(git describe --tags) -o dist .
SOURCE_DATE_EPOCH=$(git log -1 --pretty=%ct) docker buildx build …
```
- Put `.git`, `dist/` and editor files in `.dockerignore`.
- **Why `-trimpath` goes in `GOFLAGS`:** it is a build flag, and `GOFLAGS` is "a space-separated list of -flag=value settings to apply to go commands by default" (https://pkg.go.dev/cmd/go).
- **Makefile:** customary in Go CLI repos as a thin wrapper (`make build` = the `docker build … -o dist`, `make test`, `make lint`), but not required. `docker buildx bake` with `docker-bake.hcl` is Docker's native alternative (https://docs.docker.com/build/bake/, not fetched). Keep any wrapper trivial so the Dockerfile stays the source of truth.

## 7. README

**Contents.** GitHub's guidance is that a README explains "What the project does", "Why the project is useful", "How users can get started", "Where users can get help", and "Who maintains and contributes", alongside LICENSE, CONTRIBUTING and a code of conduct (https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes).

**Exemplar.** `FiloSottile/age`, a small security-sensitive Go CLI, uses this structure: a one-paragraph pitch, then **Installation** (a table per OS and package manager, prebuilt binaries, build from source), then **Usage** (synopsis plus examples per feature), with links to the man page and the format spec (https://raw.githubusercontent.com/FiloSottile/age/main/README.md). The official Spectre READMEs use: "Don't store; derive", "How does it work?", Building, Testing, Installing (https://gitlab.com/spectre.app/cli/-/raw/main/README.md).

**Suggested outline for spectre-go:**
1. Title and a one-line description. Add a disclaimer such as "unofficial Go implementation of the Spectre algorithm (formerly Master Password)" with a link to spectre.app, given the trademark (§5.8).
2. Status and compatibility: algorithm versions v0–v3, byte-for-byte compatible, tested against the official vectors at commit X.
3. Install: download a release binary and verify `SHA256SUMS`, or `go install <module>/cmd/spectre@latest`.
4. Usage: synopsis, a flag table (mirroring the reference `-u -t -c -a -p -C`), examples, and environment variables.
5. How it works: the three-line formula from the official README, with a link to the blog spec and the C reference.
6. Security notes:
   - Nothing is stored.
   - The secret is read from the TTY without echo and never from argv.
   - Output goes to stdout only; watch shell history and clipboard.
   - scrypt costs about 32 MiB and some time per run, by design.
   - Pure-Go static binary, no cgo.
   - Report vulnerabilities via `SECURITY.md`.
7. Build from source: `docker build --target artifacts -o dist .` and the local `go test ./...`.
8. Testing: where the vectors come from and how to refresh them.
9. License: GPL-3.0-or-later (§5.8), plus credit to Maarten Billemont and the original Spectre project.

---

## Unverified / open questions
- **v0 portability in the C reference.** The v0 seed quirk depends on the C reference's `char` being signed and the host being little-endian (x86 and arm64-darwin behave this way; ARM Linux `char` is unsigned by default). The vectors match the signed/LE interpretation. Whether the reference produces different v0 output on unsigned-char platforms was not tested. Go must hard-code the vector-matching behavior either way.
- **Type `K` (BLAKE2b derived key).** No vector covers it, and libsodium `crypto_generichash_blake2b_salt_personal` with zero salt and zero personal may or may not equal `x/crypto/blake2b` keyed hashing. Needs a check against a built reference CLI.
- **TOTP counter 0.** Behavior (300 s window) has no vector.
- **Marshalling.** The marshalling vectors (`format flat|json`, 172 cases) were not examined beyond structure.
- **GPL scope.** The legal question of whether a Go port written from GPL source must be GPL is a judgment call, not legal advice. The trademark question needs the author (lhunath).
- **golangci-lint `standard` set.** The membership (errcheck, govet, ineffassign, staticcheck, unused) is from memory; the docs page did not render it. Confirm with `golangci-lint linters`.
- **`-buildvcs` failure.** That `go build` fails when `.git` is present and `git` is missing under `-buildvcs=auto` is from experience; the cmd/go docs do not spell out the auto case.
- **`x/term` and Ctrl-C.** Whether x/term handles Ctrl-C restore internally as of v0.48.0 was not confirmed. The v0.48.0 code still uses `defer` restore with ISIG set, so assume it does not.
- **Exact Go 1.27 date.** The Go 1.27 notes say only "August 2026". The release-history page gives 2026-08-19 for go1.27.0.
- **Bake.** `docker buildx bake` docs were not fetched.
- **Image digests.** Not recorded; pin `golang:1.27.4-alpine3.24` and `distroless/static-debian13:nonroot` by digest when writing the real Dockerfile.
- **Darwin binaries.** Go 1.27 darwin binaries require macOS 13 or later.
- **Vector drift.** Upstream had "code audit" commits in Oct and Nov 2026. I diffed them, and the derivation logic did not change, but the counter ceiling did. Pin the vector file by commit and blob SHA, and re-diff when refreshing.
