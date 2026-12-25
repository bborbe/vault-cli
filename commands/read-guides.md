---
description: Read all vault-cli + vault writing guides for context before working
allowed-tools: Read, Glob, WebFetch, Bash(vault-cli:*), Bash(ls:*), Bash(go:*)
---

Read all vault-cli docs and vault writing guides to build full context. Use this before creating/editing tasks, goals, objectives, themes, or visions.

## Step 1: Read vault-cli docs

Use Bash to list docs (Glob does NOT expand `~`):
```
ls ~/code/vault-cli/docs/*.md
```

Read every file listed. These are the CLI-only docs:

- `development-patterns.md`, `dod.md`, `releasing-vault-cli.md` — tooling internals
- `output-formatting.md`, `page-index.md`, `work-on-session-lifecycle.md` — terminal report conventions, index internals, session lifecycle

Also Read `~/code/vault-cli/CLAUDE.md` if present — project-specific instructions.

The vault-system writing guides live in the `bborbe/vault` library, not in this repo — in the pinned `github.com/bborbe/vault` module (`v0.3.1` in `go.mod`). List them from any directory (the module must be downloaded — `go mod download github.com/bborbe/vault` populates the cache):
```
ls "$(go env GOMODCACHE)/github.com/bborbe/vault@v0.3.1/docs/"*.md
```

Read every file listed. These include:

- `goal-writing.md` — canonical goal structure, Non-goals convention, Goal Scope Fit smells
- `task-writing.md` — canonical task structure, Out-of-Scope convention, scope-check smells
- `objective-writing.md`, `theme-writing.md`, `vision-writing.md` — the other three hierarchy writing guides
- `daily-notes.md`, `park-watches.md`, `session-liveness.md`, `a2a-default-cluster.md`, `worker-manager-launchers.md`, `baseline-file.md` — vault-system contracts

## Step 2: Read vault hierarchy writing guides

Read these from the Personal vault (`~/vaults/private-personal/50 Knowledge Base/`) for vault-specific examples:

- `Vision Writing Guide.md`
- `Theme Writing Guide.md`
- `Objective Writing Guide.md`
- `Goal Writing Guide.md` (vault examples; structural rules in `https://github.com/bborbe/vault/blob/v0.3.1/docs/goal-writing.md`)
- `Task Writing Guide.md` (vault examples; structural rules in `https://github.com/bborbe/vault/blob/v0.3.1/docs/task-writing.md`)
- `Guide Writing Guide.md` (meta — how to write guides)

These provide example-rich context; the vault-cli and `bborbe/vault` docs in step 1 are the canonical structural contracts.

## Step 3: List vault-cli commands

Use Bash to list commands (Glob does NOT expand `~`):
```
ls ~/code/vault-cli/commands/*.md
```

These are the available slash commands (audit-goal, verify-task, defer-task, etc.).

Run `vault-cli --help` and `vault-cli task --help` to confirm current CLI surface.

## Step 4: Summarize

Report:
- **vault-cli workflow rules** — key patterns from docs + CLAUDE.md
- **Hierarchy guides loaded** — one-line per level (vision/theme/objective/goal/task)
- **Available commands** — filenames grouped by function (audit/verify/manage)
- **Confirm readiness to work**
