# vault-cli

[![Go Reference](https://pkg.go.dev/badge/github.com/bborbe/vault-cli.svg)](https://pkg.go.dev/github.com/bborbe/vault-cli)
[![CI](https://github.com/bborbe/vault-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/bborbe/vault-cli/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/bborbe/vault-cli)](https://goreportcard.com/report/github.com/bborbe/vault-cli)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/bborbe/vault-cli)

Go CLI tool for managing Obsidian vault tasks, goals, themes, objectives, visions, and decisions.

## Overview

Fast CRUD operations for Obsidian markdown files (tasks, goals, themes, objectives, visions, decisions) without spawning full Claude Code sessions.

Standalone-usable — local filesystem I/O against an Obsidian vault. No Kubernetes, no cluster. Works against any Obsidian vault that follows the bborbe frontmatter conventions. It opens a Kafka broker connection only when the optional `notification` section of the config file names brokers; with no brokers configured it publishes nothing and connects nowhere.

## Where this fits in the bigger picture

vault-cli is the **operator-side surface** for the bborbe task / agent system:

- Humans use it to CRUD vault tasks directly through the phase-gated lifecycle (`/vault-cli:create-task` → `/vault-cli:work-on-task` → `/vault-cli:plan-task` → `/vault-cli:execute-task` → *work — `/vault-cli:update-task` / `/vault-cli:task-status` / `/vault-cli:next-steps`* → `/vault-cli:sync-progress` → `/vault-cli:complete-task` → `/vault-cli:session-close`)
- [task-orchestrator](https://github.com/bborbe/task-orchestrator) wraps it as the backend of a Kanban / session-launcher UI
- The reference AI agents in [bborbe/agent](https://github.com/bborbe/agent) import `github.com/bborbe/vault/pkg/domain` for the shared vault types
- Manual `/vault-cli:create-task` is one of the ways a task enters the broader Kafka task pipeline

vault-cli reads and mutates the vault that the pipeline materializes. Its only pipeline write is opt-in and narrow: when the config file names brokers, clearing a task's assignee publishes one `agent-escalation` notification into the shared notification core, so a park performed by hand tells the agent side what happened.

End-to-end overview: [From Vault Task to Agent and Back](https://github.com/bborbe/agent/blob/master/docs/task-to-agent-and-back.md).

## Installation

```bash
go install github.com/bborbe/vault-cli@latest
```

## Configuration

Create `~/.config/vault-cli/config.yaml` (XDG-first location; the legacy path `~/.vault-cli/config.yaml` is still read as a fallback when the XDG file is absent):

```yaml
default_vault: personal
vaults:
  personal:
    name: personal
    path: ~/vaults/private-personal
    claude_script: ~/bin/cc-private
    worker_launcher: ~/bin/cc-private-deepseek
    manager_launcher: ~/bin/cc-private-claude
    tasks_dir: "25 Tasks"
    goals_dir: "24 Goals"
    topics_dir: "23 Topics"
    daily_dir: "60 Periodic Notes/Daily"
    excludes:
      - "90 Templates"
      - ".obsidian"
  brogrammers:
    name: brogrammers
    path: ~/vaults/seibert-brogrammers
    tasks_dir: "40 Tasks"
    daily_dir: "60 Periodic Notes/Daily"
```

### Notification (optional)

Clearing a task's assignee — `vault-cli task set "<task>" assignee ""` or `vault-cli task clear "<task>" assignee` — publishes one `agent-escalation` notification into the shared notification core, so a park performed by hand reaches the operator's chat. This is opt-in and off by default: omit the section and vault-cli never opens a broker connection.

```yaml
notification:
  brokers: "broker-1:9092,broker-2:9092"
  topic_prefix: "master"
```

- `brokers` — comma-separated broker addresses. Empty or absent means no publish and no connection attempt.
- `topic_prefix` — the deployment's Kafka topic prefix, the same value the consuming services derive from their branch (`master` in prod, `develop` in dev). A producer that omits it publishes into a topic nothing consumes.

The publish is bounded to a single attempt of five seconds. A failure or an unreachable broker is logged, never fails the command, never changes its exit code or output, and never delays it past that bound.

### Attention store (optional)

When `vault-cli task work-on` resumes a task interactively, it asks the
attention-controller store whether the task's session left an answer that was
never delivered, and injects that answer into the resumed session's first turn
so the task continues instead of re-asking. The read is best-effort: a store
outage is a warning and never blocks the resume.

A non-interactive run (`--mode headless`) also reports a stored answer that no
delivery arm will reach — a `failed` attempt, a `never_attempted` answer past the
five-minute delivery bound, or a `held` card that is closed or past the bound —
as a `⚠️` warning on stdout, and still exits 0.

- `ATTENTION_STORE_URL` — base URL of the attention store. Defaults to
  `http://127.0.0.1:18080`. The client has a 5s timeout.

## Usage

### Global Flags

```bash
--vault <name>       # Use a specific vault (default vault if omitted)
--output plain|json  # Output format (default: plain)
--config <path>      # Custom config file path
```

### task

```bash
vault-cli task list                                # List active tasks (todo + in_progress)
vault-cli task list --status deferred              # Filter by status
vault-cli task list --all                          # Show all tasks
vault-cli task list --assignee alice               # Filter by assignee
vault-cli task list --archived                     # List archived tasks under <tasks_dir>/archive

`task list` omits a task the operator stopped **after** flagging it (`stopped: true`
with `stop_date` newer than `flag_set_at`). A row re-flagged after its stop still
lists. `task get` and every other verb are unchanged.
vault-cli task show "Build vault-cli Go Tool"      # Show full task detail
vault-cli task answer "Build vault-cli Go Tool" --answer 1="<text>"  # Record answers into the task's Open Questions section (repeat --answer per question)
vault-cli task complete "Build vault-cli Go Tool" --reason "..." --gate-successor none  # Mark task as complete
vault-cli task defer "Migrate TaskOrchestrator" +7d     # Defer by relative days
vault-cli task defer "Migrate TaskOrchestrator" monday  # Defer to next weekday
vault-cli task defer "Migrate TaskOrchestrator" 2026-03-01  # Defer to ISO date
vault-cli task update "Build vault-cli Go Tool"    # Update progress from checkboxes
vault-cli task work-on "Build vault-cli Go Tool"   # Mark in_progress; assignee: blank→current_user, equal→no-op, other→preserved+⚠️

vault-cli task get "Build vault-cli Go Tool" status         # Get a frontmatter field
vault-cli task set "Build vault-cli Go Tool" status done --reason "..." --gate-successor none    # Set a frontmatter field
vault-cli task clear "Build vault-cli Go Tool" assignee     # Clear a frontmatter field
vault-cli task append-metrics-session "Build vault-cli Go Tool" <session-id>   # Append one metrics_sessions entry (use this, not set/add/remove)

vault-cli task lint                                # Detect frontmatter issues
vault-cli task lint --fix                          # Auto-fix frontmatter issues
vault-cli task validate "Build vault-cli Go Tool"  # Validate a single task
vault-cli task backfill-identifiers                # Assign task_identifier to tasks missing one

vault-cli task watch                               # Stream file-change events as JSON
vault-cli task search "improve CLI performance"    # Semantic search in tasks
```

### goal

```bash
vault-cli goal list                        # List goals
vault-cli goal lint                        # Detect frontmatter issues
vault-cli goal search "team productivity"  # Semantic search in goals
```

### theme

```bash
vault-cli theme list                       # List themes
vault-cli theme lint                       # Detect frontmatter issues
vault-cli theme search "engineering culture"  # Semantic search in themes
```

### objective

```bash
vault-cli objective list                   # List objectives
vault-cli objective lint                   # Detect frontmatter issues
vault-cli objective search "Q2 goals"      # Semantic search in objectives
```

### vision

```bash
vault-cli vision list                      # List vision items
vault-cli vision lint                      # Detect frontmatter issues
vault-cli vision search "long-term growth" # Semantic search in vision
```

### topic

```bash
vault-cli topic list                                  # List topics
vault-cli topic lint                                  # Detect frontmatter issues
vault-cli topic search "attention routing"            # Semantic search in topics
vault-cli topic show "Attention Routing"              # Show full topic detail
vault-cli topic get "Attention Routing" phase         # Get a frontmatter field
vault-cli topic set "Attention Routing" owner alice   # Set a frontmatter field
vault-cli topic clear "Attention Routing" owner       # Clear a frontmatter field
vault-cli topic add "Attention Routing" tags focus    # Add a value to a list field
vault-cli topic remove "Attention Routing" tags focus # Remove a value from a list field
vault-cli topic complete "Attention Routing"          # Mark a topic as complete
vault-cli topic defer "Attention Routing" +7d         # Defer a topic to a specific date
vault-cli topic work-on "Attention Routing"           # Mark in_progress and start a Claude session
```

### decision

```bash
vault-cli decision list                    # List decisions pending review
vault-cli decision list --reviewed         # Show only reviewed decisions
vault-cli decision list --all              # Show all decisions
vault-cli decision ack "Use PostgreSQL"    # Acknowledge (mark as reviewed)
vault-cli decision ack "Use PostgreSQL" --status accepted  # Ack with status override
```

### search

```bash
vault-cli search "improve performance"          # Search entire vault semantically
vault-cli search "improve performance" --top-k 10  # Return more results
```

### archive

```bash
vault-cli archive cleanup                            # Move eligible finished tasks into dated archive folders
vault-cli archive cleanup --dry-run                  # Print the plan without writing, committing or pushing
vault-cli archive cleanup --vault personal           # A named vault (default_vault when omitted)
vault-cli archive cleanup --output json              # Structured result
vault-cli archive cleanup --max-pages-per-commit 200 --max-pages-per-run 1000 --max-attempts 5
```

`archive cleanup` moves eligible finished task pages to
`<tasks_dir>/archive/YYYY/MM/DD/<name>.md` (UTC folder dates; filename and page
content unchanged). It runs in its own cache clone, never touches the vault
checkout, and commits in batches with `archive: move` messages pushed
fast-forward only.

A vault whose config has no `archive` block, or one with archiving off, prints
`archive: disabled` and exits `0`. A dry run prints one
`would move <name> -> archive/YYYY/MM/DD/<name>.md` line per planned move. A real
run prints `moved=<n> pushes=<n> attempts=<n> elapsed=<s>s` and exits `1` when
any page was skipped.

Archiving must not be switched on for a vault until the vault-api archive-aware
index and every tool fix the compatibility check names are released and
**deployed before** switching the vault on; the agent vault is switched on only
after a measurement on a copy. See [docs/archive.md](docs/archive.md) for the
layout, eligibility rules and rollout precondition.

### log

```bash
vault-cli log append "Some Page" --text "what happened"   # Append a dated entry to the page's log file
vault-cli log tail "Some Page" -n 20                      # Print the newest 20 entries of the page's log
vault-cli log move                                        # Move dated # Progress entries off pages into their log files
vault-cli log move --dry-run                              # Print the entries that would move without writing
vault-cli log move --page "Some Page"                     # Move only the named page (repeatable)
```

Each topic, goal and task page has its own log file at
`logs/<topics|goals|tasks>/<page name> Log.md`, and the page carries the wikilink
`Log: [[<page name> Log]]`. `log append` writes one dated entry
(`- YYYY-MM-DD — <text>`) to the log file and adds the link to the page when missing.
`log tail` prints the newest entries (default 20) by reading only the end of the
file. `log move` moves dated entries written in a page's `# Progress` section into
its log file for the page types switched on in the vault config
(`log.move.topics`, `log.move.goals`, `log.move.tasks`; off by default), and
`--dry-run` prints the plan without writing. Without `--page` only open pages move
(status neither `completed` nor `aborted`; a closed page is skipped and reported
with reason `closed`). `--page <name>` (repeatable) moves only the named pages,
whatever their status; a name that matches no page is an error and nothing moves.
The log path, entry format and the
move rules are in [docs/log-files.md](https://github.com/bborbe/vault/blob/v0.9.0/docs/log-files.md).

### config

```bash
vault-cli config list          # List configured vaults
vault-cli config current-user  # Print the current user
vault-cli config set-baseline personal "60 Baseline.md"  # Point a vault at its baseline file
vault-cli config set-a2a-default-cluster personal nukedev  # Name the cluster this vault's A2A workers default to
```

The path passed to `config set-baseline` is vault-relative — an absolute path, or
one whose cleaned form escapes the vault root, is refused. The value is written
to the named vault's entry in the config file under the key `baseline`;
[docs/baseline-file.md](https://github.com/bborbe/vault/blob/v0.3.1/docs/baseline-file.md) documents the file's frontmatter contract.

`config set-a2a-default-cluster` takes a cluster **name** (`nukedev`, not
`k8s:nukedev`) and writes it under the key `a2a_default_cluster`, which
`config list --output json` then emits for consumers. The name is validated as an
RFC 1123 label on write and never on read; [docs/a2a-default-cluster.md](https://github.com/bborbe/vault/blob/v0.3.1/docs/a2a-default-cluster.md) documents
the contract.

`config list --output json` also emits a vault's resolved `worker_launcher` and
`manager_launcher`, derived from `claude_script` when the keys are unset;
[docs/worker-manager-launchers.md](https://github.com/bborbe/vault/blob/v0.3.1/docs/worker-manager-launchers.md) documents the derivation and the JSON
contract consumers read.

### filename

```bash
vault-cli filename sanitize "Fix Build-Fix Planning: Model Prose"  # Print a Windows-safe filename stem
vault-cli filename sanitize "NUL.txt" --output json                # The same value as JSON
```

`filename sanitize` replaces the characters Windows forbids in a filename
(`: / \ * ? " < > |`), collapses whitespace, trims trailing dots, and protects
the reserved device names. It needs no vault, and its plain output is the bare
name so it can be used in a shell substitution.

Three outcomes change the name you get back. A name made only of removed
characters (or of dots) becomes `Untitled`. The mapping is lossy — `:` becomes
` -`, so `A:B` and `A -B` both yield `A -B`. A name beginning with `-` is passed
after `--`, as in `vault-cli filename sanitize -- "<name>"`, so it is taken as
data rather than a flag.

### rollup

```bash
vault-cli rollup weekly                        # Last complete ISO week, plain report
vault-cli rollup weekly --week 2026-W37        # A named ISO week
vault-cli rollup weekly --vault personal       # A named vault (default_vault when omitted)
vault-cli rollup weekly --output json          # The same figures as JSON
```

`rollup weekly` reports four figures for one ISO week: the week's **human
interactions** (the sum of `metrics_interaction_count` over the tasks completed
in that week), its **operator prompts** (the sum of
`metrics_operator_prompt_count` over those tasks — the prompts the operator
actually typed, excluding tool results, meta injections, scheduled wakeups, task
notifications, peer messages, attention-board answers, `!` shell input and
rendered prompt echoes), its **unattended deliveries** (completed tasks
whose recorded interaction count is exactly zero), and the **median interactions
of a recurring task family** — the headline median of the per-family medians,
with each family listed beneath it. A week with no recorded operator counts
reads `no recorded counts`, never `0`.

The command reads only task frontmatter from one vault — the vault named by
`--vault`, or the config's `default_vault` when the flag is omitted, never every
configured vault at once — and writes nothing. A figure with no measurement
behind it reads `undefined` or `no data` in both plain and JSON output, never a
zero.

A vault whose config entry names a `baseline` file has that file's stored figures
printed above the computed ones under a `Baseline (captured <date>)` header, and
the movement from each computed figure to its baseline analogue printed last,
after the rule lines, under a `Delta (vs baseline captured <date>)` header. The
stored figures are echoed exactly as the file holds them — never recomputed,
rounded or rewritten — and a figure with no analogue (the unattended-delivery
count, the stored total, the stored agent coverage) gets no delta row. A vault
with no baseline configured prints exactly what it printed before.
[docs/baseline-file.md](https://github.com/bborbe/vault/blob/v0.3.1/docs/baseline-file.md) carries the frontmatter contract
and the analogue mapping; `vault-cli config set-baseline <vault> <path>` records
the vault-relative path of the file the rollup reads.

A task file the rollup cannot read or parse — for example a file with no
frontmatter block — is skipped rather than failing the whole report. The figures
are computed from the files that did parse; a skipped file contributes nothing.
Each skipped file is named on one final line beginning `skipped:`, as a path
relative to the vault's `tasks_dir`, and a clean run prints no such line.
`--output json` carries the same names in a `skipped` array, which is empty when
nothing was skipped and never `null`. A missing or unreadable tasks directory is
still an error and is never reported as a vault with no tasks.

## Claude Code Plugin

vault-cli includes a Claude Code plugin for task management commands.

```bash
# Install
claude plugin marketplace add bborbe/vault-cli
claude plugin install vault-cli

# Update
claude plugin marketplace update vault-cli
claude plugin update vault-cli@vault-cli
```

| Command | Description |
|---------|-------------|
| `/vault-cli:complete-task` | Mark task as complete (normal or recurring) |
| `/vault-cli:defer-task` | Defer task to specific date |
| `/vault-cli:request-review-task` | Request human review of a task (execution → human_review) |
| `/vault-cli:task-status` | Show task progress and next step |
| `/vault-cli:verify-task` | Quick task validation (status, goals, DoD) |
| `/vault-cli:audit-task` | Full task audit against Task Writing Guide |
| `/vault-cli:plan-task` | Validate Success Criteria + subtasks via task-auditor; conversationally fill gaps; leaves `phase: planning` and hands off to `/execute-task` (never flips phase itself) |
| `/vault-cli:execute-task` | Hard gate `phase: planning → execution` — re-runs plan-task's 4 hard non-negotiables, on pass flips phase + prints first unchecked subtask + DoD reminder. Idempotent on `phase: execution` |
| `/vault-cli:verify-goal` | Quick goal validation (status, subtasks) |
| `/vault-cli:audit-goal` | Full goal audit against Goal Writing Guide |
| `/vault-cli:plan-goal` | Validate required sections + that every `# Tasks` wikilink resolves to an existing task file, via goal-auditor; conversationally fill gaps; leaves `phase: planning` and hands off to `/execute-goal` (never flips phase itself) |
| `/vault-cli:execute-goal` | Gate `phase: planning → execution` — re-runs plan-goal's 3 hard checks, on pass flips phase + recommends the next open task one at a time until the goal drains, then points to `/verify-goal` → `/complete-goal`. Recommends only, never runs the task |
| `/vault-cli:verify-theme` | Quick theme validation (structure, sections) |
| `/vault-cli:audit-theme` | Full theme audit against Theme Writing Guide |
| `/vault-cli:audit-objective` | Full objective audit against Objective Writing Guide |
| `/vault-cli:sync-progress` | Sync conversation progress to daily note + task pages (mid-session checkpoint) |
| `/vault-cli:session-close` | End-of-session safety check — sync, git state, worktrees, reflect signals |
| `/vault-cli:post-compact` | Post-compaction verification — read the session checkpoint, verify carry-over items, re-arm watchers, surface next actions |

## Shell Completion

```bash
# Zsh
source <(vault-cli completion zsh)

# Bash
source <(vault-cli completion bash)

# Fish
vault-cli completion fish | source
```

## Development

```bash
make test      # Run tests
make check     # Linting and checks
make precommit # Full development workflow
```

## License

BSD-2-Clause
