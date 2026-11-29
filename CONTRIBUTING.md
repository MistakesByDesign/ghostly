# Contributing

## Requirements

- **Go** 1.26 or later. That's the only requirement: `go.mod` pins the exact toolchain, which the go command fetches itself, and the `Makefile` runs pinned versions of the lint and vulnerability tools (see [ADR 0007](docs/adr/0007-go-native-build.md)).
- **Optional:** gopls, for editor and Claude Code diagnostics.

## Project layout

| Path | Contents |
|---|---|
| `cmd/ghostly/` | The CLI: flag parsing, terminal I/O, exit codes. It stays thin. |
| `internal/spectre/` | The algorithm (v3 only, see ADR 0006). It has no I/O and imports nothing outside the standard library and `golang.org/x`. |
| `internal/spectre/testdata/` | The vendored official test vectors and their provenance. |
| `docs/algorithm.md` | The algorithm specification, with a worked example. |
| `docs/adr/` | Architecture decision records. |
| `docs/research/` | Background research with sources, dated. Treat it as a snapshot, not a spec. |

The layout follows [go.dev/doc/modules/layout](https://go.dev/doc/modules/layout). The algorithm stays under `internal/` until there's a reason to commit to a public API.

## Making a change

1. **Branch from `main`.** Use one topic branch per change, named `<type>/<slug>`, where the type is `feat`, `fix`, `test`, `build`, `docs` or `refactor`. For example: `feat/v3-derivation`, `fix/answer-question`.
2. **Test first.** Derivation changes start with a failing test driven by the vectors. A change to `internal/spectre/` is done when every vector passes.
3. **Commit small and green.** Each commit passes `make check` on its own. Write the subject in the imperative, about 50 characters, then a blank line and a body wrapped at 72 characters that explains why.
4. **Open a PR against `main`.** CI runs `make check` and `make dist` as the required `check` job. `main` is protected: changes land only through a PR with green CI, and nothing is pushed to it directly.
5. **Review.** Derivation changes need a reviewer to confirm vector coverage and to confirm that secrets stay out of logs, errors and test output.

### The encoding is the contract

Every byte of every salt is fixed by the reference implementation: length prefixes, integer encoding, scopes, template order. Users already depend on each of them, so "tidying" one changes everyone's passwords. The rules are in [`.claude/rules/algorithm.md`](.claude/rules/algorithm.md), which is written for agents but just as accurate for people.

### Secrets

Primary passwords, user keys, site keys and derived keys never appear in logs, error messages, panics or test failure output. In tests, compare derived results and key IDs, not raw keys.

## Working with Claude Code

This repo is set up for agent-assisted development. The shared configuration is committed; personal overrides aren't.

| Committed | Purpose |
|---|---|
| [`CLAUDE.md`](CLAUDE.md) | Project instructions loaded every session |
| [`.claude/settings.json`](.claude/settings.json) | Permission allowlist, `ask` on `git push`, a gofmt-on-edit hook, worktree base, enabled plugins |
| [`.claude/rules/algorithm.md`](.claude/rules/algorithm.md) | Encoding rules, loaded only when working in `internal/spectre/` |
| [`.claude/skills/verify/`](.claude/skills/verify/SKILL.md) | The repo's definition of "verified": `make check` and `make dist` |
| [`.claude/agents/reviewer.md`](.claude/agents/reviewer.md) | Read-only reviewer for every PR; checks the diff against [`CODING_STANDARDS.md`](CODING_STANDARDS.md) |

These stay out of git: `.claude/settings.local.json`, `CLAUDE.local.md` and `.claude/worktrees/`.

### Branches and worktrees

- Claude works on a topic branch, the same as anyone else, and commits only when asked.
- **Parallel work goes in worktrees,** one per task: `claude --worktree <name>` for a parallel session, or `isolation: "worktree"` for a subagent. Both create worktrees under `.claude/worktrees/` (gitignored, and skipped by `./...` because Go ignores dot-directories).
- `worktree.baseRef` is `head`, so new worktrees start from the current branch rather than `origin/main`. That way subagents see unpushed work on the feature branch they're helping with.
- Worktree branches come out named `worktree-<name>`. Rename one to the `<type>/<slug>` scheme before pushing it.
- Clean up with `git worktree list` and `git worktree remove <path>`. Worktrees created by non-interactive runs (`claude -p --worktree`) aren't removed automatically.

### Recommended plugins and skills

| Plugin | Status | Why |
|---|---|---|
| [`mattpocock-skills`](https://github.com/mattpocock/skills) (`claude-plugins-official`) | Enabled in `.claude/settings.json` | `tdd` for vector-driven work, `domain-modeling` for `GLOSSARY.md` and ADRs, `code-review`, `pr`, `diagnosing-bugs`, `grilling` |
| `gopls-lsp` (`claude-plugins-official`, by Anthropic) | Recommended | Live Go diagnostics and go-to-definition. It needs `gopls` on `PATH` (`go install golang.org/x/tools/gopls@latest`). |
| Built in: `/code-review`, `/security-review` | Use on demand | A fresh-context review of a branch or PR |

We left out:
- `superpowers`, a full process framework that overlaps `mattpocock-skills`. Running both gives conflicting instructions.
- `commit-commands` and the `code-review` plugin, which duplicate built-in commands.

Any plugin runs code with your user privileges, so read one before installing it. A listing in the official marketplace doesn't mean Anthropic wrote or reviewed it. The evaluation behind these choices is in [`docs/research/claude-code-agent-workflow.md`](docs/research/claude-code-agent-workflow.md).
