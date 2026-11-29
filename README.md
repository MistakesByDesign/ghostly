# spectre-go

An **unofficial** Go port of the [Spectre](https://spectre.app) password algorithm (formerly Master Password). It isn't affiliated with or endorsed by the Spectre project or its author.

Spectre doesn't store passwords; it derives them. Give it your name, your primary password and a site name, and it computes the same site password on any machine, every time. Nothing is saved or synced.

> **Status:** early development. Password derivation isn't implemented yet.

## Compatibility

The goal is output identical, byte for byte, to the [reference implementation](https://gitlab.com/spectre.app/api) for:

- algorithm version 3, which every current Spectre client uses (versions 0–2, from before 2015, aren't supported)
- every template type: Maximum, Long, Medium, Short, Basic, PIN, Name and Phrase
- passwords, logins and security-question answers

The defaults are deliberately stronger than upstream's (see [Defaults](#defaults)).

Correctness is defined by the official test vectors, which are vendored in [`internal/spectre/testdata/`](internal/spectre/testdata/).

## Install

Download a release binary for your platform and check it against `SHA256SUMS`:

```sh
sha256sum --check --ignore-missing SHA256SUMS
```

Or build from source with Go 1.26 or later:

```sh
go install github.com/MistakesByDesign/spectre-go/cmd/spectre@latest
```

Binaries are statically linked and need no runtime dependencies.

## Usage

_Planned interface; not implemented yet._

```sh
spectre password github.com              # the password for a site
spectre login github.com                 # a login name for the site
spectre answer github.com "first pet"    # the answer to a security question
```

You're asked for your user name and primary password, which is read without echo. A short key ID is shown so you can spot a typo. Options include `--counter` to replace a site's password, `--style` to choose its shape.

### Defaults

spectre-go picks the strongest settings by default, which differ from other Spectre clients:

| | spectre-go | Other Spectre clients |
|---|---|---|
| Password style | `maximum`: 20 characters, symbols included | `long`: 14 pronounceable characters |
| Algorithm | v3 only | v3 by default; v0–v2 on request |

To get the same password another Spectre client gives you, pass the settings it used, for example `--style long`. Given the same inputs, the result is identical. A password created under algorithm v0–v2 can only be recovered with another client; rotate it afterwards.

## How it works

```
user key = scrypt(primary password, scope ‖ len(user name) ‖ user name)
site key = HMAC-SHA-256(user key, scope ‖ len(site name) ‖ site name ‖ counter [‖ len(context) ‖ context])
password = render(template[site key[0]], site key[1:])
```

See the [algorithm description](https://spectre.app/blog/2018-01-06-algorithm/) and, for the exact byte encodings, the C reference.

## Security notes

- Nothing is written to disk. The primary password is read from the terminal without echo and is never accepted as a command-line argument.
- Each run costs about 32 MiB of memory and a noticeable fraction of a second for scrypt. That is deliberate.
- The binary is pure Go (no cgo), and its only dependencies are the Go standard library and `golang.org/x`.
- To report a vulnerability, see [SECURITY.md](SECURITY.md).

## Building

The only prerequisite is Docker with BuildKit. The `Makefile` wraps the `Dockerfile` stages:

| Command | What it does |
|---|---|
| `make check` | vet, tests (including the vectors), lint and vulnerability scan |
| `make dist` | static binaries for Linux, macOS and Windows (amd64 and arm64), plus `SHA256SUMS`, in `dist/` |

With a local Go toolchain, `go test ./...` runs the tests directly.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the branch and PR workflow, the project layout and how to work on the code with Claude Code. [GLOSSARY.md](GLOSSARY.md) defines the domain terms, and [docs/adr/](docs/adr/) records the design decisions.

## License

[GPL-3.0-or-later](LICENSE), the same license as the reference implementation, whose test vectors this repository includes.

"Spectre" and "Master Password" are names belonging to Maarten Billemont's Spectre project, and the GPL grant gives no rights to use them as trademarks. This project uses them only to describe compatibility.
