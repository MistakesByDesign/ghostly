# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

An unofficial Go port of the Spectre password algorithm (formerly Master Password): it derives site passwords from a user name, a primary password and a site name, and stores nothing. The output must match the reference implementation byte for byte, for every algorithm version (v0–v3), style and kind of result. A single differing character locks a user out of their account. Only the output has to match: the code structure, naming and CLI are ours to design, favouring clarity for the user (ADR 0003) and the strongest defaults (ADR 0004).

Terms are defined in `GLOSSARY.md`; use them in code, tests and prose. Internal terms (purpose, scope, template) stay out of the CLI and its messages. Decisions are recorded in `docs/adr/`. Use the `domain-modeling` skill when a term or decision changes.

## Commands

- `make check`: vet, tests, lint and govulncheck, all in Docker. This is the gate every change passes.
- `make dist`: static cross-compiled binaries and `SHA256SUMS` in `dist/`.
- `go test ./internal/spectre -run <TestName>`: one test, when a local Go toolchain exists. Docker results are the ones that count.

Run the `verify` skill before every commit.

## Correctness

- The vectors in `internal/spectre/testdata/spectre_tests.xml` are the spec, and the C reference is the tie-breaker. Write the failing vector-driven test first (use the `tdd` skill). A derivation change is done when every vector passes.
- Version quirks are deliberate and stay in place. The rules load from `.claude/rules/algorithm.md` when you work in `internal/spectre/`. After a derivation change, run the `vector-reviewer` agent.
- Primary passwords, user keys and site keys stay out of logs, errors, panics and test output.

## Build

The Dockerfile is the source of truth for checks and binaries (ADR 0002). Keep everything pure Go with `CGO_ENABLED=0`, and add dependencies only from the standard library and `golang.org/x` unless an ADR says otherwise.

## Git

Follow the branch, commit and worktree workflow in `CONTRIBUTING.md`. Work on a `<type>/<slug>` branch from `main`, and land changes on `main` only through a PR.
