# Agent-based development with Claude Code: workflow for spectre-go

> **Dated background (2026-11-29), superseded in parts.** Where it disagrees with the repo, the repo wins:
> - **Build:** Docker, `.dockerignore` and Docker forms of checks → plain Go (ADR 0007).
> - **Review:** `vector-reviewer` → `.claude/agents/reviewer.md`, applying `CODING_STANDARDS.md`.
> - **Name:** `spectre-go` → ghostly (ADR 0009).
> - **Versions and counts:** go stale; the repo's config is authoritative.

Researched 2026-11-29 against the live Claude Code docs (code.claude.com, which now carries the docs that used to be at docs.anthropic.com), the `anthropics/*` GitHub repos, the claude.com plugin directory, and git-scm.com. Docs version references (v2.1.x) are the ones the pages cite. Star and install counts are as of the research date.

## Summary: recommendations for this repo

1. **Make the first commit before anything else.** Worktrees need at least one commit ([common-workflows](https://code.claude.com/docs/en/common-workflows.md#run-parallel-sessions-with-worktrees)). Commit `CLAUDE.md`, `.gitignore` and `.dockerignore` directly on `main`. That is the only direct-to-main commit. Everything after it goes through topic branches and PRs.
2. **One topic branch per change, forked from `main`** ([gitworkflows](https://git-scm.com/docs/gitworkflows)). Name branches `<type>/<slug>`, for example `feat/v3-derivation`, `test/vectors`, `fix/v1-counter`, `build/docker-static`. This is a local convention: no primary source mandates a branch naming scheme.
3. **Commits must be small, logical and green** (each one passes the tests), with a summary line of about 50 characters in the imperative, a blank line, and a body wrapped at about 72 characters. Run `git diff --check` before committing ([Pro Git, Commit Guidelines](https://git-scm.com/book/en/v2/Distributed-Git-Contributing-to-a-Project)). A commit that touches derivation code must pass the full vector suite.
4. **Claude commits and pushes only when asked, and never to `main`.** Enforce this with branch protection on GitHub (the last word, per [best-practices](https://code.claude.com/docs/en/best-practices.md#deterministic-and-non-deterministic-instructions)) and an `ask` rule on `git push`.
5. **Add a project `verify` skill** at `.claude/skills/verify/SKILL.md` that runs `go vet`, `go test ./...` (including the vectors) and the Docker build. Claude Code then tells Claude to run it before each commit (v2.1.286+; [skills](https://code.claude.com/docs/en/skills.md#run-your-checks-before-each-commit)).
6. **Use worktrees for parallel work** (`claude -w <name>`, or subagents with `isolation: worktree`). Add `.claude/worktrees/` to `.gitignore` ([worktrees](https://code.claude.com/docs/en/worktrees.md#start-claude-in-a-worktree)), and also to `.dockerignore`, so that worktree copies don't end up in the Docker build context.
7. **Set `"worktree": {"baseRef": "head"}`** if subagents should build on the current feature branch. The default (`fresh`) branches from `origin/HEAD`, so subagents would not see unpushed work ([worktrees](https://code.claude.com/docs/en/worktrees.md#choose-the-base-branch)).
8. **Keep `CLAUDE.md` short (under 200 lines)** and limited to what Claude can't derive from the code: exact build and test commands, the "don't fix" version quirks, the secrecy rule, and decisions. The current file passes this test. Add the exact commands once they exist ([memory](https://code.claude.com/docs/en/memory.md#write-effective-instructions), [best-practices](https://code.claude.com/docs/en/best-practices.md#keep-claudemd-short)).
9. **Put hard rules in hooks or deny rules, not in CLAUDE.md:**
   - a `PostToolUse` hook that runs `gofmt -w` on edited `.go` files;
   - a `Stop` hook that runs `go vet` and `go test` only when Go files changed ([best-practices](https://code.claude.com/docs/en/best-practices.md#enforce-the-rules-that-cant-have-exceptions)).
10. **Commit to the repo:** `.claude/settings.json`, `.claude/agents/`, `.claude/skills/`, `.claude/rules/`, `CLAUDE.md`. **Keep out of the repo:** `.claude/settings.local.json`, `CLAUDE.local.md`, `.claude/worktrees/` ([claude-directory](https://code.claude.com/docs/en/claude-directory.md#file-reference)).
11. **Add one read-only reviewer subagent** (`tools: Read, Grep, Glob`) that checks diffs against the vectors and spec, and looks for secrets leaking into logs or errors. Don't build out a fleet of agents.
12. **Plugins:** keep `mattpocock-skills` and add `gopls-lsp` (Anthropic-maintained; needs `gopls` on PATH). Skip `superpowers`, `commit-commands`, and the `code-review` plugin, because they overlap with mattpocock-skills or with built-in commands. The bundled `/code-review` and `/security-review` already cover review on demand.
13. **Prerequisites:** hooks and skills that call `go` should no-op cleanly when Go is absent, because Docker is the only required tool. `/ship` needs `gh` 2.63+ ([ship-command](https://code.claude.com/docs/en/ship-command.md#prerequisites-for-ship-and-steward)).

---

## 1. Git workflow

### What the sources say

- **Topic branches:** "Make a side branch for every topic (feature, bugfix, …). Fork it off at the oldest integration branch that you will eventually want to merge it into." ([gitworkflows](https://git-scm.com/docs/gitworkflows)). Here, that integration branch is `main`.
- **Separate changes:** "split your changes into small logical steps, and commit each of them. They should be consistent, working independently of any later commits, pass the test suite" ([gitworkflows](https://git-scm.com/docs/gitworkflows)).
- **Commit messages:** a summary line of "no more than about 50 characters", then a blank line, then the body. Write in the imperative ("Fix bug", not "Fixed bug"), wrap at about 72 characters, and run `git diff --check` for whitespace errors ([Pro Git 5.2](https://git-scm.com/book/en/v2/Distributed-Git-Contributing-to-a-Project)).
- **Branch naming:** git-scm gives no convention. `gitworkflows` only shows `ai/topic_in_next1`-style examples, which is not a rule. The only hard constraints are those of `git check-ref-format`. Claude Code's own default for worktree branches is `worktree-<name>` ([worktrees](https://code.claude.com/docs/en/worktrees.md#start-claude-in-a-worktree)).
- **Claude's built-in git behaviour:** Claude Code puts its own commit and PR instructions in the Bash tool description, along with a git status snapshot. Both can be removed with `includeGitInstructions: false` ([settings-reference](https://code.claude.com/docs/en/settings-reference.md#includegitinstructions)). In this session, those instructions said: "Commit or push only when the user asks. If on the default branch, branch first." The docs confirm that the instructions exist, but I took the wording from the live tool description, not from a docs page.
- **Attribution:** commits get a `Co-Authored-By` trailer by default. Change it with `attribution.commit` and `attribution.pr` (`includeCoAuthoredBy` has been deprecated since v2.0.62). A CLAUDE.md rule about attribution takes precedence ([settings-reference](https://code.claude.com/docs/en/settings-reference.md#attribution)).
- **PR flow:** with `gh` signed in, Claude opens PRs and reads review comments without further setup ([best-practices](https://code.claude.com/docs/en/best-practices.md#connect-the-tools-claude-needs)). `claude --from-pr <n>` finds the sessions linked to a PR ([common-workflows](https://code.claude.com/docs/en/common-workflows.md#create-pull-requests)).
  - **`/ship`** (v2.1.330+, `gh` 2.63+, git 2.38+) commits, pushes and opens the PR, reviews it, and then "watches" CI and review comments. On the default branch it creates a new branch first. It proceeds without a confirmation prompt and never merges. During a watch it blocks merge, approve, auto-merge and force-push. A `deny` on `Bash(git push *)` stops any watch from starting, and an `ask` on `Bash(git push *)` doesn't match the watch's `git -c core.hooksPath=/dev/null push` form ([ship-command](https://code.claude.com/docs/en/ship-command.md)).
  - **`/steward`** watches a PR that is already open.
- **Who has the last word:** "Branch protection, a person who approves the merge" sits in the deterministic column ([best-practices](https://code.claude.com/docs/en/best-practices.md#deterministic-and-non-deterministic-instructions)). For unattended or cloud runs, the docs say to protect `main` with a branch rule the task can't bypass ([best-practices](https://code.claude.com/docs/en/best-practices.md#start-runs-on-a-schedule-or-an-event)).
- **Checkpoints:** checkpoints don't track changes made through Bash and "work alongside git rather than replacing it" ([best-practices](https://code.claude.com/docs/en/best-practices.md#steer-the-session)). Commit often on the topic branch.

### Recommended flow for this repo

1. `main` stays green and protected on GitHub: require a PR and passing CI (`go test ./...` plus the Docker build), and disallow force-pushes.
2. Per task: `claude -w feat-v3` (or `git switch -c feat/v3-derivation`). Before pushing, rename the auto-created `worktree-feat-v3` branch to the convention with `git branch -m feat/v3-derivation`.
3. Work test-first (mattpocock `tdd` skill). Commit at each green step. Squash fixups before the PR if they are noise. gitworkflows: "It is always easier to squash a few commits together than to split one big commit".
4. Review the change with fresh eyes: the bundled `/code-review` runs in a subagent that never saw the conversation ([code-review-local](https://code.claude.com/docs/en/code-review-local.md)), or use the mattpocock `code-review` skill. Ask for evidence (the command and its output), not "tests pass" ([best-practices](https://code.claude.com/docs/en/best-practices.md#give-claude-a-check-to-run)).
5. Write the PR body with the mattpocock `pr` skill, or let `/ship` do it. Merge strategy (squash vs merge commit) is a team choice; the sources don't settle it.

---

## 2. Git worktrees

### Mechanics (from [worktrees](https://code.claude.com/docs/en/worktrees.md) unless noted)

- **Creating a worktree:** `claude --worktree <name>` (or `-w`) creates `.claude/worktrees/<name>/` on a new branch `worktree-<name>`. Interactive runs need workspace trust first.
  - Claude can also create one mid-session with the `EnterWorktree` tool ("work in a worktree"). Moving to a path outside `.claude/worktrees/` always prompts.
  - Both tools disappear if `permissions.blockWritesOutsideWorkingDirectories` is on.
- **Subagents:** use `isolation: worktree` in the agent's frontmatter, or ask Claude to "use worktrees for your agents". The Agent tool also accepts `isolation: "worktree"` per call, for forks too ([sub-agents](https://code.claude.com/docs/en/sub-agents.md)). You can gate this with the permission rule `Agent(isolation:worktree)` ([permissions](https://code.claude.com/docs/en/permissions.md)).
- **Base branch:** the default is `worktree.baseRef: "fresh"`, which branches from the remote default branch (`origin/HEAD`, fetched if it's more than 24h old). With `"head"`, it branches from the current local HEAD. You can't name a specific branch; use `git worktree add` for that.
  - This applies to subagent worktrees too. With the default, **a subagent doesn't see your unpushed feature-branch commits.**
  - `claude -w "#123"` branches from a PR.
- **Isolation is enforced:** while a session is isolated, Claude Code blocks edits to the main checkout, commands whose working directory is the main checkout, and git redirects such as `git -C`, `GIT_DIR`, or `cd` into the main checkout. It doesn't track what a `cp` or a redirect writes.
- **What worktrees share with the main checkout:**
  - `.git`.
  - Project-scoped plugins.
  - "Don't ask again" approvals, which are saved to the **main checkout's** `.claude/settings.local.json`.
  - Untracked `.claude/skills`, `agents` and `commands`, which are read through from the main checkout.
  - A gitignored `CLAUDE.local.md` exists only in the worktree where you created it. To share personal notes across worktrees, import them from a file in your home directory with `@~/...` ([memory](https://code.claude.com/docs/en/memory.md#import-additional-files)).
- **Hooks in worktrees:** `${CLAUDE_PROJECT_DIR}` stays at the original project root, and the `cwd` field in the hook's input JSON follows the worktree. **A hook that runs `go test` must `cd` to the `cwd` from its input**, or it tests the main checkout.
- **Subagent context:** a subagent in its own worktree gets its CLAUDE.md and rules from the main conversation, not from the worktree's branch.
- **Gitignored files** (for example `.env`) aren't present in a new worktree. List the ones you need in `.worktreeinclude`. For large directories, use `worktree.symlinkDirectories`. Go's shared module cache under `GOMODCACHE` makes this unnecessary here.
- **Cleanup:**
  - On exit from an interactive session, a clean, unnamed worktree is removed automatically, branch included. Otherwise Claude prompts. Gitignored files don't count as work and can be lost.
  - Subagent and background worktrees are swept once they're older than `cleanupPeriodDays` and hold no work.
  - `claude -p --worktree` runs are never cleaned up. Remove them with `git worktree remove` (run `git worktree unlock` first if it's locked).
  - git refuses to remove an unclean worktree without `--force`, needs `--force` twice for a locked one, and `git worktree prune` cleans up stale metadata ([git-worktree](https://git-scm.com/docs/git-worktree)).
- **Alternatives:** manual worktrees with `git worktree add ../spectre-go-x -b feat/x` work too, and are the way to start from an existing branch. Agent teams do *not* isolate teammates in worktrees ([agents](https://code.claude.com/docs/en/agents.md)). `/batch` splits one change across 5 to 30 worktree subagents ([best-practices](https://code.claude.com/docs/en/best-practices.md#run-sessions-in-parallel)).

### Implications for this repo

- `.gitignore`: add `.claude/worktrees/`.
- `.dockerignore`: add `.claude/` and `.git/`. Worktrees live inside the repo directory, so without this a `docker build .` sends every worktree copy as build context. This is my own inference from how Docker build contexts work, and it isn't covered in the Claude docs.
- `go test ./...` from the main checkout ignores `.claude/`, because the go tool ignores directories that start with `.` ([cmd/go package patterns](https://pkg.go.dev/cmd/go#hdr-Package_lists_and_patterns)).
- Good candidates for parallel work: separate algorithm versions, the CLI layer vs derivation core, the Docker build. Don't parallelize edits to the same derivation file.

---

## 3. CLAUDE.md

- **Locations and load order:**
  - Managed policy, then `~/.claude/CLAUDE.md`, then `./CLAUDE.md` or `./.claude/CLAUDE.md`, then `./CLAUDE.local.md` (personal; gitignore it). All of them are concatenated, not overridden. Files nearer the working directory are read last, and `CLAUDE.local.md` comes after `CLAUDE.md` at each level.
  - Subdirectory CLAUDE.md files load on demand, when Claude touches files in that directory.
  - The project-root file is re-injected after `/compact`.
  - Source: [memory](https://code.claude.com/docs/en/memory.md#how-claude-md-files-load).
- **Size:** "target under 200 lines per CLAUDE.md file". Imports help organize content but don't reduce its context cost. Files over 4 MiB are skipped. On-demand files have per-file character caps (150k characters on current 1M-context models) ([memory](https://code.claude.com/docs/en/memory.md#write-effective-instructions)).
- **Content test:** "Could it find this by reading the code? Would it actually go and look? If both are yes, leave it out." What to include: exact test, typecheck and lint commands (including how to run a single test), places where the code is misleading, decisions that aren't in the repo, and anything you've had to correct twice ([best-practices](https://code.claude.com/docs/en/best-practices.md#keep-claudemd-short)).
- **Emphasis:** don't add IMPORTANT or ALL-CAPS. Current models over-apply emphasized rules. If a rule can't bend, make it a hook ([best-practices "What you can stop doing"](https://code.claude.com/docs/en/best-practices.md#what-you-can-stop-doing)).
- **Imports:** `@path` imports resolve relative to the importing file and can nest up to 4 hops. Wrap a path in backticks to mention it without importing it. Imports from outside the repo trigger a one-time approval ([memory](https://code.claude.com/docs/en/memory.md#import-additional-files)).
- **Path-scoped rules:** files in `.claude/rules/*.md` with `paths:` frontmatter load only when Claude works on matching files. Use these for rules that apply to part of the codebase ([memory](https://code.claude.com/docs/en/memory.md#path-specific-rules)). Candidate: a rule scoped to the derivation package that lists the v0–v3 quirks.
- **AGENTS.md:** Claude reads `AGENTS.md` only if there's no CLAUDE.md or CLAUDE.local.md. Adding a `CLAUDE.local.md` suppresses `AGENTS.md`. To share one file across tools, import `@AGENTS.md` from CLAUDE.md ([memory](https://code.claude.com/docs/en/memory.md#agents-md)). This isn't needed here unless other agents join.
- **Tools:**
  - `/init` and `/doctor` (suggests cuts).
  - `/doctor prompt-audit` (v2.1.283+) finds stale or conflicting instructions.
  - `/context all` confirms what loaded.
  - Auto memory (`~/.claude/projects/<repo>/memory/`) is machine-local and shared across worktrees.
  - Source: [memory](https://code.claude.com/docs/en/memory.md).
- **Subagents:** non-fork subagents load the CLAUDE.md hierarchy, but Explore, Plan and web-fetch skip it ([sub-agents](https://code.claude.com/docs/en/sub-agents.md#what-loads-at-startup)). Restate critical rules, such as "no secrets in output", in the delegation prompt when you hand work to those agents.
- **Sources disagree on layout:** memory.md lists "project layout" as fitting content. best-practices.md says to stop describing "architecture and file layout" because Claude reads the repo. The newer, more specific guidance is best-practices, and `/doctor` also cuts layout. Follow it: describe layout only where it misleads.
- **For this repo:** the existing CLAUDE.md (about 25 lines) fits the guidance well. Add a `## Commands` block with exact commands as soon as they exist: `go test ./...`, a single-test example such as `go test ./internal/... -run TestVectors/v3`, the Docker build command, and the vector-file location.

---

## 4. `.claude/` project config

### Settings files and what to commit

| File | Commit? | Notes |
|---|---|---|
| `.claude/settings.json` | yes | Team permissions, hooks, `enabledPlugins`, `worktree`. Its `allow` rules and hooks take effect only after each person accepts workspace trust. `deny` and `ask` rules apply immediately ([permissions](https://code.claude.com/docs/en/permissions.md#project-allow-rules-and-workspace-trust)) |
| `.claude/settings.local.json` | no | Personal. "Don't ask again" approvals land here. Claude Code adds `**/.claude/settings.local.json` to your *global* git excludes the first time it writes the file. If you create it by hand, gitignore it yourself ([settings](https://code.claude.com/docs/en/settings.md#keep-personal-settings-out-of-a-repository)). Precedence: local > project > user. Lists such as `permissions.allow` merge across files |
| `CLAUDE.local.md` | no | Add to `.gitignore` ([memory](https://code.claude.com/docs/en/memory.md)) |
| `.claude/agents/`, `.claude/skills/`, `.claude/rules/`, `.mcp.json`, `.worktreeinclude` | yes | [claude-directory file reference](https://code.claude.com/docs/en/claude-directory.md#file-reference) |
| `.claude/commands/` | yes (legacy) | Commands have been merged into skills. Use `.claude/skills/<name>/SKILL.md` for new work ([skills](https://code.claude.com/docs/en/skills.md)) |
| `.claude/worktrees/` | no | gitignore it |

Add `"$schema": "https://json.schemastore.org/claude-code-settings.json"` to get editor validation. The schema can lag the CLI ([settings](https://code.claude.com/docs/en/settings.md#edit-a-settings-file)).

### Permissions

- **Syntax:** `Bash(go test *)`. The space before `*` matters, and the form also matches bare `go test`. `:*` is equivalent.
- **Compound commands:** these are split at `&&`, `;`, `|` and similar, and every part must be allowed.
- **Wrappers:** `timeout`, `nice` and similar are stripped before matching. `docker exec` and similar runners are not, so `Bash(docker run *)` would allow anything inside the container.
- **Deny is not a sandbox:** deny rules don't catch `/usr/bin/curl` or `sh -c '…'`. Use the sandbox for real boundaries.
- Source: [permissions](https://code.claude.com/docs/en/permissions.md#bash).
- **Defaults:** interactive sessions start in **auto mode**, where a classifier approves routine actions and blocks force-pushes, `curl | bash`, production deploys and similar. Never-rules still belong in `deny` rules or hooks ([best-practices](https://code.claude.com/docs/en/best-practices.md#change-the-permission-mode)). `autoMode` config is ignored in project settings, so it goes in `~/.claude/settings.json`.
- **Reducing prompts:** `/fewer-permission-prompts` builds a read-only allowlist from your transcripts.
- **Keep the enforced set small:** "If you ever find yourself at forty of them, most are probably preferences" ([best-practices](https://code.claude.com/docs/en/best-practices.md#choose-who-a-rule-applies-to)).

### Hooks

- **Events used here:** a `PostToolUse` hook with matcher `Edit|Write` receives `tool_input.file_path`, which is always an absolute path. A `Stop` hook that exits 2 sends its stderr back to Claude and blocks the stop, up to 8 times in a row (`CLAUDE_CODE_STOP_HOOK_BLOCK_CAP`) ([best-practices](https://code.claude.com/docs/en/best-practices.md#enforce-the-check-with-a-stop-hook), [hooks-guide](https://code.claude.com/docs/en/hooks-guide.md#auto-format-code-after-edits)).
- **Filtering:** the `if` field (permission syntax) narrows when a hook runs. To catch files rewritten through Bash, use a `FileChanged` hook ([hooks-guide](https://code.claude.com/docs/en/hooks-guide.md)).
- **Limits:** command hooks time out after 10 minutes. `Stop` fires at the end of *every* response, not only when a task finishes ([hooks-guide limitations](https://code.claude.com/docs/en/hooks-guide.md#limitations)), so make it cheap and conditional.
- **Determinism:** only `command`, `http` and `mcp_tool` hooks are deterministic. `prompt` and `agent` hooks are model judgments ([best-practices](https://code.claude.com/docs/en/best-practices.md#enforce-steps-with-hooks)).

Suggested `.claude/settings.json` (a starting point, not yet tested here):

```json
{
  "$schema": "https://json.schemastore.org/claude-code-settings.json",
  "permissions": {
    "allow": ["Bash(go test *)", "Bash(go vet *)", "Bash(go build *)", "Bash(gofmt *)", "Bash(go mod tidy)", "Bash(docker build *)"],
    "ask": ["Bash(git push *)"]
  },
  "worktree": { "baseRef": "head" },
  "enabledPlugins": {
    "mattpocock-skills@claude-plugins-official": true,
    "gopls-lsp@claude-plugins-official": true
  },
  "hooks": {
    "PostToolUse": [{ "matcher": "Edit|Write", "hooks": [{ "type": "command",
      "command": "f=$(jq -r '.tool_input.file_path'); case \"$f\" in *.go) command -v gofmt >/dev/null && gofmt -w \"$f\";; esac; exit 0" }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/go-check.sh" }] }]
  }
}
```

Notes on this config:

- **`go-check.sh`** should:
  1. read `cwd` from stdin JSON with `jq -r .cwd` and `cd` there, so it works in worktrees;
  2. `exit 0` if there's no `go.mod`, if `go` isn't installed, or if `git status --porcelain -- '*.go' go.mod go.sum` is empty;
  3. otherwise run `go vet ./... 1>&2 && go test ./... 1>&2 || exit 2`.

  Because test output goes back to Claude, the CLAUDE.md "no secrets in test output" rule matters. The official vectors are public, so they're safe.
- **`goimports`** is optional and needs its own `go install`. `gofmt` ships with Go.
- **`ask` on `git push`** keeps pushes deliberate, and doesn't block `/ship`'s own push or a watch (see §1). Use `deny` instead only if you never want `/ship` watches.

### Custom subagents (`.claude/agents/*.md`)

- **Required fields:** `name` and `description`. Useful optional fields: `tools` (an allowlist that Claude Code enforces), `disallowedTools`, `model` (`haiku` for simple jobs), `isolation: worktree`, `memory`, `effort`, `maxTurns`, `omitClaudeMd`, `skills` (preload). Unknown fields are silently ignored. Project agents outrank user agents, and both outrank plugin agents ([sub-agents](https://code.claude.com/docs/en/sub-agents.md#frontmatter-reference)).
- **Cost:** subagents cost tokens and add no intelligence. They pay off for parallel work, for keeping noisy output out of the main context, for independent review, and for running with restricted tools ([best-practices](https://code.claude.com/docs/en/best-practices.md#know-what-subagents-cost)).
- **Suggested agent:** `.claude/agents/vector-reviewer.md` with `tools: Read, Grep, Glob`. Its prompt: "Compare the diff against the Spectre test vectors and the per-version quirks; flag any derivation change without vector coverage; flag any path where a primary password, user key or site key could reach logs, errors, panics or test output. Report correctness gaps only; skip style." The "skip style" line follows [best-practices](https://code.claude.com/docs/en/best-practices.md#review-against-your-spec).
- **Optional agent:** an implementer with `isolation: worktree` for per-version work that runs in parallel.

### Project skills (`.claude/skills/<name>/SKILL.md`)

- **`verify`:** if a project skill named `verify` (or `simplify`) exists and Claude is allowed to invoke it, Claude Code's commit instructions tell Claude to run it before each commit, except for docs-only or test-only changes (v2.1.286+). Write it with the exact `go vet` / `go test` / Docker build steps. You can also let the bundled `/verify` record one ([skills](https://code.claude.com/docs/en/skills.md#run-your-checks-before-each-commit)).
- **`release`:** use `disable-model-invocation: true` so it runs only when you type `/release`. It builds the static binary via Docker, tags it, and pushes the tag ([best-practices](https://code.claude.com/docs/en/best-practices.md#put-team-procedures-in-skills)).
- **Context cost:** skills cost little until they're used, because only the name and description sit in context ([best-practices](https://code.claude.com/docs/en/best-practices.md#put-team-procedures-in-skills)). Multi-step procedures belong in skills, not in CLAUDE.md ([memory](https://code.claude.com/docs/en/memory.md#when-to-add-to-claudemd)).

---

## 5. Plugins, skills and marketplaces

### Marketplaces ([anthropic-marketplaces](https://code.claude.com/docs/en/plugins/anthropic-marketplaces.md))

- **`claude-plugins-official`** ([anthropics/claude-plugins-official](https://github.com/anthropics/claude-plugins-official), about 48.6k stars) is added automatically. Note: **"Most of what it lists comes from partners and other authors rather than from Anthropic."** Being listed is not the same as Anthropic maintaining it. The catalog had 317 entries on 2026-11-29 (from `.claude-plugin/marketplace.json`).
- **`claude-community`** ([anthropics/claude-plugins-community](https://github.com/anthropics/claude-plugins-community), about 5.0k stars) holds third-party plugins submitted by their authors. You have to add it yourself.
- **Topic marketplaces:**
  - `anthropics/skills` (marketplace name `anthropic-agent-skills`; about 202k stars) holds the Agent Skills spec plus document and example skills (docx, pdf, pptx, xlsx, skill-creator, mcp-builder, webapp-testing, …). It's marked "for demonstration and educational purposes" ([README](https://github.com/anthropics/skills)), and there's nothing Go-specific in it.
  - `anthropics/knowledge-work-plugins`.
- **Deprecated:** the `claude-code-plugins` marketplace in `anthropics/claude-code` is deprecated.
- **Trust:** a plugin "can execute arbitrary code on your machine with your user privileges". Its hooks, monitors, MCP servers and LSP servers run outside the sandbox, and auto-update can change files after you've reviewed them ([plugins/security](https://code.claude.com/docs/en/plugins/security.md)).
- **Team sharing:** project-scope installs write `enabledPlugins` to `.claude/settings.json`. Each collaborator still runs `claude plugin install <p>@<m> --scope project` once per clone ([plugins/install](https://code.claude.com/docs/en/plugins/install.md#choose-an-install-scope)).

### Adoption evidence and fit for a Go CLI

Installs come from the plugin pages on claude.com (`claude.com/plugins/<name>`). Stars come from the GitHub API. Both are as of 2026-11-29.

| Plugin | Maintainer | Installs | Fit for this repo |
|---|---|---|---|
| `gopls-lsp` | Anthropic | 41,639; page shows "Anthropic verified" | **Install.** Gives Claude live diagnostics and go-to-definition ([code-intelligence](https://code.claude.com/docs/en/plugins/code-intelligence.md); recommended in [best-practices](https://code.claude.com/docs/en/best-practices.md#connect-the-tools-claude-needs)). Needs `go install golang.org/x/tools/gopls@latest` and `$HOME/go/bin` on PATH ([README](https://github.com/anthropics/claude-plugins-official/tree/main/plugins/gopls-lsp)) |
| `mattpocock-skills` | Matt Pocock (third party, listed in the official marketplace; source `mattpocock/skills`) | 1,745; repo has about 335k stars | **Keep.** It covers TDD, grilling, domain modelling, code review and PR writing |
| `superpowers` | obra (third party, listed) | 1,009,371; repo about 330k stars | **Skip.** Its brainstorm, TDD, subagent-driven development and review overlap heavily with mattpocock-skills, and two competing process frameworks will give conflicting instructions (my judgment) |
| `code-review` | Anthropic | 438,525 | Skip for now. The bundled `/code-review` and the mattpocock `code-review` skill already cover it |
| `commit-commands` | Anthropic | 171,244 | Skip. Its `/commit` duplicates Claude's built-in commit instructions and `/ship` |
| `pr-review-toolkit` | Anthropic | 114,856 | Optional, once PRs are routine |
| `code-simplifier` | Anthropic | 346,763 | Optional. A bundled `/simplify` exists too |
| `claude-md-management` | Anthropic | 287,247 | Optional. Overlaps with `/doctor prompt-audit` |
| `claude-code-setup` | Anthropic | 195,067 | One-off and read-only. Recommends hooks, skills and MCP servers for a repo, which is cheap to try once code exists |
| `hookify` | Anthropic | 60,376 | Optional. Writing hooks by prompt ("write a hook that…") already works ([best-practices](https://code.claude.com/docs/en/best-practices.md#enforce-steps-with-hooks)) |
| `security-guidance` | Anthropic | 241,800 | **Probably skip.** It targets web vulnerability classes (XSS, SSRF, …), sends the diff to an Opus call at the end of every turn, and needs Python ([README](https://github.com/anthropics/claude-plugins-official/tree/main/plugins/security-guidance)). For a crypto CLI, the on-demand `/security-review` and the custom vector/secret reviewer fit better |
| `context7` | Upstash (MCP server) | 417,801; repo about 65.6k stars | Optional. Go stdlib and `x/crypto` are stable and well known, and MCP servers add context to every session ([best-practices](https://code.claude.com/docs/en/best-practices.md#connect-the-tools-claude-needs)) |

The listing page `claude.com/marketplace/plugins` marked superpowers, code-review, context7, code-simplifier, commit-commands, pr-review-toolkit, feature-dev, security-guidance, claude-md-management and claude-code-setup as "Anthropic verified". So "verified" also covers third-party plugins such as superpowers and context7, and it doesn't mean Anthropic maintains them.

Community curation such as `hesreallyhim/awesome-claude-code` (about 59k stars) and `wshobson/agents` (about 43k stars) is not reviewed by Anthropic. I didn't evaluate them.

---

## Unverified / open questions

- **Wording of the built-in git instructions** ("commit or push only when asked; branch first on the default branch"): taken from this session's live Bash tool description, not from a docs page. It can change between versions.
- **Install counts vs stars:** mattpocock-skills shows 1,745 installs against about 335k GitHub stars. The likely reasons (recent listing in the official marketplace, installs through other channels) are unconfirmed. Install counts were scraped from page HTML and may lag, and the per-plugin "Anthropic verified" status was confirmed on a page only for gopls-lsp.
- **Docker-only contributors:** with no local Go toolchain, hooks and the `verify` skill have to go through Docker (`make check`). Allowlisting `Bash(docker run *)` would be a broad grant, so this repo allowlists `docker build *` and `make` targets instead.
- **`.dockerignore` and worktrees:** the claim that `.claude/worktrees/` would enter the build context comes from general Docker behaviour, not a Claude doc. Confirm it with `docker build` once a Dockerfile exists.
- **`worktree.baseRef: "head"`** also changes `claude -w`, so new sessions start from whatever branch is checked out rather than `main`. If you prefer fresh-from-main sessions, set it per session or only in `settings.local.json`.
- **Docs version gates** (v2.1.286 for the `verify` skill, v2.1.330 for `/ship`, and others): check `claude --version` before relying on them.
- **Merge strategy** (squash vs merge commits) and **Conventional Commits:** neither git-scm nor the Claude docs prescribe either. They're a team choice.
- **Not covered:** CI integration with Claude (`anthropics/claude-code-action`, [github-actions](https://code.claude.com/docs/en/github-actions.md)), and sandbox mode combined with Docker.
