# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

An unofficial Go port of the Spectre password algorithm (formerly Master Password): it derives site passwords from a user name, a primary password and a site name, and stores nothing. The output must match the reference implementation byte for byte, for algorithm v3 (the only version supported, ADR 0006), every style and every kind of result. A single differing character locks a user out of their account. Only the output has to match: the code structure, naming and CLI are ours to design, favouring clarity for the user (ADR 0003) and the strongest defaults (ADR 0004).

The product, its binary and its repo are called **ghostly**. The algorithm it implements keeps the name **Spectre**: `internal/spectre`, `docs/algorithm.md` and the vectors (ADR 0009). Use "Spectre" only for the algorithm and other Spectre clients.

Terms are defined in `GLOSSARY.md`; use them in code, tests and prose. Internal terms (purpose, scope, template) stay out of the CLI and its messages. Decisions are recorded in `docs/adr/`. Use the `domain-modeling` skill when a term or decision changes.

## Commands

- `make check`: vet, tests, lint and govulncheck. This is the gate every change passes, and it is exactly what CI runs.
- `make dist`: static cross-compiled binaries and `SHA256SUMS` in `dist/`.
- `make install-test`: `install.sh` against `dist/`, over local HTTP. CI runs it. `make lint` runs shellcheck on `install.sh` when shellcheck is installed.
- `go test ./internal/spectre -run <TestName>`: one test.

Run the `verify` skill before every commit.

## Correctness

- The vectors in `internal/spectre/testdata/spectre_tests.xml` are the spec, and the C reference is the tie-breaker. Write the failing vector-driven test first (use the `tdd` skill). A derivation change is done when every vector passes.
- The encoding rules load from `.claude/rules/algorithm.md` when you work in `internal/spectre/`. Before opening a PR, run the `reviewer` agent on the branch; it applies `CODING_STANDARDS.md`.
- Derived keys have no upstream vectors. `internal/spectre/testdata/derived_keys.json`, generated with libsodium by `derived_keys.py` there, is their spec (ADR 0010).
- Primary passwords, user keys, site keys and derived keys stay out of logs, errors, panics and test output.

## Build

The `Makefile` is the build, and CI and releases call the same targets (ADR 0007). Keep everything pure Go with `CGO_ENABLED=0`, and add dependencies only from the standard library and `golang.org/x` unless an ADR says otherwise.

## Maintenance

Renovate auto-merges dependency updates once they are 3 days old and `check` passes. Releases are cut only by pushing a `v*` tag (ADR 0008). If an automated update breaks something, fix it forward on a branch; don't disable the check.

## Git

Follow the branch, commit and worktree workflow in `CONTRIBUTING.md`. Work on a `<type>/<slug>` branch from `main`, and land changes on `main` only through a PR.

## Agent skills

### Issue tracker

Issues live in this repo's GitHub Issues, via `gh`. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default roles, each label named after its role (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
