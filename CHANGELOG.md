# Changelog

All notable changes to this project will be documented in this file.

Please choose versions by [Semantic Versioning](http://semver.org/).

* MAJOR version when you make incompatible API changes,
* MINOR version when you add functionality in a backwards-compatible manner, and
* PATCH version when you make backwards-compatible bug fixes.

## Unreleased

- fix: bump `github.com/bborbe/vault` to v0.14.0 — `archive cleanup` dates undated finished pages with a first-parent grid finish-date lookup in a bounded number of git calls (the finish date is the status-setting commit, a page touched inside `after_days` days is never moved, and the run logs `lookup=grid dated=<n>`). Task: 722d5ab5-ebe7-42cd-ac02-bf5b38579016

## v0.237.4

- fix: bump `github.com/bborbe/vault` to v0.13.3 — `archive cleanup` retries a rejected push without re-walking the history: the fallback window check and the open-referrer protection are carried over the re-fetch and updated from the new commits only, so the push follows the fetch within seconds on a large vault; the batch is still re-validated against the new head before every push. Task: b0f34337-811d-4098-8b47-0b9ede4d22f3

## v0.237.3

- chore: update github.com/bborbe/cqrs to v0.6.22, github.com/bborbe/errors to v1.7.5, github.com/bborbe/kafka to v1.31.1, github.com/bborbe/log to v1.7.13, github.com/bborbe/notification to v0.7.15, github.com/bborbe/validation to v1.5.16, github.com/onsi/ginkgo/v2 to v2.41.1, github.com/onsi/gomega to v1.47.7

## v0.237.2

- fix: bump `github.com/bborbe/vault` to v0.13.1 — the archive cleanup eligibility walk reads candidate page blobs in `git cat-file --batch` chunks of 512 and keeps only the small frontmatter fields the rules use instead of every page's blob and parsed frontmatter map, and the open-referrer scan reads its blobs in the same bounded chunks. Task: cc67ec85-726f-4aae-a188-410b8cd748f5

## v0.237.1

- fix: bump `github.com/bborbe/vault` to v0.13.0 — list `add`/`remove` cover every link list per page type (task `themes`, `objectives` and remove-only `topics`; goal `themes`, `objectives`; topic `themes`; objective `themes`), `set` refuses a populated `themes`/`objectives`/`topics` list and names `add`/`remove`, a refused list field names the allowed fields for the page type and operation, and a plain single value is handled without loss.
- fix: a refused command prints its error once — the root command sets `SilenceErrors`, so cobra no longer prints the same error a second time before `Execute` prints it.

## v0.237.0

- feat: `operator-prompts` command counts the operator prompts per session from the Claude Code transcripts with the built-in filter: takes session ids, prints JSON `{"sessions": [{"session_id", "operator_prompts", "missing"}], "total", "missing"}` (a missing transcript is `missing: true` with no `operator_prompts` key, never 0), searches all project folders under the projects dir when the vault's own folder has no transcript, and `--projects-dir` overrides the default `<home>/.claude/projects`.
- fix: bump `github.com/bborbe/vault` to v0.12.0 — `CountOperatorPrompts` counts the operator's `queued_command` attachments, drops command-output and readiness-gate rows, and `CountOperatorPromptsBySession` reports a missing transcript as missing.

## v0.236.1

- fix: bump `github.com/bborbe/vault` to v0.11.1 — `CountOperatorPrompts` no longer counts the housekeeping commands `/vault-cli:prepare-compact`, `/compact`, `/vault-cli:post-compact` and `/reload-plugins`, whoever sent them (both transcript shapes and the bare legacy text; other commands and plain sentences still count).

## v0.236.0

- feat: `archive cleanup --max-fallback-pages-per-run N` (default 60) caps how many pages without `completed_date` one run resolves from the git history; the walk runs in chunks of 20 literal pathspecs, starts no new chunk after 25 minutes, counts the pages not reached as `archive fallback deferred to a later run`, and rotates the fallback window with the run time so pages that stay live do not hold the same slots. Bumps `github.com/bborbe/vault` to v0.11.0 (adds `FallbackMaxPagesPerRun`, restores the exact history walk as the only age source for fallback pages and adds the `--full-history` 7-day touched check; removes the window diff).

## v0.235.8

- fix: bump `github.com/bborbe/vault` to v0.10.6 — `CountOperatorPrompts` no longer counts the messages a machine puts into a pane (`Fleet wake`, `attention gate:`, `attention cleared:`, `PARK NOW`, `Parked gate wake:`, `[manager-first]`), the supervisor round commands (`/supervisor:topic-drive`, `/supervisor:goal-drive`, `/supervisor:fleet-drive`, `/supervisor:worker-drive`), `[Request interrupted by user for tool use]`, `<bash-stdout>` and compact summary rows (`isCompactSummary: true`).

## v0.235.7

- fix: `/vault-cli:execute-topic` delegates the member-links check to `/supervisor:topic-verify` (check 2 only) instead of the archived vault-local `/verify-topic`, and falls back to a plain file lookup when the supervisor plugin is not installed or the session is a worker; row counts corrected to sixteen (eleven page checks). `commands/update-topic.md` names the new command too.

## v0.235.6

- fix: bump `github.com/bborbe/vault` to v0.10.5 — archive cleanup settles age eligibility for pages without `completed_date` with a window diff (`git rev-list -1 --before` + one `git diff --name-only` against head) instead of walking the whole history, resolves the exact finish only for the pages the run selects, re-checks that finish against `after_days`, and logs one `archive phase` line with the duration per phase.

## v0.235.5

- fix: bump `github.com/bborbe/vault` to v0.10.4 — `log move` moves every dated line inside a `# Progress` section (space time with offset, ISO time without separator, comma after the date, fuzzy minute, bare space after the date, date-only headings, headings with time or zone); the stray-bullet rule after `# Progress` stays strict.

## v0.235.4

- fix: worker log instructions point at the task's log file — `agents/task-creator.md`, `agents/task-writer.md`, `commands/plan-task.md` and `commands/sync-progress.md` write dated entries with `vault-cli log append` instead of appending to the page's `# Progress` section, and a newly created task page carries no `# Progress` section (the `Log: [[<task> Log]]` link is added by `log append`). Task: 8d5aaeea-f0c3-4d95-98c9-9940fa27d8d0

## v0.235.3

- fix: `log move` finds a stray top-level dated bullet in any section after `# Progress` (the entry is the bullet plus the lines that follow while blank or indented; a column-0 link, label, paragraph or heading ends it and stays) and bold text directly after the date or time (`- 2026-11-29 **…**`) — bumps `github.com/bborbe/vault` to v0.10.2.
- fix: `/vault-cli:update-goal` writes a noteworthy change to the goal's log file with `vault-cli log append "<goal>" --vault "<vault>"` and no longer appends to the page's `## Recent Progress` section; `commands/update-goal.md` and `agents/goal-manager-agent.md` carry the rule, and `scripts/update-topic-log-rule-test.sh` pins the goal artifacts too.

## v0.235.2

- fix: `log move` recognises the attributed dated entries real pages carry (`- 2026-12-29 14:16 (manager 6da09b05): …`, `- 2026-12-29 (manager 6da09b05): …`, `THH:MMZ`, zone words, fuzzy minutes, `YYYY-MM-DD/DD` ranges, `. ` separator) — bumps `github.com/bborbe/vault` to v0.10.1.

## v0.235.1

- fix: `hack/build-job.yaml` — drop `allowPrivilegeEscalation: false` and `capabilities.drop: ["ALL"]` from the build container: rootlesskit spawns the setuid `newuidmap` binary, which fails with `operation not permitted` under either (build-vault-cli-v0-235-0 pod on nuke prod, 2026-12-29); the boundary stays the unprivileged uid 1000 and no service-account token.

## v0.235.0

- feat: `hack/build-job.yaml` — the parameterized BuildKit build Job template the release-to-image dispatcher renders on a release tag (same template shape as bborbe/attention-controller), so the vault-cli container image is built and published on release for the nuke prod archive-runner CronJob.

## v0.234.0

- feat: `vault-cli log move` gains `--page <name>` (repeatable) to move only the named pages, whatever their status; a name that matches no page is an error and nothing moves. Without `--page` only open pages move (status neither `completed` nor `aborted`) and closed pages are reported as skipped with reason `closed`. Bumps `github.com/bborbe/vault` to v0.10.0.

## v0.233.1

- fix: `/vault-cli:update-topic` no longer appends a dated `# Progress` entry to the topic page — a run that changed something writes one entry to the topic's log file with `vault-cli log append`, and a run that changed nothing leaves the page byte-identical (no page write, no log entry). `commands/update-topic.md` and `agents/topic-manager-agent.md` carry the rule; `scripts/update-topic-log-rule-test.sh` (in `make test`) pins both directions and the absence of the old wording. Task: 8158299d-9d9a-4d64-9977-f7b5ee3e2b01

## v0.233.0

- feat: container image for the archive runner — `Dockerfile` (static `vault-cli` on alpine with `git` and `openssh-client`, because `archive cleanup` shells out to git) and `.maintainer.yaml` `dockerBuild: {autoBuild: true, destinations: [dockerhub]}` so a release tag publishes `docker.io/bborbe/vault-cli:<tag>` for the nuke prod CronJob runner of the private-agent vault.

## v0.232.0

- feat: `vault-cli log append`, `log tail` and `log move` manage per-page log files: append a dated entry and add the page's log link, tail the newest entries without reading the whole file, and move dated `# Progress` entries off pages into their log files for the page types switched on in `log.move` (`--dry-run` prints the plan and writes nothing); bumps `github.com/bborbe/vault` to v0.9.0.

## v0.231.3

- fix: `topic complete`, and a topic closed by the `task complete` / `goal complete` cascade, stamps `completed: "<date>"` as `goal complete` already does, so a finished topic no longer vanishes from the board's Done column; an already completed topic keeps its date. Bumps `github.com/bborbe/vault` to v0.8.0.

## v0.231.2

- fix: `archive cleanup` passes the history walk's paths as individual literal pathspecs only when there are at most 20 of them and otherwise walks the literal tasks directory — `github.com/bborbe/vault` bumped to v0.7.2, so a large vault's first evaluation is not slowed by a 37k-path pathspec list.

## v0.231.1

- fix: `archive cleanup` retries a rejected push without re-walking the full task history — `github.com/bborbe/vault` bumped to v0.7.1, which reuses the fallback finish times resolved before the first push and reads the history through a literal pathspec.

## v0.231.0

- refactor: **the `pkg/domain`, `pkg/config`, `pkg/attention`, `pkg/storage`, `pkg/ops` and `pkg/index` re-export packages are removed; only `pkg/cli` remains.** `pkg/cli` now imports `github.com/bborbe/vault/pkg/...` directly, and the Kafka escalation publisher moves into `pkg/cli` (`NewEscalationPublisher`, `NewKafkaNotificationSenderFactory`, `EscalationPublishTimeout`, `NotificationSenderFactory`, `NotificationPublishCommandSender`; the two notification mocks are regenerated against `pkg/cli`). `go build`, `go vet` and `go test ./...` pass; the README's agent import line now names `github.com/bborbe/vault/pkg/domain`.

## v0.230.0

- feat: `vault-cli archive cleanup` moves eligible finished task pages to `<tasks_dir>/archive/YYYY/MM/DD/<name>.md` in batched guarded commits pushed fast-forward only from the tool's own cache clone, with a dry run, bounded retries and skipped-page reporting; the operation lives in `github.com/bborbe/vault` v0.6.0 and the per-vault `archive` config block (off by default, validated when enabled) is read through its `pkg/config`
- feat: `task list --archived` lists archived task pages under `<tasks_dir>/archive` and emits their `archive_path` in JSON; archive-aware goal task link sync includes archived tasks
- feat: `vault-cli task check-name <name>` reports whether a task filename stem or `task_identifier` already exists live or in the archive, printing the existing path and exiting non-zero on a hit; the task creator agent runs it before writing so an archived page no longer produces a duplicate
- fix: writing to a task whose file lives under `<tasks_dir>/archive/` moves it back to the live tasks folder before writing (or writes it in place when its status stays terminal), so reopening an archived task leaves exactly one copy at the live path
- feat: `archive cleanup` keeps a finished page live while an open task, goal or topic names it in `blocked_by` or `goals` (operator, 2026-12-24, card b137b7244bd18a5bd390f7de736d7c19), reporting it as `kept <name>: <reason>` without making the run exit 1; it skips a live page whose archive destination already exists and reports it as skipped
- docs: `docs/archive.md`, README and the task creator agent document the archive layout, eligibility rules, dry run, `task check-name` and the rollout precondition
- chore: pin `github.com/bborbe/vault` to `v0.6.0` (carries the archive cleanup runner, archive-aware list and check-name, and the vault-path validation)

## v0.229.4

- refactor: move `pkg/storage`, `pkg/ops` and `pkg/index` to `github.com/bborbe/vault` (v0.4.0); the old `vault-cli` import paths stay as type aliases and `vault-cli/mocks` re-exports the moved mocks; the escalation publisher (`NewEscalationPublisher`, `NotificationSenderFactory`, `NotificationPublishCommandSender`) stays in `vault-cli` as `pkg/ops/escalation_publisher.go`

## v0.229.3

- docs: move the vault-system writing guides (`task-writing`, `goal-writing`, `objective-writing`, `theme-writing`, `vision-writing`, `daily-notes`, `park-watches`, `session-liveness`, `a2a-default-cluster`, `worker-manager-launchers`, `baseline-file`) to `github.com/bborbe/vault` `docs/`, and point the remaining links at the library pages
- chore: pin `github.com/bborbe/vault` to `v0.3.1` (carries the moved docs) so `scripts/closes-sc-rule-test.sh` reads `docs/goal-writing.md` from the pinned Go module
- docs: repoint the remaining agent, command and fixture references to the moved guides at the tag-pinned `https://github.com/bborbe/vault/blob/v0.3.1/docs/` URLs, add `WebFetch` to the agents/commands that read them, and have `commands/read-guides.md` step 1 list the pinned `github.com/bborbe/vault` module docs via `ls "$(go env GOMODCACHE)/github.com/bborbe/vault@v0.3.1/docs/"*.md`

## v0.229.2

- refactor: move `pkg/domain`, `pkg/config` and `pkg/attention` to `github.com/bborbe/vault` (v0.2.0); the old `vault-cli` import paths stay as type aliases and `vault-cli/mocks` re-exports the moved config mocks, so consumers switch one at a time

## v0.229.1

- docs: link the end-to-end task overview in the README instead of the old system map

## v0.229.0

- refactor: `/vault-cli:session-close` ends a finished session with `claude-wrapper self-exit` (claude-supervisor) and `scripts/session-self-exit.py` with its test is deleted. The Python only closed the WezTerm pane, which leaves a dtach-held session running without a terminal; it then asked the operator to type `/exit` where nobody can. `session-close` now also says never to hand `/exit` over. Needs a claude-wrapper that has the `self-exit` subcommand

## v0.228.2

- fix: `/vault-cli:complete-task` counts the open Success Criteria and Definition of Done boxes through `scripts/gating-box-count.sh`. The inline awk used `$0`, which the harness replaced with the task name, so the check could not run when a task name was passed. A test now rejects shell positionals in every command that takes arguments.

## v0.228.1

- fix: `session-self-exit.py` no longer refuses the exit on an `AskUserQuestion` card that is already answered (`answered_at` set) and whose turn has ended in the session's own hook log; unanswered, still-running and unprovable cards keep refusing

## v0.228.0

- feat: `task lint` / `task validate` report `INVALID_ASSIGNEE` for a task whose `assignee` cannot be a person or an agent name — a value ending in ` Manager`, containing a wikilink (`[[`), or starting with a character that is neither a letter nor a digit. Non-fixable and task-scoped.

## v0.227.1

- docs: name the new code and vault folders in docs and scenarios

## v0.227.0

- feat: **`vault-cli sync-task-links` writes the goal side of the goal<->task relation in Go, replacing the Python `goal-task-link-write.py`.** Same modes (`--task FILE` repeatable, `--goal TITLE`, `--sync-boxes`, `--dry-run`, `--quiet`), same plain-text report and same exit codes (0 ran, 2 usage or input error); it reads only each task's frontmatter, so a vault-wide `--sync-boxes` pass runs about 1.7x faster than the Python script. It also fixes the false tick where a row was ticked because any wikilink in it resolved to a completed task: the box now follows the row's leading wikilink only. Task: bda80b18-34d1-491a-b9b7-d4718b7b241b

## v0.226.0

- feat: `task|goal|topic set <name> flag true --by operator` (or `legacy`) also sets `running: true` in the same write, except on a `completed` or `aborted` page. Other actors, the default `unknown` included, and every way of removing the flag leave `running` untouched.
- fix: `topic set <name> flag true` works and accepts `--by`; it was refused with a blank actor because the topic command had no `--by` flag.

## v0.225.1

- fix: commands, agents and scenario helpers name `~/code` and `~/vaults`, where the repos and vaults now live

## v0.225.0

- feat: **`task complete`, the task abort path (`task set <task> status aborted`) and `task update` refuse while an open `bborbe/*` pull request names the task in its `Task:` line.** The gate lives in `pkg/ops` — the `complete` operation, the task `status` write for `completed`/`aborted`, and the checkbox-progress completion — and lists open `bborbe/*` pull requests with `gh search prs` (paginated to 1000); matching is case-insensitive, every blocking pull request is named as `owner/repo#N`, and an unreachable GitHub refuses with a plain `GitHub unreachable` message rather than passing silently. `--force` does not bypass the gate.

## v0.224.2

- fix: **`vault-cli task complete` on an already-`completed` or `aborted` task is now a no-op that leaves the task file byte-identical.** The terminal-status early return in `completeOperation.Execute` runs after the recurring-task branch and before the subtask check and any write, so `completed_date`, `metrics_completed_at`, `metrics_interaction_count`, `phase` and every other frontmatter field stay as found while the command still reports success and runs the parent-goal cascade (mirroring `goal complete`'s terminal early return). `--force` keeps bypassing only the incomplete-checkbox guard for non-terminal tasks.

## v0.224.1

- fix: **`session-self-exit.py` proves pane ownership through the dtach client for dtach-wrapped tab sessions.** `owns_pane()` still requires a tty match, but when the registry pid runs on dtach's own pty it walks the pid's ancestors and accepts only a `dtach` client whose tty equals the pane's tty; a mismatched client tty, a detached session and a headless worker still refuse. `PROC_TREE_FILE` is a new test seam for the ancestor walk, and pane derivation with `$WEZTERM_PANE` unset follows the dtach client's tty.

## v0.224.0

- feat: **goal, topic and task completion read only their own criteria — the closure gate counts only the page's `# Success Criteria` and `# Definition of Done` (or `# Completion Gate` for a topic) boxes, and children keep running when a parent closes.** `goal_close_exempt` is accepted in frontmatter and inert (the unused `TaskFrontmatter.GoalCloseExempt` reader is deleted); `commands/complete-goal.md`, `commands/complete-task.md`, `goal complete --help` and the `--force` flag help now describe the criteria-only gate.

## v0.223.0

- feat: **`task complete` gates only on the task's own `# Success Criteria` and `# Definition of Done` sections.** Open checkboxes in `# Tasks`, `# Out of Scope` and `# Progress` no longer refuse a close; the gate reuses the section walk and checkbox regex from `pkg/ops/closure_gate.go` (`sectionCheckboxStates`, `findSection`, `stripFencedBlocks`), and the `incomplete subtasks:` refusal message and `incomplete_items` reason are unchanged.

## v0.222.0

- feat: **`goal complete` and `topic complete` decide only on the page's own `# Success Criteria` plus `# Definition of Done` / `# Completion Gate`.** The member veto is removed from `checkClosureGate`: open linked tasks and open member goals no longer refuse a close, a missing member goal file is not an error, and closing a parent leaves every child file byte-identical. `NewGoalCompleteOperation` drops its task-storage dependency and `NewTopicCompleteOperation` drops its goal-storage dependency.

## v0.221.0

- feat: **vault-cli auditors and plan gates enforce the criterion-shape rule.** Every Success Criterion and Completion Gate item must carry an intent clause ("so that …") and an acceptance class (hard invariant, or optimization target with an operator-approved stopping rule); a zero/every criterion needs a mechanical inflow stop; `# Success Criteria` carries no checkbox inventory; no SC or DoD box requires tasks or children to be completed or restates closing itself. `task-auditor` § 6a and `goal-auditor` § 7a report each violation as MAJOR (rule names `intent-clause`, `acceptance-class`, `stopping-rule`, `inflow-stop`, `no-inventory`, `child-required`, `self-closing`) and both output formats carry a `MAJOR: <n>` line; the ~7-criteria cap stays a note. `/vault-cli:plan-task` § 5 and `/vault-cli:plan-goal` § 5 add the criterion-shape hard non-negotiable (plan-goal also gains a `--non-interactive` NO-ASK contract mirroring plan-task's); `/vault-cli:execute-topic` adds it as the fifth structural check. Rules in `docs/task-writing.md` and `docs/goal-writing.md` § Criterion Shape, fixtures under `agents/fixtures/criterion-shape/`. Task: 118de27d-e4c4-4854-8ed9-f677c6eef5b8

## v0.220.0

- feat: `goal lint` reports a `level_shipping` goal whose `# Definition of Done` lacks the `DoD5` measured-fun gate line as `LEVEL_GOAL_MISSING_FUN_GATE`, so a level goal cannot close on the rating rubric plus green CI alone. The goal-level analogue of `LEVEL_TASK_MISSING_FUN_GATE`: same `level_shipping` marker, same gate line, skips completed and aborted rows, not auto-fixable. Task: 496cc933-982c-4fa7-8be3-f8085c36ff88

## v0.219.4

- fix: **`/vault-cli:post-compact` reads the open-items ledger through claude-supervisor's `claude-wrapper open-items` subcommand instead of the retired `open-items.py` script.** The Python script was ported to a Go subcommand, so the marketplace-clone path the command named no longer exists and every run printed a false `Ledger unreadable` warning (exit 2). Change set: `commands/post-compact.md`, `CHANGELOG.md`. Task: 08768d81-ec17-4eaa-92d7-8aaa4e26a224

## v0.219.3

- fix: **frontmatter datetime fields accept the zone-less ISO datetime Obsidian's Properties editor writes (`2026-12-18T07:00:00`) alongside the zoned RFC3339 form (`2026-12-15T00:00:00Z`).** `FrontmatterMap.GetTime` and the task/goal/topic date setters route through `parseFrontmatterTime`, which parses the zone-less form in local time, so `vault-cli task get <task> defer_date` and vault-api's `TaskItem.DeferDate` no longer come back empty/nil. Task: 88541b99-6ba2-4afa-b343-78588cdf2823

## v0.219.2

- docs: flip scenario 006 from `draft` to `active` after its first successful walk on installed plugin v0.219.1 (operator rung). Task: a2cbb990-2d54-4fe2-a10c-2f96cf722414

## v0.219.1

- fix: **Scenario 006 expects the documented accumulator's second `metrics_sessions` entry for Fixture A.** The entry gate (a fixture with no `phase`) sends the worker through `vault-cli task work-on`, whose cached-session branch appends a second entry for the same session id; the Expected now counts two entries (first = the spawn's § Session connect append, second = the `work-on` append) and the Action pins the operator's entry-gate card answer for each fixture. Task: a2cbb990-2d54-4fe2-a10c-2f96cf722414

## v0.219.0

- fix: **`task list` filters on the page's `running` field only.** `pkg/ops/list.go` `isStopped` and `stoppedAfterFlag` read `running: false`; the legacy `stopped`/`stop_date` fallback (`legacyStopped`) is deleted and the `StopDate` output field is dropped. Task: c5dc2e8e-f3af-4b5f-a0b2-00da2190598e

## v0.218.0

- feat: add `vault-cli task request-review <task-name>` — moves a task from `phase: execution` to `phase: human_review` deliberately, refusing with the phase unchanged while any `# Tasks` checkbox (`- [ ]` or `- [/]`) is still open or when the task is not at `phase: execution`; adds the `/vault-cli:request-review-task` slash command and switches `complete-task --non-interactive`'s incomplete-items branch to delegate to the new verb instead of writing `phase: human_review` directly. Task: 0b16c471-b3a4-40b0-9ec2-f63d643739c7

## v0.217.0

- feat: **`status: hold` and `defer_date` may coexist — drop the `HOLD_WITH_DEFER_DATE` lint rule and stop `task defer` promoting a held task to `in_progress`.** `hold` means paused and `defer_date` is a hide-until visibility gate, so the two are orthogonal. `docs/task-writing.md` § Calendar-as-commitment now states that `defer_date` hides the task until its date, that auto-start at the date needs `flag: true` (the flagged tick queries `flag=true&status=in_progress&due=now`), and that a held row stays paused past the date until resumed. `task defer` still promotes `next` / `backlog` to `in_progress`.

## v0.216.1

- fix: **`task approve` accepts a task with no `phase` key, so a phase-less row can leave the approval inbox.** The inbox guard refused any phase that was not literally `todo`, and an absent phase read as `(none)` — but the board renders such a row in its Todo column and approve is the only command that advances a phase, so the row could never be moved by any path. An absent phase now reads as the inbox for every non-terminal status. A completed or aborted row with no phase stays refused: approving it would pair a terminal status with a planning phase — the pair `checkPhaseRegression` refuses for completed and `detectStatusPhaseMismatch` reports for aborted — so the inbox test is status-aware. Tests: `pkg/ops/task_approve_test.go` (an open phase-less task is approved and written at `phase: planning`; a completed and an aborted one are refused with zero writes; a phase-less row that already carries an approval record is advanced, not re-approved) and `integration/cli_test.go` (the same three cases end-to-end through the CLI). Task: 7d3f0c52-4b8e-4a1d-9c6a-2e5b81f4a9d7

## v0.216.0

- feat: judge the dishonest-tick gate by the evidence, not its wording — `task-auditor` § 11 now applies the semantic test (does the evidence exercise the shipped artifact in its deployed environment; could a broken implementation produce the same evidence) to ticked verification subtasks, `# Definition of Done` checkboxes **and `# Success Criteria` lines that name their own evidence**, keeping the phrase list as a fast path and extending it to the canonical 20 phrases from `docs/task-writing.md` § Anti-pattern; `commands/plan-task.md` § 5 sub-check 1 points at that rule instead of restating nine of them and citing the stale `task-writing.md:122-134` range. Measured on a real row: the same Success Criteria evidence is `not-flagged` under the old rulebook and `MAJOR` under the new one. Task: 3c1f9a52-77e4-4b0d-9f61-2a8c5e4d7b10
- feat: add `/vault-cli:launch-topic` — interview-driven topic framing (understand → explore with a topic duplicate gate and a double-declaration check → frame → sharpen with a numbered Completion Gate and a `## Goals` membership list → write to disk and back-link every member goal → verify → audit via the topic tier), the topic-level sibling of `/vault-cli:launch-goal`. Task: 42e6f666-0d99-405f-ad09-824937026245
- feat: `vault-cli goal add <name> topics <value>` and `goal remove <name> topics <value>` append and drop a goal's topic membership, so a topic's `## Goals` list can be declared from both sides without hand-editing frontmatter; `remove` deletes the key when the list empties. Task: 42e6f666-0d99-405f-ad09-824937026245

## v0.215.0

- feat: `vault-cli resolve` resolves a name to a **topic** as well as a task or goal, and reports `type: "ambiguous"` with a `candidates` list when a name matches both a goal and a topic — a task still wins outright, so the existing task-first contract is unchanged. Adds `/vault-cli:work-on-topic` (shows the topic's member goals with status and SC tally, picks the next goal, hands it off as Start / Resume / leave alone, never executes) and teaches `/vault-cli:work-on` to dispatch topics and to stop on ambiguity instead of guessing.

## v0.214.0

- feat: `goal counts --check` and `topic counts --check` compare the child-task figures in the `# Status Summary` (total, completed, aborted, open) as well as the SC and closure tallies, recognizing `task rows`, `member tasks` and `member rows` while leaving different-population shapes (`tracked tasks`, `linked tasks`, bare `rows`, `boxes`, `done / open`, historical snapshots) uncompared. Task: 6b0da83a-7426-49ae-89a5-7271cb48a3be

## v0.213.0

- fix: `goal counts` and `topic counts` read the tolerant task listing so one unreadable task file no longer aborts the command; the skipped file names are carried in `CountsResult.Skipped` and printed on a `skipped:` line (JSON key `skipped`) instead of silently dropping them. Task: 6b0da83a-7426-49ae-89a5-7271cb48a3be

- feat: add `goal counts` and `topic counts` — print a page's derived counts (child task rows split by status, plus the page's own SC and DoD checkbox tallies) and, with `--check`, name every `# Status Summary` figure that disagrees with disk and exit non-zero. Read-only: it reports a stale count and never rewrites the section, so the summary prose stays hand-written. Child rows resolve from the frontmatter relation — `goals:` for a goal, the `goals:` / `topics:` / `topic:` union for a topic — never from the page's `# Tasks` list, which mixes membership with context. Task: 6b0da83a-7426-49ae-89a5-7271cb48a3be

## v0.212.0

- feat: `task lint` reports a `level_shipping` task whose `# Definition of Done` lacks the `DoD5` measured-fun gate line, so a level cannot close on green checks alone

## v0.211.0

- **task list reads `running`**: `isStopped` now also reads the page's `running` field — an explicit false is a stand-down, and an absent `running` still lists the row, so a pre-cutover vault is unchanged. The legacy `stopped`/`stop_date` pair keeps its flag-recency ordering and stays as a fallback until the cutover, because a worker's bare stop writes `stopped: true` with no state file. `StopDate` remains a display-only passthrough until the vault-ui chip moves.

## v0.210.0

- feat: add a `running` frontmatter field to tasks, goals and topics — "a session should be alive on this page". Read and written through `task|goal|topic set <name> running true|false` and `get`, with an empty value clearing the key. It carries no provenance (`--by` is refused) and no ordering stamp: the fleet tick reads the boolean, never a timestamp. A terminal status (`completed` / `aborted`) clears `running` in the same write, on all three kinds, and a recurring task's occurrence reset clears it too, so a finished page can never be reopened by a tick that sees `running: true` with no live session. `task lint` treats it as a bare boolean. Task: 938f46db-aeff-43a0-a417-9888e9684097

- chore: update Go to 1.27.5 and github.com/bborbe/boltkv to v1.18.0, github.com/bborbe/collection to v1.21.11, github.com/bborbe/cqrs to v0.6.19, github.com/bborbe/errors to v1.7.2, github.com/bborbe/kafka to v1.30.6, github.com/bborbe/kv to v1.21.33, github.com/bborbe/log to v1.7.11, github.com/bborbe/notification to v0.7.14, github.com/bborbe/run to v1.13.1, github.com/bborbe/time to v1.27.32, github.com/bborbe/validation to v1.5.14, github.com/onsi/ginkgo/v2 to v2.36.0, github.com/onsi/gomega to v1.45.0, go.etcd.io/bbolt to v1.5.1

## v0.209.0

- feat: operator work too large for an attention card is planned and filed as its own `role: human` task. `task-creator` and `task-writer` split a mixed description into an agent task plus a human review task and put the review task in the agent task's `blocked_by`; `plan-goal`, `create-goal`, `goal-creator` and `work-on-goal-assistant` plan or report such work at goal level. `docs/task-writing.md` gains § Human review task (link, numbered questions, `Artifact:` line). The card-or-task test stays in claude-supervisor `docs/attention-and-delegation.md`; every site cites it.

## v0.208.0

- docs: `goal-writing.md` — a `# Tasks` row's box follows the child task's `status`. The vault-side writer now ticks an existing row when its task is `completed`, changes nothing else on the line, and never unticks; it runs on both the `PostToolUse` hook (instant, Claude writes) and a `SessionStart` pass over every goal page (shell and Obsidian writes), because a hook-only tick would rebuild the single-path write the 2026-09-19 removal was about. Writer rule w1 is amended from "additive only", and the vault-wide pass still adds no rows. A launchd job was rejected the same day: a background job cannot read a newly created script under `~/Documents` without a TCC grant.

## v0.207.1

- docs: `task-writing.md` § Front-end / UI features now has the agent drive the rendered UI itself with a browser-automation tool (e.g. `playwright-cli`) instead of waiting for a human click-through; a human check is required only for taste/wording, operator-only auth, or a side-effecting prod flow, and the criterion must name which. The matching dishonest-tick bullet now says "drive it in a browser"

## v0.207.0

- feat: add `Stopped` (`json:"stopped,omitempty"`) and `StopDate` (`json:"stop_date,omitempty"`) to `ops.TaskListItem`, the list item every `task|goal|topic list` returns, so the vault-ui board can render a stopped card from disk. `Stopped` is the raw truthy read of the page's `stopped` key (bool, or `"true"`/`"yes"`/`"1"` case-insensitive, or `1`); `StopDate` is `stop_date` in the `FlagSetAt` UTC form. The operator re-flag override (`flag_set_at` newer than `stop_date`) is left to the caller, which already has `FlagSetAt`. The list's stopped-after-flag filter now uses the same truthy parse, so `stopped: "1"` also omits a row. Task: 0624d737-b301-4fc9-8cca-727e99f5dda1

## v0.206.2

- fix: `task work-on` no longer clears a live session's `claude_session_id` when the caller stops waiting — on ctx cancel (e.g. vault-ui Start's browser tab closing) or the 30m turn bound the detached child is still running, so the compensating clear is skipped; `StartSession` now wraps `ErrSessionStillRunning` on those branches

## v0.206.1

- perf: split a page's frontmatter with a byte scan instead of the `(?s)^---\n(.*?)\n---\n(.*)$` regexp in `ParseFrontmatterMap`, `SerializeFrontmatter` and `PatchFrontmatter` — the regexp's `(.*)` body capture walked every page through the regexp engine, so a full vault index build spent most of its CPU there (5.0 s vs 5 ms over 14,847 task pages; 579 µs vs 22 ns per page in the new benchmark). Output is identical: the new tests check the scan against the old regexp on 19 edge cases (CRLF, BOM, no closing line, `---` in the body, invalid UTF-8) and 20,000 generated inputs. Task: 45f8bfb1-6062-4d92-aad3-dcde2ec3ee33

## v0.206.0

- feat: remove the require_manager_on_approve gate (breaking for library callers) — task approve never requires a live manager; NewTaskApproveOperation drops its ManagerResolver parameter; manager_at_approval is no longer written

## v0.205.1

- fix: a task lookup whose name matches no filename now falls back to an exact match on the frontmatter `task_identifier`, so callers that address a task by its UUID (the vault-ui board's flag/status/phase writes) no longer fail with `find task file: <uuid>: file not found`; a filename match still takes precedence

## v0.205.0

- feat: promote a task or goal from `next`/`backlog` (and the legacy `todo` alias) to `in_progress` in the same single write as a truthy `flag` write, and stop `task update` from demoting a flagged task to `next` on zero ticked checkboxes — a closed or held flagged row keeps its status. Topics keep their status.

## v0.204.1

- fix: **`vault-cli task approve` approves a task with no parent goal when `require_manager_on_approve` is on.** The manager gate resolved a task naming no `goals:` and no `managed_by` as the subject `(no goal)`, which no manager can ever own, so every goal-less task was refused and could only leave `todo` through an operator flag. Not every task needs a goal: the gate now applies only when the task names at least one subject, and a goal-less approval writes `approved_by`, `approved_at` and `phase: planning` with no `manager_at_approval` key. A task with a goal whose manager is not live is still refused. Change set: `pkg/ops/task_approve.go`, `pkg/ops/task_approve_test.go`, `docs/task-writing.md`, `CHANGELOG.md`. Task: e92d0462-11ec-4c18-89fd-7216bc964637

## v0.204.0

- feat: **`/vault-cli:execute-goal` admits an operator-flagged `todo` goal, as `execute-topic` already does.** It refused every `todo` goal with a pointer to `/plan-goal`, so a goal manager could not run the `planning → execution` gate for a goal the operator had flagged — the flag approved the goal, but nothing a manager may run would advance it. The exception runs `vault-cli goal work-on --mode headless` (the flagged `todo → planning` flip, no `approved_*` write), re-reads the phase and continues; the step 5 hard checks still decide the flip. `execute-goal`, `execute-topic` and `plan-goal` now run `work-on` only when the page already carries a `claude_session_id` — `work-on` starts a new Claude session when the field is empty — and never write the field themselves to clear that guard; all three pass `--mode headless`, because the default `auto` execs `claude --resume <id>` on a terminal. Change set: `commands/execute-goal.md`, `commands/execute-topic.md`, `commands/plan-goal.md`, `CHANGELOG.md`. Task: 731ecf8e-838a-4d25-b3e8-9fc26bad07fb

## v0.203.3

- fix: **`--vault` now accepts a registered vault's filesystem path, not only its registry name.** `GetVault` lower-cased its argument and looked it up in the name-keyed `Config.Vaults` map, so an absolute path never matched and every command resolved through it failed with `vault not found` — which made the supervisor's goal and topic closure steps, which pass the vault root on every tick, a silent no-op fleet-wide. A path-like argument (containing `/` or `\`, or `.` / `..` / `~`) is now matched against each registered `Vault.Path` after `~` expansion, `filepath.Abs` and cleaning; symlinks are resolved when the path exists, with a cleaned fallback so a genuinely unknown path still reports `vault not found` using the argument as typed. Plain names keep the unchanged lower-cased map lookup. A path matching more than one registered vault fails as ambiguous rather than silently picking one. The leading-`~` expansion moved to a shared `expandHome` helper used by `expandVaultPaths`, the matcher and the `SessionProjectDir` expansion. Change set: `pkg/config/config.go`, `pkg/config/config_test.go`, `CHANGELOG.md`.

## v0.203.2

- fix: report a stored answer that no delivery arm will reach when `task work-on` runs non-interactively — a failed delivery attempt, a never-attempted answer past the five-minute delivery bound, or a held card that is closed or past the bound

## v0.203.1

- fix: raise the page-index rebuild timeout from 2 to 10 minutes so a very large vault (tens of thousands of files in one folder) can complete its page snapshot instead of publishing nothing

## v0.203.0

- feat: **an operator-set flag is the approval for a goal and a topic, not only for a task.** `goal work-on` and `topic work-on` left every row where it was — `goal_workon.go` said so in its own doc comment, "no phase advancement" — so a flagged goal or topic could not reach `planning` without `goal approve` / `topic approve`, while `task work-on` had honoured the flag since 2026-11-15. Both entry paths now advance an operator-flagged `todo` row to `planning` with no `approved_by` / `approved_at` write; an unflagged row is left untouched, and this verb still refuses nothing. The predicate moved to one helper, `operatorFlagAdmits`, which `isOperatorFlagged` (the task path) now calls too, so the three tiers cannot disagree about what a flag means. Tests: `goal_workon_test.go` and `topic_workon_test.go` each gain an operator-flagged case (advances, no approval record) and an agent-flagged case (stays in the inbox).

## v0.202.1

- fix: name the card in the self-exit refusal — `session-self-exit.py` now appends the refusing item's `kind` and a whitespace-collapsed, 120-character-truncated payload to `open attention card <id>`, so a session can tell an unanswered question from a stale card without querying the store by hand. The guard's matching logic, its closer-ignore rule and its fail-closed branches are unchanged, and a clean exit still prints `SELF-EXIT: exit — … no open card`

## v0.202.0

- feat: surface an unconsumed stored answer when `task work-on` resumes a task — `pkg/attention` reads the attention store (`ATTENTION_STORE_URL`, default `http://127.0.0.1:18080`) for an answered, undelivered item produced by the task's session and injects it as a quoted block into the resumed session's first turn; a store failure is a warning, never a failed resume

## v0.201.0

- feat: refuse task approve when the task's goal resolves no live manager, behind require_manager_on_approve

## v0.200.7

- fix: **`vault-cli topic set <name> flag true --by <actor>` now records `flag_set_by` and `flag_set_at`, and clearing the flag removes both.** The topic set path ignored the actor and wrote no provenance (and stored the flag as the string `"true"`), so a topic flagged from the Vault UI carried no setter and claude-wrapper's flagged tick refused it as `flag-provenance-unrecorded`. Topics now mirror goals: a real YAML boolean, provenance composed onto the same write, a blank actor refused with the file untouched, a direct `flag_set_by` / `flag_set_at` write refused, and `flag false` / `clear flag` dropping the provenance keys. The Vault UI already passes `operator` for task, goal and topic, so it needs only this release. Change set: `pkg/ops/frontmatter_entity.go`, `pkg/domain/topic_frontmatter.go`, `pkg/ops/frontmatter_entity_test.go`, `CHANGELOG.md`.

## v0.200.6

- fix: **`vault-cli task list` no longer lists a task the operator stopped after flagging it.** A retired row keeps `status: in_progress`, so it read as live work in every listing. The rule is **ordering, not presence** — a row is omitted only when its `stop_date` is newer than its `flag_set_at`, so a row re-flagged after its stop still lists (that is the operator's newest mark). A stopped row with a missing or unparseable stamp is omitted too: absent evidence never re-surfaces a retired row. The check sits in `filterTasks` before `shouldIncludeTask`, because that helper returns true early when `--all` is set. `task get` and every other verb are unchanged, so a stopped row stays readable by name. Change set: `pkg/ops/list.go`, `pkg/ops/list_standdown_test.go`, `CHANGELOG.md`.

## v0.200.5

- fix: **`session-close` Phase 4.5 no longer hard-flags a deliberately stopped anchor task.** The phase flagged every touched `in_progress` anchor, including a row the operator had retired with `/supervisor:stop` — asking them to resolve a retirement they had already made. A third case now clears the flag: `stopped: true` whose `stop_date` is **newer** than the task's `flag_set_at` is a recorded stand-down, and the closer carries it as `later (on <task> stand-down)` instead of offering to resolve it. The test is ordering, not presence — a stop **older** than the flag keeps the hard flag, because the operator re-flagged the row after stopping it, and a missing or unparseable stamp is fail-closed and keeps it too. Measured 2026-11-24 on `Classify the Heat-Pump Penetration Seal`: flag cleared 17:10, stopped 18:05:33, deliberately re-flagged 19:36:58 — a presence-only test would ignore the operator's newest mark on exactly that row. Change set: `commands/session-close.md`, `CHANGELOG.md`.

## v0.200.4

- chore: remove orphaned section comments left in `.trivyignore` by the stale-ignore sweep

## v0.200.3

- chore: remove 8 stale vulnerability ignores (withdrawn advisory, module absent from go.mod, or version outside the affected range)

## v0.200.2

- fix: accept a headless turn whose captured stdout carries trailing bytes after the JSON result

## v0.200.1

- docs: `task-writing.md` makes `hold` operator-only — agents never set or propose it; a task blocked by another task keeps its status and phase and carries only `blocked_by:`

## v0.200.0

- feat: `goal complete` honours a per-task closure-population exemption. A task that carries the goal link but is marked `goal_close_exempt: true` in its frontmatter is no longer counted as an open closure item — it keeps its `goals:` link so an instrument (a regression sweep) still finds it, but never blocks the close. The marker narrows the population: an unmarked open task, an open `# Success Criteria`/`# Definition of Done` box, and any genuine open DoD member still refuse. `commands/complete-goal.md` and `vault-cli goal complete --help` document the marker

## v0.199.3

- fix: a wikilink that carries a directory path — `[[24 Goals/Some Goal]]` — now resolves to `Some Goal` in both membership readers, so a topic whose `## Goals` writes its members that way cascades on `goal complete` and its members resolve on `topic complete`. `normaliseGoalLink` strips the leading path; a name is a filename, so a `/` can only be a separator

## v0.199.2

- fix: `goal complete` cascades to a topic that lists the goal under its `## Goals` section even when the goal carries no `topics:` frontmatter — the two membership readers now agree, and a topic-scan failure is reported as a refused parent instead of being silent

## v0.199.1

- fix: **the goal plugin commands close through the `vault-cli` verb instead of counting boxes themselves, so the Go verb is the single closure gate.** `commands/complete-goal.md` now runs `vault-cli goal complete` and reports its exit and open-item line verbatim — the box-counting, the recorded-route re-check and the `--force` offer are gone. `commands/update-goal.md` keeps its delegation to `vault-cli:goal-manager-agent` but no longer carries its own checkbox-updating instruction. `agents/goal-manager-agent.md` replaces its "Never auto-complete goal" line with a closure instruction that runs the verb when the Success Criteria and Definition of Done are all evidenced. Change set: `commands/complete-goal.md`, `commands/update-goal.md`, `agents/goal-manager-agent.md`, `CHANGELOG.md`.

## v0.199.0

- feat: `task complete` and `goal complete` cascade one level up — a completed task attempts each goal in its `goals:`, a completed goal attempts each topic in its `topics:`, every attempt is reported on stdout as `parent <name>: completed|refused` and as a `parents` array in `--output json`, and a refusing parent never fails the child or changes its exit code

## v0.198.2

- fix: `goal complete` and `topic complete` refuse to close a page whose own closure evidence is incomplete, name every open item on stdout and in `--output json` under `open_items`, and treat an already-completed or aborted page as a no-op instead of an error

## v0.198.1

- fix: refuse `--force` on `task complete` and `goal complete` when stdin is not a terminal, so an agent running without a terminal cannot bypass the closing check with it; the extracted task-complete helper now prints warnings in both branches and wraps the session-mode error

## v0.198.0

- feat: `task approve` writes `reapproved_at` on its re-approval branch, so a re-approval is observable and timestamped where the preserved `approved_at` made it indistinguishable from a row that was never re-approved

## v0.197.1

- fix: scope ORPHAN_GOAL detection to the goals: block so later frontmatter lists are not reported as missing goals

## v0.197.0

- feat: add `pkg/index`, a shared metadata-only page index (frontmatter, name, path, mtime and pre-parsed Open Questions per page, never the body) with the ported stat-diff refresh contract, lazy on-disk body reads and an optional bolt cache (store format version 2)

## v0.196.0

- fix: `goal set` now writes the flag as an unquoted YAML boolean and records `flag_set_by` / `flag_set_at` in the same write via `--by`, matching `task set`

## v0.195.0

- feat: report `EXPIRED_DEFER_DATE` when a task sits at `in_progress` with a past `defer_date`

- feat: `ops.NewLintOperation` now takes a `libtime.CurrentDateTime` so the new rule's "today" is injectable

## v0.194.3

- fix: `task approve --help` now states that an existing `approved_at` is preserved on re-approval, so a reader cannot infer a fresh timestamp from the help text; the approval behaviour is unchanged

## v0.194.2

- fix: `session-self-exit.py` refuses to exit a parked session unless a registered park watch names it — a park with no watch never wakes, so the exit is refused with a message naming the session and the missing watch. Fail-open is keyed on the park producer's presence, never on the store's readability; see `docs/park-watches.md`

## v0.194.1

- docs: `session-close` Phase 4.5 now teaches park registration — a session parking on a clock-bound wait must run `park-event.py register` (with `--task`, `--event` and `--recheck` set to the same `defer_date`) before parking, because the park-due step reads registered watches only and never looks at `defer_date`, so a park with no watch is a session nothing wakes

## v0.194.0

- feat: `task work-on` treats an operator-set flag (`flag: true`, `flag_set_by` operator/legacy) as the approval — a flagged `phase: todo` task advances to `planning` with no `approved_*` write; an agent-set or unattributed flag is still refused

## v0.193.1

- fix: install a pinned, checksum-verified Trivy release instead of piping the upstream install script from `main` into a shell. The previous change fixed the retired apt keyring helper but replaced a GPG-verified install with an unpinned root-level dependency.

## v0.193.0

- feat: add a `check-task-link` gate that fails a PR whose body carries no `Task: <task_identifier>` line, and install Trivy from the upstream script so `test` stops failing on the retired keyring helper

## v0.192.5

- chore: update github.com/bborbe/cqrs to v0.6.16, github.com/bborbe/errors to v1.6.7, github.com/bborbe/kafka to v1.29.14, github.com/bborbe/log to v1.7.9, github.com/bborbe/notification to v0.7.13, github.com/bborbe/validation to v1.5.10

## v0.192.4

- fix: the migrated cask hook no longer fails the install when the downloaded binary carries no `com.apple.quarantine` attribute. `xattr -d` exits 1 when there is nothing to strip, and `run` defaults to `must_succeed: true` — the old non-raising `system_command` did not abort, so the behaviour is preserved with `must_succeed: false`.

## v0.192.3

- chore: migrate the Homebrew cask quarantine hook from the deprecated `install` stanza to `install_steps` (goreleaser#6873) and bump the goreleaser action pin to v2.20.1 so the new key is accepted

## v0.192.2

- chore: update Go to 1.27.4 and github.com/bborbe/collection to v1.21.7, github.com/bborbe/time to v1.27.28

## v0.192.1

- chore: update github.com/bborbe/collection to v1.21.6, github.com/bborbe/errors to v1.6.6, github.com/bborbe/kafka to v1.29.13, github.com/bborbe/log to v1.7.8, github.com/bborbe/notification to v0.7.12, github.com/bborbe/time to v1.27.27, github.com/bborbe/validation to v1.5.9, github.com/onsi/ginkgo/v2 to v2.34.0, golang.org/x/sys to v0.50.0, golang.org/x/term to v0.48.0

## v0.192.0

- feat: **the approved-row admission cap is REMOVED from `task approve`** — approval is unbounded and never refuses on a count of approved rows. The cap guarded an auto-open path that no longer exists: what opens a task is governed by flag provenance, not by a count — `/supervisor:open --flagged` opens only rows whose `flag_set_by` is `operator` or `legacy`, so an agent cannot cause an open by approving a row, however many rows are approved. This supersedes and deletes the operator-flagged exemption added in v0.191.0 (it had nothing left to exempt). The spawn caps (`spawn.maxConcurrent`, `maxConcurrentHard`) and the manager caps are untouched.

## v0.191.0

- feat: `task approve` exempts a row the operator flagged (`flag: true` with `flag_set_by: operator`) from the approved-row admission cap, so the operator can always approve a row they deliberately picked; the cap itself is unchanged, an unflagged row and a row whose flag an agent set are still refused at 110, and an approved flagged row still counts toward the cap.

## v0.190.0

- feat: `task approve` refuses, writing nothing, when the vault's count of approved rows still on the board (non-terminal rows carrying `approved_at`) is at or above the admission cap of 110, the same operator-attention WIP limit used elsewhere; the count is a conservative superset of the strictly-unstarted set because it includes rows already holding a live session. The already-approved advance path is not gated, an unreadable task list fails closed, and `goal approve` / `topic approve` are unaffected.

## v0.189.1

- fix: `session-self-exit.py` guard 2 no longer treats a registry entry as proof that the session owns `$WEZTERM_PANE`. A headless worker is a real `claude --print` process with a pid and a registry entry (`entrypoint: sdk-cli`), and it inherits its spawner's `$WEZTERM_PANE`. `owns_pane()` returned `(True, '')` for it, so a parked or finished worker could reach `wezterm cli kill-pane` against its manager's tab. Ownership is now a tty match: the pane's `tty_name` from `wezterm cli list --format json` must equal the controlling tty of the registry `pid`. A headless worker has no tty (`??`), so it refuses with `pane <N> is not owned by this session`. Any unreadable listing or pid also refuses. `owns_pane()` never reads `entrypoint`. The `sdk-cli` park refusal stays as a second, independent guard. New seams `WEZTERM_PANES_FILE` and `PID_TTY_FILE` drive the tests.

## v0.189.0

- fix: `task approve` advances a `phase: todo` task that already carries `approved_by` and/or `approved_at` to `planning`, preserving the existing record untouched and resolving no owner, instead of refusing it and deadlocking the approved-but-unopenable row; presence is read from the key set so a null-valued `approved_by:` counts as a record, matching the lint rule. Rows past the inbox, a blank `--by`, an unowned row with no approval record, and a terminal `completed`/`aborted` row still refuse.
- feat: `task lint` reports the new fixable `APPROVED_RECORD_IN_TODO_INBOX` finding for a task carrying an approval record at `phase: todo`, and `--fix` advances the phase to `planning` while leaving the record verbatim; a terminal `completed`/`aborted` row is reported non-fixable with its status named, and `task approve` refuses it too, so neither verb produces the `completed` + `planning` pair `checkPhaseRegression` rejects.

## v0.188.3

- docs: **plan-task's fix loop now enumerates a defect CLASS on the second sighting instead of fixing the instance.** A seven-round planning run on 2026-10-22 fixed the same class five times — evidence naming an artifact or a probe that does not hold up — because each round repaired only the criterion the auditor named. The rule already existed inside the gate (§ 5 *E2E verify subtask* sub-check 4: *"Repetition is the diagnostic"*), but nothing applied it while *repairing*; the loop now says so, and names the auditor sentence that announces it.
## v0.188.2

- chore: restate the `do-not-merge` gate message to name its bypass actors — the Admin repository role and Integration `3907226`, both `bypass_mode: always` in the `master-protection` ruleset — instead of asserting an unqualified block

## v0.188.1

- docs: carry the unreadable-matrix exception into both agents' `<constraints>` and the `docs/task-writing.md` frontmatter template, so "ALWAYS write role/mode" no longer contradicts step 4/8's omit fallback; the rule test's self-check now prints which carrier failed.

## v0.188.0

- feat: **`create-task` writes `role:` and `mode:` at creation.** Both `task-creator` and `task-writer` decide them from the role × mode decision matrix (`claude-supervisor` `docs/role-mode-matrix.md`, cited by path, never restated), taking its defaults (`role: agent`, `mode` per Rule 2) when the body carries no signal, so `/supervisor:open` reads the decision instead of refusing an undecided row. Pinned by `scripts/role-mode-matrix-rule-test.sh`. Depends on the matrix landing in claude-supervisor (bborbe/claude-supervisor#644) and the local marketplace clone being refreshed; until then the agents omit both fields and `/supervisor:open` decides at open time.

## v0.187.3

- docs: state that `hold` is never for a task waiting on an operator decision or answer — such a task stays `in_progress` (open card) or `in_progress` + `defer_date`

## v0.187.2

- fix: `scripts/session-self-exit.py` resolves a session anchored only on a goal or topic page — a goal manager or topic manager — instead of refusing it with `no task carries claude_session_id`. When no task resolves the session, the script reads each vault's `goals_dir` / `topics_dir`, falling back to the same defaults `vault-cli` applies (`Goals` / `23 Topics`), with `GOALS_ROOTS` / `TOPICS_ROOTS` as overrides. It joins on `claude_session_id`, else the session's `metrics_sessions` entry. A task the session holds as `claude_session_id` always wins. A task matched only by handover does not outrank a page the session still holds, and every held page must pass. When no held task decides, an unreadable task or page file refuses. A headless SDK query never exits on a goal/topic anchor, because it inherits its spawner's pane. Goal/topic terminal-state rule: the session may exit when it has handed the page over, when the page is `completed` or `aborted`, or when the page is parked on a future `defer_date`. It may not exit while it still holds a non-terminal page. The task rule does not transfer, because a goal stays `in_progress` across many sessions. The refusal now reads `no task, goal or topic carries claude_session_id <sid>`.

## v0.187.1

- fix: `goal set` / `topic set <name> claude_session_id <id>` now record the displaced owner in the page's `metrics_sessions` (`session_id` + `started_at`, the shape `goal work-on` / `topic work-on` already write) before overwriting the stamp, in the same write. A first bind, a re-set of the same id, a blank value, and a display-name → uuid rewrite (vault-ui's session resolve) record nothing.

## v0.187.0

- feat: `task lint` / `task validate` report a new non-fixable `HOLD_WITH_DEFER_DATE` finding for a task parked at `status: hold` that still carries a `defer_date`; the finding names both resolutions (promote to `in_progress`, or clear the date). Tasks created by the recurring task creator (`created_by: recurring-task-creator`) and tasks with a non-empty `recurring:` key are exempt because their `defer_date` is a schedule date. `task defer` now promotes a `hold` task to `in_progress` in the same write.

## v0.186.2

- fix: `goal work-on` / `topic work-on` no longer overwrite a session that claimed the page during the headless turn. The persist stamps `claude_session_id` only when it is still empty; when another session holds it, that session keeps the stamp and the binding session is recorded in the page's `metrics_sessions` with its turn-start time. An uncontended bind is stamped as before and adds no entry.

## v0.186.1

- fix: `session-self-exit.py` no longer refuses on the closer card a session mints at its own turn end. The `Stop` hook opens that card as a `question` whose `cleared_by` is `{"event": "SessionEnd"}`, so only the session's own end clears it — and the exit gate is what stood between the session and that end, making the refusal a deadlock by construction. Every finished worker that reached the gate with a `👤 You:` panel behind it parked until a human closed its tab. The store cannot separate the two (the watcher forwards neither `event` nor `cleared_by`, so a closer and a real `AskUserQuestion` both arrive as `pick` / `hook` / `message`); the gate now joins the store's `dedup_key` to the hook's own `<sid>.events.jsonl` and skips only a record minted by `Stop`. Every other open card still refuses, and an unreadable mint log still refuses — fail-closed, as before. Neither input's shape is assumed: a truncated UTF-8 sequence from a hook killed mid-write, a valid-JSON non-object such as `null`, an unhashable `item_id` or `dedup_key`, and a non-object store element are all skipped rather than raising, so the gate keeps its named refusal instead of dying with a traceback.

## v0.186.0

- feat: **remove `manager_session_id` from the list read model.** Goals and topics now record the session serving them in `claude_session_id`, the same field a task uses, so `TaskListItem.ManagerSessionID` and the `manager_session_id` key in every `* list --output json` payload are gone. **Breaking change, on two surfaces:** the exported `TaskListItem.ManagerSessionID` Go field is gone, so any external consumer of `pkg/ops` fails to compile rather than silently reading zero; and the `manager_session_id` key disappears from every `* list --output json` payload. The only consumer found in a sweep of the three repos and both vaults was vault-ui, which now reads `claude_session_id`. `scripts/session-close-goals.sh` reads `claude_session_id` first and falls back to the retired key, so it keeps working against pages that have not been migrated yet.
  Observed on this machine, `--vault private-personal`, the goal `GitHub Rate Limits Never Stall the Agent Fleet` whose page carries only the retired key — the session fields of its `goal list --output json` row, before and after this change:
  ```
  before (v0.184.4):  {"manager_session_id": "8885ecfa-3813-4b83-9269-6177b509fca3"}
  after:              {}
  ```
  and a task page that carries the surviving key still emits it:
  ```
  task list --output json, "Goals and Topics Record Their Session in claude_session_id Only":
  {"claude_session_id": "d4d3a390-7142-4618-bc03-aefd44ed868d"}
  ```

- feat: **the retired-key fallback is gone from `scripts/session-close-goals.sh` too**, now that both vaults are migrated — the goal and topic branches read `claude_session_id` alone instead of falling through to the retired key. The shell suite covers the inverted behaviour on both paths: a page carrying `claude_session_id` resolves its manager, and a page carrying **only** the retired key resolves none. Removing it while any page still carried the old key would have been silent, since a page that resolves no manager reads as "free to start one".

## v0.185.1

- fix: `session-self-exit.py` accepts the park shape — an anchored task at `status: in_progress` with a `defer_date` that parses to a future instant now exits instead of being refused as non-terminal, and `session-close` lets that same anchor reach a clean verdict so the exit path is reached at all. A past, date-only, offset-less or unparseable `defer_date` still refuses: a stale row must not free its slot. A headless SDK query refuses the park branch as well — it has no pane of its own and inherits its spawner's `$WEZTERM_PANE`, so exiting would close the spawner's tab; its process ends with its turn and needs no exit step.

## v0.185.0

- feat: `vault-cli goal lint` reports `COMPLETED_GOAL_MISSING_CREATED` on a `status: completed` goal with no `created:` key (the issue is never fixable), and `goal-creator` now writes `created` plus a required `# Definition of Done` section.

## v0.184.4

- fix: every `lint` subcommand now reports a boolean frontmatter field stored as a quoted string (`flag: "true"`) as `QUOTED_BOOLEAN`, and `--fix` unquotes it in place without re-serialising the block. vault-cli already read both forms as true; a plain-text consumer grepping `^flag: true` did not.

## v0.184.3

- fix: **the `task-auditor`'s score is now arithmetic over its own findings, not a band picked first.** The rubric gave five bands (`9-10 Exemplary … 1-2 Significant rework`) and **no rule for placement inside a band**, so the number was a judgement the report never had to justify. Measured: two back-to-back audits of one **byte-identical** file returned **7/10** and **6/10** with *different* findings — one run placed the file at the top of `7-8`, the other in `5-6` — and nothing in either report explained the difference. The score is now derived: start at **10**, subtract **−1.0** per Critical Issue — **a hard-gate failure counts here once; there is deliberately no separate gate bucket** — **−0.5** per MAJOR finding (one MAJOR takes `10/10` to `9.5` — still `Excellent`; three leave the band. The term's job is to make MAJOR findings move the number at all, not to demote on a single one), **−2.0** per adversarial-laziness FAIL (the amount §14's verdict feeds), **−0.5** per Task Scope Fit smell once 3+ apply, plus the DoD adjustments, which now cover **shipping-class** tasks as well as complex ones — §12 requires a DoD there regardless of size, so a simple shipping-class task with none is a MAJOR rather than a free pass, while a task §12 grandfathers (created before `DOD_REQUIRED_AS_OF`, or carrying no `created`) is charged 0 because it is only a WARN — and **a report carrying any Critical Issue is capped at 8.5**, so `Excellent` is unreachable while one is open — **each defect charged once:** a DoD gap takes the DoD term instead of the MAJOR term, a laziness FAIL absorbs the Criticals it names, and smell 8 never counts toward the 3+ threshold — it fires on its own — so it is always charged as a MAJOR rather than costing nothing; clamp to `[1, 10]`, and **state the arithmetic on the score line** (`**Score**: 7/10 (10 − 1 critical − 2 laziness)`) so a disagreement names the finding that differs instead of hiding behind a judgement. ⚠️ **The bands are kept but demoted to description** — they read the resulting number and can never produce it; picking a band first and writing findings to fit is the inversion this removes. ⚠️ **No rounding and no hand-adjustment**: a total adjusted by feel is a second derivation nothing can reproduce, and the readiness ladder reads the number. ⚠️ **A pin test covers the rule's markers.** `scripts/task-auditor-scoring-rule-test.sh`, wired into `make test`, asserts the derivation's markers are present, that the output template carries the derivation slot, and that the retired `**Scoring guidance**` heading stays gone — with a self-check that strips one marker from a throwaway copy and requires it to be reported, so a checker that measures nothing cannot pass. ⚠️ **It is a presence test, not a proof:** it cannot see a contradictory instruction added alongside the markers, and the floor rule (score → band) and the worked examples are not pinned — the five band/Status rows are. Change set: `agents/task-auditor.md`, `scripts/task-auditor-scoring-rule-test.sh`, `Makefile`, `CHANGELOG.md`.

## v0.184.2

- fix: `reflect --non-interactive`'s sensitivity scan is now a probed script, not prose — `scripts/reflect-secret-scan.sh` is the single executable source and `scripts/reflect-secret-scan-test.sh` asserts BOTH directions against a fixture (each secret shape rejected, each innocent string kept), so neither an accept-all nor a reject-all scan can pass. `sk-` is anchored to a token boundary (`task-`, `risk-` and `disk-` no longer match), the `password=` / `token=` / `secret=` shapes require an assignment with a value of 8+ characters so prose about a `token=` field does not fire, and JWT / base64-blob shapes are covered — the base64 class excludes pure hex so a git SHA is not mistaken for a blob. Stripe `sk_live_` / `rk_live_` / GitLab `glpat-` / npm `npm_` keys are covered, `bearer` matches in any casing (HTTP auth schemes are case-insensitive), the key-assignment shape matches the key name case-insensitively and allows a prefix or a `_key` suffix so `PASSWORD=`, `API_KEY=`, `client_secret=`, `access_token=`, `AWS_SECRET_ACCESS_KEY=` and `secret_key=` are caught, a quoted assignment value may contain spaces, a connection string with an empty user (`redis://:pass@host`) is rejected, and an unreadable stdin now fails closed instead of scanning an empty string clean. Neither list is exhaustive — base64url blobs and tokens outside those prefixes match nothing, which the header states and the semantic obligation still covers. `reflect.md` shows the full `REFLECT_SCAN` assignment — appending the filename to the resolved `scripts/` directory — so a literal reading cannot hand `bash` a directory and fall back silently. `commands/reflect.md` keeps the class list as the fallback for an unreachable plugin cache, and a pin keeps the two in sync.
- fix: `reflect`'s NO-ASK terminal line gains a mixed form — `reflect: wrote <N> page(s): [[<a>]]; skipped <M> — sensitivity` — so a run that wrote one page and skipped one for sensitivity records both in one line instead of losing the skip. The full set is `wrote`, `wrote … ; skipped … — sensitivity`, `skipped — <reason>`, and `reflect: failed — <reason>`; `session-close` Phase 9.4 records the same vocabulary.
- fix: `session-close` resolves two prose contradictions — the refused-exit carve-out now states it wins over the goal-anchored block's `⏰ Next:` line, with the combined form given (the goal's next task is kept, the refusal is stated); and the mode-3 advisory tail's "never auto-run" is scoped to a mode-3 session, so it no longer contradicts Phase 9.4's mode-2 auto-run of reflect.
- test: `scripts/mode-membership-rule-test.sh` now pins Phase 9.4's decision rule itself — mode-2-only, and reflect only when BOTH the Phase 8 signal fired and a finding names no existing KB page — with a mutation self-check that removes each of the three conjuncts in turn and requires that conjunct's pin to fail.
- fix: the `reflect.md` NO-ASK scan snippet scans a per-learning FILE instead of a shell variable. Both variable forms fail open: the original only *read* `$LEARNING_TEXT`, so a verbatim paste ran the scanner on empty stdin, and the scanner answers `secret-scan: clean` on empty input — a pass for a text that was never scanned; a single-quoted assignment additionally breaks on an apostrophe in the text, leaving the *previous* learning's value (or a truncated prefix) in place for the scan to pass. Reading a file has no quoting step, so no character in the text can change what is scanned, and `[ -s … ]` makes an empty or missing file produce no output at all — which the surrounding prose already defines as "the scan did not run", never as clean.
- fix: the goal-anchored refused-exit panel no longer prints `👤 You: nothing — session closed` beside an `⏰ Next:` line stating the exit was refused; it reads `nothing — exit refused`, so the panel stops asserting a close that did not happen.

## v0.184.1

- chore: update github.com/bborbe/cqrs to v0.6.15, github.com/bborbe/errors to v1.6.5, github.com/bborbe/kafka to v1.29.2, github.com/bborbe/notification to v0.7.6, github.com/bborbe/time to v1.27.19

## v0.184.0

- fix: `complete-task` and `sync-progress` Phase 6 no longer tell the session to ask the operator for approval before closing — both closer panels now read `👤 You: nothing` / `⏰ Next: /vault-cli:session-close — this session runs it now`, and the session runs the close itself; the approval line minted an attention card for a step the session was already allowed to take, and `session-self-exit.py` refuses while a card is open, so the card held a finished session's pane open
- fix: the self-close is guarded at four failure edges — **no completion** (a probe-established one still reaches the panel), a **recurring** completion (it keeps `status: in_progress`, where `⚪ DONE` is false and `session-close` Phase 4.5 forces mode 3), `sync-progress` Phase 4b passing `--non-interactive` to `complete-task`, and every caller that invokes `sync-progress` from inside its own run and continues afterwards — `session-close` Phase 2, `prepare-compact`, `task-status` — passing the new `--nested` flag; the last two close both halves of the `session-close → sync-progress → complete-task → session-close` recursion and stop a completion inside a compaction or a status check from ending that session. `scripts/closer-panel-rule-test.sh` pins the structure: both panels, all four skip clauses, the `--nested` parse step and its default, and every caller's flag — a deleted panel, a restored approval line, a stripped skip clause, a dropped parse step, a caller without the flag and a missing scan directory each fail, so a later edit cannot drift them with `make test` still green

## v0.183.2

- fix: both goal terminal transitions now write `phase: done` in the same `WriteGoal` that writes the terminal status — `goal complete` and `goal set <name> status completed|aborted` no longer leave a completed goal at a non-terminal phase; non-terminal status writes and non-status keys leave the phase untouched.
- fix: lint `STATUS_PHASE_MISMATCH` now accepts `phase: done` on an `aborted` page as well as a `completed` one, so repairing an aborted goal to `phase: done` no longer trades a Rule-1 error for a Rule-2 error; `in_progress` with `phase: done` is still reported.

## v0.183.1

- fix: skip the permission-denied storage specs when the test process runs as root — root bypasses directory permission bits, so the read-only-directory error they assert can never occur, and the dark-factory container runs as root while the host and CI do not.
- fix: replace the two interval expressions in the test scripts with portable equivalents — mawk (the container's awk) silently ignores `{n,m}`, so the `## Goals` heading regex matched nothing and three `update-topic-goal-entries` cases reported "no Goals section".
- fix: stop the `step` extractor in `struck-row-rule-test.sh` exiting early, which SIGPIPE'd its producer under `set -o pipefail` and reported a present pattern as missing once the section exceeded the pipe buffer.
- fix: bump `golang.org/x/net` to v0.62.0 for GO-2026-6860 and GO-2026-6866, which turned the `vulncheck` gate red on master.

## v0.183.0

- feat: add `storage.PatchFrontmatter`, which rewrites only the named top-level frontmatter keys and leaves every other byte of the block untouched, so a caller that changes one key no longer produces a diff across the whole block. `SerializeFrontmatter` is unchanged.

## v0.182.1

- fix: `goal-creator` no longer accepts a symptom-shaped description as the goal title — an explicit symptom-pattern list plus a self-check, added after a v0.182.0 dry run still returned "Recurring Operator Gates Are Fixed Once" verbatim

## v0.182.0

- feat: creators and auditor apply a naming method — `goal-creator`, `task-creator` and `task-writer` derive the title through the five-step method in `docs/goal-writing.md` / `docs/task-writing.md` § Naming Method instead of echoing the description, and `goal-auditor` warns when a goal title names one symptom while its criteria cover a wider scope

## v0.181.0

- fix: `session-close` mode 2 no longer ends on an operator `pick any` wrap-up menu — the session takes the reflect default itself (Phase 9.4: `/vault-cli:reflect` only when the Phase 8 reflect signal fired *and* the session recorded a finding that names no existing KB page, else nothing) and exits via `session-self-exit`; the menu minted an attention card that made `session-self-exit.py` refuse, so a finished worker held its pane open until a human answered
- feat: `reflect` gains a `--non-interactive` contract (no vault picker, no learning picker, no `Proceed?` prompt; takes every significant learning, prefers ENHANCE over a near-duplicate, ends on one `reflect: wrote …` / `reflect: skipped — …` line) so a caller can run it without blocking the session it is closing

## v0.180.0

- feat: export `storage.SerializeFrontmatter` so a caller writing the rendered bytes through a remote store renders through the same serializer as every vault-cli write path instead of marshalling YAML itself

## v0.179.1

- chore: update github.com/bborbe/collection to v1.21.4

## v0.179.0

- feat: add per-vault `worker_launcher` and `manager_launcher` config keys with `GetWorkerLauncher`/`GetManagerLauncher` accessors that derive the role sibling of `claude_script` when unset (only when the candidate exists), and emit the resolved values from `config list --output json`

## v0.178.3

- chore: update github.com/bborbe/collection to v1.21.3, github.com/bborbe/cqrs to v0.6.13, github.com/bborbe/errors to v1.6.4, github.com/bborbe/kafka to v1.28.6, github.com/bborbe/log to v1.7.5, github.com/bborbe/notification to v0.7.4, github.com/bborbe/time to v1.27.18, github.com/bborbe/validation to v1.5.6, github.com/onsi/ginkgo/v2 to v2.33.1, github.com/onsi/gomega to v1.44.0, golang.org/x/sys to v0.49.0, golang.org/x/term to v0.47.0

## v0.178.2

- fix: **`scripts/resume-block-card-rule-test.sh` and `scripts/checkpoint-state-rule-test.sh` pass inside the Alpine github-update-go-agent image.** Their unreadable-file self-check passes a directory to `grep -qF` and expects exit 2. BusyBox grep exits 1 on a directory, which reads as "no match", so `make precommit` exited 2 in every vault-cli update-go Job while passing on macOS. Both helpers now report `UNREADABLE` for any non-regular file before calling grep, so the check no longer depends on how grep treats a directory.

## v0.178.1

- fix: **`/vault-cli:update-topic` reads goals grouped under `###` subsections.** v0.178.0 bounded the Goals section at the next heading of *any* level, so it stopped at the first `### ` and read only the entries above it: on `Development Pipeline Throughput`, whose 31 entries keep 29 of themselves inside `### Lever A/B/C/D`, it reported **28 goals missing against a true diff of 0** and would have duplicated them all into `## Goals`. The bound is now **level-relative** — `## Goals` runs to the next `#` or `##`, `# Goals` to the next `#` — which keeps the protection against a sibling section while including the grouping the page actually uses. ⚠️ **The entry rule is now a shipped, tested script** rather than prose the model re-derives each run: `scripts/update-topic-goal-entries.sh` prints `<name><TAB><status token or "none">`, exits **3** on a page with no Goals heading instead of printing an empty list (which reads as "page matches disk" and would propose adding every tagging goal), and `scripts/update-topic-goal-entries-test.sh` pins the grouped-page case, the H1 case, a deeper `####` sub-grouping that must not end the section, a numbered list item and a bold prose line that must not be entries, and the token rule. ⚠️ **The status token is the first backticked span that is a known goal status**, not the first backticked span: a real entry reads ``— SC5 lever on `intake/spec`, `in_progress` (phase `planning`)``, where the first span is a flow-stage name and taking it would rewrite the wrong token.

## v0.178.0

- feat: **`/vault-cli:update-topic` reconciles a topic page with disk.** A new slash command plus `topic-manager-agent` propose every goal whose `topics:` names the topic but which is absent from the page's `## Goals`, refresh each listed goal's status token, re-date `# Current Reading` and append a dated `# Progress` entry. ⚠️ **Additions are confirmation-gated, never silent**, and the agent never removes a listed goal — a cross-topic goal already listed is left alone. ⚠️ **Only the status token is rewritten**, so an entry carrying no token keeps its clause, and no counter or computed summary is ever written (`# Status Summary` stays hand-written). Topic detection stays inline in the command, as `commands/execute-topic.md` documents: a sub-agent cannot see the parent conversation, so the resolved page path is passed to the agent as `ARGS`. Under `MODE: tool` the agent prints the proposal and writes nothing. ⚠️ **`--non-interactive` is stripped before topic detection** and never prompts, per the repo's NO-ASK contract: leaving the flag in the argument list would make detection glob for its literal text, and prompting headlessly is a hang, so an ambiguous match stops with an error instead. ⚠️ **Membership is a shipped, tested rule** — `scripts/update-topic-taggers.sh` reads the `topics:` field (never the whole file) and matches whole elements (never substrings), and `scripts/update-topic-taggers-test.sh` pins the spaced-folder, field-scoping and `German`-vs-`German-Spanish` cases in the `make test` target.

## v0.177.0

- feat: **A vault can name its default A2A cluster.** A config entry gains `a2a_default_cluster`, a cluster **name** (`nukedev`, never a target string `k8s:nukedev`), set with `vault-cli config set-a2a-default-cluster <vault> <cluster>` and emitted in `config list --output json` so a consumer can resolve it without parsing the YAML. The value is validated on write as an RFC 1123 label (lowercase alphanumerics and interior hyphens, at most 63 characters), which is the shape a Kubernetes cluster identifier takes — an unknown-but-well-formed name is accepted here and refused by the consumer, because the cluster set is that side's knowledge, not this repo's. ⚠️ **Reading never validates**: a hand-edited malformed value still lists, emitted verbatim, because refusing it would turn a config typo into an unopenable vault. ⚠️ **Both tags are `omitempty`**, so a vault that names no default round-trips unchanged and `scenarios/001-config-list.md`'s exhaustive key set for the `minimal` vault still holds. A refused value or an unknown vault writes nothing — the config file is byte-identical afterwards. Documented in `docs/a2a-default-cluster.md`.

## v0.176.2

- fix: `vault-cli task set <task> claude_session_id <new>` appends the displaced owner to `metrics_sessions` before writing the new id, so a session handed off by a take-over stays resolvable by `session-self-exit.py` and `close-worker.py`. A first bind and a re-bind to the same value append nothing; the completion and spawn-failure clears are unchanged.

## v0.176.1

- fix: **`session-close`'s mode-2 closer is now a combinable menu, so a session that wants both the reflection and the self-improvement can answer for both on the attention board.** The closer emitted `pick — 1. /vault-cli:reflect · 2. /coding:self-improve · 3. nothing — close`, and a closer reaches the board with no `tool_input` at all, so the card declared no cardinality and rendered as radios with "(pick one)" — the operator could answer "1 + 2" in the console and not on the board. It now emits `pick any — …`, the combinable form the global closer rule defines: checkboxes on the board, with `nothing — close` last and exclusive, so the escape clears the other picks and any pick clears it. The producer half ships in `bborbe/claude` (the `Stop` hook that parses the marker and marks the last option exclusive) and the rendering half in `bborbe/attention-controller` v0.61.0 (the `exclusive` field and its board rule); an older board ignores the unknown field and renders the escape as an ordinary checkbox rather than rejecting the card. `commands/session-close.md` only — no Go change.

## v0.176.0

- fix: `session-self-exit-test.sh` binds an ephemeral port instead of the hardcoded 18099, so `make test` no longer fails on a host where anything else already holds that port — the stub server failed to bind silently and the test read the other server's directory as a 404. A stub server that never answers now fails loudly instead.
- feat: Add `GoalApproveOperation` and `TopicApproveOperation`, which move a `phase: todo` row to `phase: planning` and record `approved_by` / `approved_at` in one write; a row outside the approval inbox, or one already carrying an approval record, is refused with nothing written.
- feat: Add `vault-cli goal approve` and `vault-cli topic approve`, the CLI surface over those operations (`--by` defaults to `operator`, an empty `--by` is refused, and a refusal exits non-zero in both plain and `--output json` modes). `goal set … phase planning` and `topic set … phase planning` on a `todo` row are now refused and point at the approve verb.

## v0.175.1

- fix: `scripts/session-self-exit.py` lets a session that was handed off from a task exit. When `claude_session_id` has moved to another session, the task is resolved through its `metrics_sessions` instead, and that branch skips the terminal check — its own work is already on the record. The pane-ownership and open-card guards still refuse.

## v0.175.0

- feat: `vault-cli goal set` and `topic set` accept the full canonical task phase set (`todo`, `planning`, `execution`, `ai_review`, `human_review`, `done`), and an invalid phase now exits non-zero with the validator's message listing the accepted values, rendered from the enum collection so the list cannot drift. `in_progress` stays a task-only alias and is still rejected.

## v0.174.1

- fix: `session-close` prints its open-goal status lines from a new `session-close-goals.sh` resolver and requires the closer to reproduce them, so a close can no longer drop the line silently. Measured 2026-10-20: one real close ran the phase's own lookup, received `status=in_progress`, and emitted no goal line at all.

## v0.174.0

- feat: `session-close` stops asking the operator to confirm a parent goal left `in_progress`. Phase 4.5 now splits the two cases it used to merge: a goal with **≥1 open task** is the ordinary steady state (goals span 1–4 weeks, sessions do not) and its status is the manager's own write, so it emits one report-only information line — `goal <title>: in_progress, <n>/<m> SC — managed by <manager>` (or `— no live manager`) — and never an outstanding item, `approve:` line, or `AskUserQuestion`; a **closable** goal (every task terminal, every SC ticked) still owes a decision, so it is `SendMessage`-routed to its live manager (`manager_session_id` from the goal page, else the topic page whose `## Goals` lists it, verified with `session-liveness.py --check` — only exit 0 `LIVE` counts) and falls back to today's operator line when no live manager resolves. The anchor-task block is unchanged. Change set: `commands/session-close.md`, `CHANGELOG.md`.

## v0.173.0

- feat: `session-close` now releases a finished worker's spawn-cap slot. On a clean verdict (mode 1 — no outstanding item, no open gate) it runs `scripts/session-self-exit.py`, which ends the session's own WezTerm pane only after re-verifying every condition on disk: a session-registry entry names this session, so it owns its pane (a headless worker has none and inherits its spawner's `$WEZTERM_PANE` — killing that pane would close the manager's tab); the task carrying its `claude_session_id` is `status: aborted`, or `status: completed` with `phase: done` and zero `[ ]` / `[/]` boxes (`hold` is parked, not finished); and the attention store holds no open card for the session, where an unreachable store refuses rather than reading as clear. Any failed condition prints `SELF-EXIT: stay — <reason>` and leaves the session alive; a session with outstanding items is never auto-closed. The script takes no approval prompt and never touches `spawn.maxConcurrent`. Change set: `commands/session-close.md`, `scripts/session-self-exit.py`, `scripts/session-self-exit-test.sh`, `Makefile`, `CHANGELOG.md`.

## v0.172.2

- fix: operator-prompt count no longer counts three measured classes of transcript row that pass every existing signal check but are not prompts the operator typed: attention-board answers (text starts with `Operator answer, via attention board:`), `!` shell input (text starts with `<bash-input>`) and rendered prompt echoes (text starts with U+276F followed by a space). Attention-board answers are operator input but not operator *typed* prompts, so the typed criterion excludes them. The exclusion applies to both modern and legacy transcript rows, and the legacy-only noise list keeps its existing scope. `<command-name>` and `<command-message>` slash-command rows still count, `metrics_interaction_count` still counts every `type:"user"` entry, and the stored metric's meaning is unchanged. The 2026-10-18 sample measured 611 over-counted entries (12.2%) against a ±5% acceptance bound. Change set: `pkg/ops/interaction_count.go`, `pkg/ops/interaction_count_test.go`, `README.md`, `commands/complete-task.md`, `CHANGELOG.md`.

## v0.172.1

- docs: The Evidence Shape table's **Negative evidence** row now shows a diff scoped to the task's own changed set — `git diff --numstat -- <paths this task changed>` — and forbids the whole working tree, because sibling sessions' edits share the checkout. A whole-tree `numstat` criterion reads satisfiable in a shared checkout and is not, so the canonical vocabulary both `task-auditor` and `plan-task` cite taught an unsatisfiable probe.

## v0.172.0

- feat: Completion now writes `metrics_operator_prompt_count` beside `metrics_interaction_count`, measuring only the prompts the operator actually typed: tool results, `isMeta` injections, non-human `turnOrigin` values (`scheduled`, `task_notification`, `peer`), `system` `promptSource` entries and the known legacy noise prefixes are excluded, while `<command-name>` and `<command-message>` slash commands still count. The field is written in the same completion mutation as `metrics_interaction_count` and is absent when the task has no `metrics_sessions`; `metrics_interaction_count` is unchanged and still counts every `type:"user"` entry. `vault-cli rollup weekly` now prints `Operator prompts` beside `Human interactions`, summing `metrics_operator_prompt_count` over the week's tasks and carrying the existing `no data` / `no recorded counts` sentinels instead of a forged zero; the JSON output gains an `operator_prompts` key. Change set: `pkg/domain/task_frontmatter_metrics.go`, `pkg/ops/interaction_count.go`, `pkg/ops/complete.go`, `pkg/ops/rollup_weekly.go`, `pkg/cli/rollup.go`, `mocks/interaction-counter.go`, tests, `README.md`, `commands/complete-task.md`, `CHANGELOG.md`.

## v0.171.2

- fix: `rollup weekly` skips task files it cannot read or parse and names them on a final `skipped:` line and a `skipped` JSON array (always an array, empty when nothing was skipped), instead of aborting the whole week's report; a walk-level failure such as a missing `tasks_dir` still errors. Backed by a new `TaskStorage.ListTasksTolerant` that returns the readable tasks plus the sorted, control-character-sanitised `tasks_dir`-relative names of the files it skipped.

## v0.171.1

- fix: `work-on-task-assistant` § Session connect now detects the current session deterministically from `$CLAUDE_CODE_SESSION_ID`, falling back to a title match only when it is unset — and the fallback tolerates the supervisor's truncated spawn title. A supervisor passes a caller-chosen short label, so the spawned title is `⚙ <short label>`: decorated **and** usually a truncation of the task name. The guard's exact-equality compare returned zero for every such spawn, so the task kept whatever `claude_session_id` it already held (often a dead session) and every supervisor-spawned worker failed to connect. The fallback mirrors `claude-supervisor`'s `_matches_one_title`: exact match first, then a prefix of at least 20 characters (`_TRUNCATION_MIN_PREFIX`) that identifies exactly one live session; an exact match always wins over a prefix, and an ambiguous tier refuses rather than picking. New `scripts/session-connect-fixture-test.sh` extracts the guard's bash block from the agent file and runs it against synthetic transcripts — env-var path, exact title, unique 30-character prefix, 19-character prefix refused, shared prefix refused — wired into `make test` with a self-check proving the env-var branch's absence fails the suite.

- fix: `session-close` removes a finished worktree without asking — for real this time. v0.169.1 added the three no-ask conditions, but the unconditional *"Surface in Phase 9 as outstanding"* instruction stood **above** them, so a session reading Phase 3.5 top-down executed the listing first and asked anyway. Observed 2026-10-18 on `claude-supervisor-receipt`: the session created the worktree itself, merged its branch 36 minutes earlier (`ed056aae`), read `merged, clean` in its own session-close output — and still emitted `approve: git worktree remove`. The removal conditions now come first, the Phase 9 template and its three still-asks cases follow them, and the block states outright that the two arms are exclusive.

## v0.171.0

- feat: Expose `manager_session_id` on every `list --output json` read model (`task`, `goal`, `topic`, `theme`, `objective`, `vision`), populated verbatim from page frontmatter and omitted when absent, so consumers can classify a page against the manager session that armed it.

## v0.170.2

- docs(plan-task): close two gaps the 2026-10-18 TeamVault planning run exposed. (a) **The exit condition and the auditor's *Critical Issues* section disagreed.** § 7 exits at `score ≥ 8` with the hard gates green, but nothing said whether the auditor's Critical Issues block — so the run looped six times at ~80k tokens per audit round after the gate was already met at round 1. Now stated: a Critical Issue blocks only where it also fails one of the nine hard non-negotiables; otherwise record the remainder and exit. (b) **Probe expected values were unchecked.** § 5's producer rule covered a probe naming an artifact nothing produces, but not a probe whose *expected value* is wrong: a criterion asserted `curl … /groups/` prints `200` for a view decorated `user_passes_test(lambda u: u.is_superuser)`, where a correct deploy returns `302` — the probe could never pass and would have read as a broken deploy. Both carry the observed case inline.

## v0.170.1

- fix: `/vault-cli:plan-task` § 5 sub-check 3 names a **third** falsifiability failure shape — *the probe's own invocation silently filters out its target* — so a well-formed command whose own defaults drop the rows that matter returns a clean empty result that reads as "nothing there". Sub-check 3 previously enumerated two shapes (a short-window absence assertion, and a constructed probe whose input shape the system never emits), so a criterion matching neither read as passing whatever its actual discriminating power. Both observed instances are cited with their actual output rather than their assumed output: `git log -S` returned 5 commits at probe time and **neither** target, because both targets are merge commits and the pickaxe skips merges by default; and a `grep --binary-files=without-match` sweep returned nothing while the string sat **twice** in a Claude Agent SDK binary under `server/node_modules`, the flag having been chosen deliberately to suppress noise. The shape carries two required fixes — prove the probe detects a **known positive** before recording a negative, and lift the filter deliberately by naming the flag (`-m` for `git log -S`, `-a` for `grep`) rather than widening the search, which timed out over `node_modules`. Mirrored into `docs/task-writing.md` § Evidence Shape, the canonical home both `plan-task` and `task-auditor` cite, so the gate and the guide stay in step. Rationale: the knowledge pages already carried both instances and the general rule (*"require the negative direction to actually fire, once, before trusting the positive"*); what was missing was the **gate**, so the failure surfaced at review cost instead of planning cost.

## v0.170.0

- feat: `vault-cli:plan-task`'s fix loop now applies a gap that carries a stated fix and no genuine alternative, and asks the operator only for a real fork. It previously put every auditor finding to the operator as an `AskUserQuestion`, so a gap whose only defensible outcome was the one already written down still cost an interrupt — two workers hit it on 2026-10-17, and in both the operator picked the recommended option every time while the goal's manager independently gave the same answers. (A third was reported by the manager but carries no `AskUserQuestion` in its transcript, so it is not counted.) The loop now classifies each gap by one question ("is there a second answer I would defend?"), applies one-fix gaps via `Edit` and reports them as `🔧 Applied: …`, and reserves the question for two-or-more genuine outcomes or an operator-only decision. A gap whose options would read *"(Recommended) do X · 2. do nothing"* is named as a one-fix gap wearing a menu. Applied fixes still re-enter the same `Score: X → Y` cycle and the `≥ 8` gate is unchanged; the record is kept — every applied fix is printed and any that changed a criterion's claim is recorded in the task's `# Progress`, so the classification removes the question and never the audit trail. Three gap classes still always ask: an unevidenced premise (the fix is a read only the operator can vouch for), a misread operator quote, and a scope change. `--non-interactive` is untouched — its short-circuit still edits nothing. Rationale: `agent-cmd/no-user-prompts`, applied to plan-task's own fix loop.

## v0.169.5

- fix: `vault-cli:work-on-task-assistant` no longer states conclusions from evidence it merely grepped, and its report block list is declared closed. Dispatched 2026-10-17 to find a task and its guides, the agent added an unsanctioned `🔬 Independent read-only corroboration` block asserting the router log held "exactly one request" in a window that held 16 (five PIDs across four builds), and that "the absence of any worker-attributable line means the request did not arrive" — the opposite of the truth, since that router sampler-gates successful requests out of the log while always logging failures. The owning session had to re-derive both claims, and taken at face value they would have inverted the diagnosis. A second rule requires any inference to be marked `(inference — unverified)`: a log the agent did not write may be sampled, truncated, or shared by concurrent writers, and its silence rarely means absence.

## v0.169.4

- fix: `/vault-cli:session-close` no longer emits `⚪ DONE` on a carried-forward `in_progress` anchor. The mode gate deliberately lets a task the operator already resolved this session reach the clean verdicts, but every clean-verdict block in § Closer panel prescribed `⚪ DONE` — which `~/.claude/CLAUDE.md` names an anti-pattern while the anchored task still reads `in_progress`, requiring 🔵 READY / 🟡 WAITING / 🔴 BLOCKED in its place. The two rules are not reconcilable by wording: the command's own § Closer panel says *"verbatim, no rewording"*, so a session reaching mode 1 or 2 with a carried-forward anchor had no legal closer to emit. Closing a session is not the same claim as the task being finished, so the rule now keeps the block's body unchanged and swaps its `⚪ DONE` line for the panel the anchor's own state calls for — 🟡 WAITING with `later (on <trigger>):` when every open item is clock-bound, 🔵 READY when the next step is the operator's. Only the anchor's own status licenses `⚪ DONE`. Measured 2026-10-14 and 2026-10-15: two consecutive runs reached a clean verdict with a carried-forward anchor and had to improvise the panel against this section's verbatim rule, because no block offered one.

## v0.169.3

- fix: `/vault-cli:sync-progress` § Phase 2 reaches its `already synced — no writes this run` short-circuit for an `in_progress` anchor, instead of reporting failure for a record it can verify as present. The short-circuit added in `v0.168.6` was gated *"When a completion was established above"*, so the state the command is most often run in — an anchor that is still open — fell past it to `No task completion or PR detected. Use /update instead for in-progress work.` and STOP. Measured 2026-10-15: the operator ran the command **four times in one session** against an `in_progress` anchor whose daily-note entry already existed; all four stopped at the same line, each costing a full Phase 1–2 sweep (vault config read, session-transcript scan, git probes) and producing an identical report. The gate now reads *"whenever a completion was established above **or** the anchor is `in_progress`"*, and an explicit `in_progress` arm precedes the STOP bullet so the representation check runs first. Still keyed on the representation check rather than on the status alone: an `in_progress` anchor with **no** daily-note entry falls through to the STOP line unchanged. Out of scope: the Phase 1–2 sweep itself (the short-circuit still runs after the completion analysis, so the sweep is not removed — the false failure report and the operator's reason to re-run are) and the close-family loop in `/vault-cli:session-close`.

## v0.169.2

- fix: `/vault-cli:create-task` and its `task-creator` agent no longer fall back silently to the configured default vault. `commands/create-task.md` documented `--vault` as optional with an implicit default, and `agents/task-creator.md` stated it outright (`Defaults: MODE = interactive, VAULT = configured default vault`) — so a task belonging to one vault was placed in another by inference, and the silent fallback is a **third** vault again, wrong for work belonging to any other. Both now resolve the vault from `--vault` or from the cwd, and **ask** when neither determines it — the convention `commands/reflect.md` (*"If cwd is not inside any vault path, ask the user which vault to write to"*) and `agents/graph-auditor.md` (*"ask user which vault to audit; do not guess"*) already carry, so this brings the pair in line with their siblings rather than adding a new rule. Observed 2026-10-15: a task belonging to `seibert-personal` was created in `seibert-brogrammers` by inference and had to be deleted and re-created, costing two `task-creator` runs (~105k tokens).

## v0.169.1

- fix: `/vault-cli:session-close` removes a worktree the session itself created, once it is provably finished with, instead of listing it as an outstanding item and asking for an `approve:` line. Phase 3.5 already detects orphan worktrees with a forge-agnostic merge test, and `~/.claude/settings.json` already allows `Bash(git worktree remove:*)` — so the gate was self-imposed by one sentence: *"Don't auto-remove — the user may have local changes they want to inspect first."* Measured 2026-10-15: the closer `approve: git worktree` key fired in **11 sessions / 26 events over 7 days**, with `remove` following in 12 of 13 sessions. Three no-ask conditions are now stated — the session created the worktree and has finished with it (never its own cwd, which cannot be removed while the session lives), its branch is merged **by the file's own test** (the merge-second-parent match, or the commit count for a squash- or rebase-merged branch; never a forge-specific `gh pr view`), and its working tree is clean — and removal is reversible, since the commits are merged and `git worktree add` recreates the checkout. The still-asks cases are named too: uncommitted work, another session's worktree, or a merge test that cannot be shown. The old blanket prohibition is gone rather than supplemented, and the mode-3 item 3 example now states it covers the still-asks cases only.

## v0.169.0

- feat: a **coverage** action on `task-manager-agent` and `goal-manager-agent` — the reverse map both agents were missing. Each already checked necessity in the forward direction only (`task-manager-agent` § verify step 5: this task → the goal box it serves; `goal-manager-agent` § verify step 8: the goal's tasks → the box each serves), so nothing answered the inverse question: for each open box, what drives it, and what evidence exists for it. The action emits **one row per closure box** — `<box verbatim> | <driving item or "none"> | <evidence: measured(<source>) | asserted | none> | <proposal: create | re-scope | split | diagnosis-task | —>` — for a **goal** subject (boxes: `# Success Criteria` + `# Definition of Done`; drivers: the tasks linked in `# Tasks`) or a **topic** subject (boxes: `# Success Criteria` + `# Completion Gate`, since a topic carries no `# Definition of Done`; drivers: the member goals under `# Goals`), resolved goal-first and reported by kind. ⚠️ **`measured` requires a named source** — the subject's `# Progress` log or a linked artifact that quotes a command result / PR / tag, with the row naming where it was read (`measured(progress 2026-10-10)`, `measured(PR #240)`). A box whose own text quotes a result does **not** make itself `measured`: rating by scanning box text is exactly the string match the rating exists to separate from a real reading, and a `measured` row carrying no source is a defect rather than a pass. ⚠️ **A `none` driving cell must carry a proposal naming the missing prerequisite** — `—` against `none` is an omission, not a pass. Each run ends with a reconciliation line whose parts must sum to the box count, and emits exactly one row per box (count the boxes with `grep -c` to check). `/vault-cli:task-status --coverage` and `/vault-cli:goal-status --coverage` render the table below the anchor pair. Read-only: neither action modifies, creates, re-links or ticks anything, on the subject or on any driver.

## v0.168.7

- fix: `/vault-cli:sync-progress` § 3.4 can no longer act on a ticket the session itself created. The project allowlist gate narrows the detected `[A-Z]+-\d+` set by *project* — but a ticket the session filed has the same project as a ticket it was handed, so "always comment" plus step 4's completion transition would close the very tickets the session had just opened. A new role gate excludes every key the session produced. Observed 2026-10-14: a session built and live-ran a Sentry-review command that **created** 14 BRO bugs (BRO-22248, BRO-22251–BRO-22263); Phase 3.4 detected all 14 and, on completion, would have commented on and transitioned each to Done. The step was skipped by hand, and the one legitimate tracker in the transcript — the goal's own issue — was commented on instead.

## v0.168.6

- fix: `/vault-cli:sync-progress` short-circuits when the session's completion is already recorded. Phase 2 now applies `session-close` § Phase 2's exception test before Phase 3 — if the completion is already represented under today's "What happened today" and no vault-tracked work happened since, it reports `already synced — no writes this run` and stops, instead of paying a full Phase 1–2 sweep to conclude the same thing. Observed 2026-10-14: the operator ran the command twice in one session; the second run wrote nothing, and reaching that conclusion cost a vault config read, a session-transcript scan, git probes, and a Jira issue fetch.

## v0.168.5

- fix: `/vault-cli:session-close` § Phase 4.5 no longer hard-flags a task another live session holds. Its three exclusions — created-this-session, fleet queue task, mirror-promoted — each apply a scope test of the same shape (*"if the `claude_session_id` names this session, or the session actually worked the task, it is an anchor and the gate runs normally"*), but a fourth category fell through the enumeration: a row this session only appended to. Observed 2026-10-14: a session released from its row when the goal manager restamped `claude_session_id` to a peer appended one `# Progress` entry and was hard-flagged as its own anchor, its `approve:` line offering a resolution the operator had already given.

## v0.168.4

- fix: `/vault-cli:session-close`'s orphan-worktree line now removes the worktree by absolute path. It prescribed `cd <parent> && git worktree remove ../<name>`, which is wrong under every reading — the worktree is a sibling of the repo's own parent directory, not a child of it, and the vault's worktree-placement rule forbids nesting it there. Observed 2026-10-12: run from the repo it resolved to `sm-octopus/sm-octopus-dashboard-mdm-moco` and failed with `fatal: '../sm-octopus-dashboard-mdm-moco' is not a working tree`. The same absolute-path form already appeared on the detached-worktree line above it, so the file was internally inconsistent.

- fix: `task-auditor` § 15 now applies the producer rule to every `# Success Criteria` and `# Definition of Done` item, not only the `# Tasks` verify subtask. The plugin already owned the rule in `/vault-cli:plan-task` § *E2E verify subtask present* — *"Every artifact a probe names must exist, and the check is on the producer, not the name"* — but that check reaches only the verify subtask, so neither of the other two surfaces was covered. Observed 2026-10-12: a DoD item requiring *"The merge produced an auto-release tag"* on `seibert-data/dashboard` (0 tags; `docs/dod.md` forbids the `CHANGELOG.md` a tag is cut from) passed the auditor as a **Strength**, credited with *"correctly relying on `autoRelease: true`"* — the declaration read as the producer. The section now names that trap explicitly and flags a producer-less artifact as Critical, with the falsifiable inverse named for the case where the absence is the requirement.

## v0.168.3

- fix: `/vault-cli:session-close` no longer reports the session's own working directory as a mode-3 blocker in Phase 3.5. A worktree whose path is the session's cwd is by definition in use and cannot be removed while the session lives, so listing it as outstanding produced a blocker no run could clear — two consecutive runs emitted the identical `🔵 READY` naming only it. It is reported under a post-close heading instead. Observed 2026-10-12 on `lib-mdm-fix-lint`: genuinely orphaned (branch merged as `e8db2f8d`, deleted from the remote, 0 commits beyond master), yet flagged as a blocker on both runs.

## v0.168.2

- fix: `/vault-cli:prepare-compact` writes its checkpoint as soon as the anchor resolves, and `/vault-cli:post-compact` stops reporting an interrupted run as a consumed one. The checkpoint write was the command's **last** step, so a run interrupted by the very `/compact` it was preparing for left nothing behind — and `post-compact` printed the same clean no-op line for *never written* as for *already consumed*, making an interrupted run indistinguishable from a routine second one. Observed 2026-10-11: `prepare-compact` reached only its compact-safety checks before `/compact` fired; the checkpoint was never written, and the two states had to be reconciled by hand. The command now writes a minimal checkpoint — the resume block's `Next action:`, the anchor identity, and a one-line `State:` — once the anchor is resolved, then overwrites it complete (all four fields plus `## Carry-over items`) after the sweep and checks, so an interrupted run still leaves a usable resume block. `post-compact` splits its no-op into three states rather than two: `Nothing pending — checkpoint already consumed.`, `⚠️ No checkpoint exists — prepare-compact did not complete (or never ran).`, and `⚠️ Partial checkpoint — …` for the case the early write newly creates, where the file exists without a `## Consumed` marker and holds only the minimal write. That third state is load-bearing rather than tidiness: the early write means an interrupted run now leaves a file instead of nothing, so it no longer reaches the absent-file warning, and the partial branch is what carries that incident. A partial checkpoint's missing `## Carry-over items` and `Live background:` are reported as *unrecorded*, never as a clean zero-item pass.

## v0.168.1

- fix: `/vault-cli:session-close` Phase 8.5 surfaces a runbook-improvement gap as a **mode-2 suggestion** instead of a mode-3 outstanding item. The item is advisory — its own verb is "review + edit" and it names no blocking action — so classifying it as outstanding made it forbid the clean verdict and re-emit the same `approve:` line on every run until the operator acted on it. That is a re-ask loop over a note, on a session whose anchored work was already finished, and it is invisible to the operator because the closer looks like any other blocker. Observed 2026-10-11: the identical `approve:` line was emitted across two consecutive closes of a completed health check, and the operator resolved the gap by hand rather than through the loop. The recurrence is not incidental — `Trading - Bot Health Check`'s Change History records a gap on 5 of its last 6 runs, so the path fires on most runs of that runbook. Phase 9's mode-2 list now carries the item alongside the reflect and self-improve suggestions, the mode-2 closer panel gained a `review the runbook gap` option, and the mode-3 header names it as excluded. The closer-panel slot is load-bearing rather than cosmetic: the panel is required verbatim, so a mode-2 body item with no option in it leaves the model no legal output — the same drift, one surface further out, which the bot review caught on the first pass. The mode-2 example's gap counts are now placeholders (`<N HIGH, M MEDIUM>`) rather than literals, and every remaining surface that states mode membership was updated in one pass — mode 1's header and its closer label, the "these items are invocable commands" sentence (the runbook item is not one), and the body list's renumber-from-1 rule. Two consecutive bot reviews each found the same defect class one surface further out, so the last pass enumerated the class rather than patching the instance. A third review then showed that claim did not hold for mode 3's own advisory tail and append rule: banning the runbook item from mode 3 had silently **dropped** it on any session reaching mode 3 for an unrelated blocker — a regression worse than the bug being fixed. The advisory is now surfaced in mode 3's tail alongside reflect and self-improve, and "does not force mode 3" is stated as a different claim from "is dropped in mode 3". `scripts/mode-membership-rule-test.sh` (wired into `make test`) now pins the invariant — all five mode-membership surfaces must name all three signals — because this class recurred three times in one PR and no diff-read catches it. A fourth review then caught it a fourth time, one surface further out again: a prose paragraph under the mode-2 list still read "never the mode-3 one" after the mode-3 tail was added, so the file contradicted itself while every header and fenced block agreed. The test now asserts the whole mode-2 section rather than only its fenced block, and pins the superseded literal; negative controls that restore each superseded wording fail the build, so both pins are known to discriminate rather than merely to pass. A fifth review then caught it a fifth time, in a new shape: a prose paragraph asserting the item "is therefore not what puts a session into mode 2", contradicting the mode-1 header, the mode-2 header, Phase 8.5 and the mode-2 closer rule — all four of which the same PR had already updated. That shape passes every membership assertion, because the paragraph *names* the runbook signal; so the test now carries a polarity pin alongside the membership one, and the class is documented as two-shaped: a surface can omit a signal, or name it and misstate what it does

## v0.168.0

- feat: `/vault-cli:create-task` routes between two writer agents instead of always dispatching `task-creator`. A new `--docs-only` / `--code` flag selects the route explicitly; with neither, the command asks once, and a headless (`--non-interactive`) caller must pass one — the route is never inferred from the title, so two runs on the same title classify the same way. The new `task-writer` agent writes a docs-only task file directly, taking the canonical section set from `docs/task-writing.md` rather than duplicating `task-creator`'s pipeline. The two routes exist because vaults commonly forbid `task-creator` for guides, KB pages, runbooks and notes — the full pipeline's overhead is not wanted for a documentation follow-up — and a vault rule that bans an agent cannot be satisfied by that agent refusing at runtime. `docs/task-writing.md` § Creating a Task no longer states the dispatch unconditionally

## v0.167.4

- fix: bump `osv-scanner` to v2.6.0 and `golang.org/x/net` to v0.60.0 so the Linux vulnerability gates stop failing. v2.3.1 pins `golang.org/x/tools` v0.38.0, whose SSA builder aborts with `unexpected expr: *ast.KeyValueExpr` on the promoted-field composite-literal key Go 1.27 permits in the Linux stdlib, so a repo on the old pin passes locally on darwin and fails only in Linux CI. `x/net` v0.58.0 carries `GO-2026-6603/6610/6611/6612/6617`, which fail both `vulncheck` and `trivy`.
## v0.167.3

- docs: `plan-task` authority check also covers routing a step up a tier — a manager never runs a row's verification or spawns managers, so a worker's SC probe goes to the operator

## v0.167.2

- docs: name the successor writer where `task-creator` step 11b's removal is recorded, and correct the claim that a goal's `# Tasks` list was "derived" — nothing generated it. The writer now lives in the vault it serves, as a `PostToolUse` hook on the task-filing path, so `task-creator` grows no writer of its own

## v0.167.1

- fix: `vault-cli task approve` no longer rewrites `status`, so an approved row keeps its place on the scheduling axis (`next` stays queued, `in_progress` stays active) instead of vanishing from the board

## v0.167.0

- feat: vault-cli task work-on starts and resumes sessions with the task's launcher: (task > goal > vault claude_script); ops.ResolveLauncher / ops.ResolveTaskLauncher exported for vault-ui

## v0.166.3

- docs: document optional `launcher:` frontmatter on tasks and goals (precedence task > goal > vault `claude_script`, no validation) in `task-writing.md` and `goal-writing.md`
- chore: bump Go to 1.27.2, golang.org/x/net to v0.60.0 and golangci-lint to v2.14.0 to clear stdlib/x/net vulncheck advisories

## v0.166.2

- fix: `session-close` no longer re-asks a resolution the operator already gave in the same session. Phase 4.5's goal **and** task branches, the mode-3 closer, and the Phase 9 mode gate now scan the conversation for an explicit resolution ("leave it open", a complete/hold/abort decision, or a `pick`/`approve:` reply naming the item) and carry the anchor forward in one clause in the summary block instead of re-listing it and re-emitting its `approve:` line, so the repeat run reaches the clean verdict. It is re-flagged only when its `status` or its `# Tasks` set changed since; the hard flag on the **first** run is unchanged.

## v0.166.1

- fix: **two residual findings against `commands/post-compact.md` and one against `commands/prepare-compact.md`, all three the same class: a sentence naming a surface that does not render what the sentence says it renders.** `post-compact.md`'s gate bullet declared the rule single-homed in `prepare-compact.md` and then restated it — the two-option floor, the prose-only failure, the `OPEN` / `NOT_OPERATOR_ANSWERED:` vocabulary — so the two homes could disagree, and a session following the narrower one would conclude a gate had closed while it was still owed. It is now a bare cross-reference: this command's own step (reuse the card's item id; post only for a gate carrying none) and nothing of the rule. ⚠️ **The `AskUserQuestion`-in-the-id's-place marker is now reconciled with that bullet's id-presence gate, which is the second finding.** The marker is `prepare-compact.md`'s store-unreachable fallback, written on a path where **no item id could exist** — so the gate read it as neither plainly carried nor plainly absent. It now says plainly that the marker **is** "no item id", so the gate is re-posted rather than read as a satisfied gate. ⚠️ **The third is the two-option bar's missing escape hatch.** A gate with one genuine outcome could be satisfied by inventing a second option — the failure the rule exists to prevent, wearing the shape the rule demands. `prepare-compact.md` now says a gate with **no genuine alternative** is not an `Open decision:` entry — **nor a `gate` carry-over item**, because `post-compact` reads *that* list back as the gate list and would still post it — so it folds into `Next action:` and post nothing. The `--dedup-key` requirement the post-compact bullet dropped is named again where the rest of the post call's argv already lives, and its required-ness was confirmed against `bborbe/claude-supervisor`'s `scripts/attention-ask.py` (`post.add_argument("--dedup-key", required=True)`) — named with its repo because that file is not tracked here, which is why the claim was unverifiable from this one. ⚠️ **And the rule now has a regression guard, which is what makes the single-homing survive the next edit** — `scripts/resume-block-card-rule-test.sh`, wired into `make test` beside the repo's four sibling rule-text guards. It asserts the vocabulary is present in its home **and absent from the consumer**, and falsifies each half against a throwaway copy; the absence half is the one that pays, because a presence test alone was green throughout the drift this PR closes. It pins **six** markers — the three pre-existing literals plus the three behaviours this change adds, since a list of the old ones would guard everything except the edit that made the guard necessary — and it reads **grep's status rather than collapsing it**, so an unreadable file is reported instead of passing as a clean one — the same vacuous-pass class as the missing-file case, which is why both halves separate `0` / `1` / `2+` rather than `0` / non-`0`, and why the self-check now falsifies that surface too. ⚠️ **The `AskUserQuestion` marker's reading moved to its home in the same pass:** the consumer had been stating how that marker reads *in the same sentence* that declared the reading single-homed — the dual-homing this PR exists to remove, reintroduced one sentence further in, and now a marker the guard would catch. Change set: `commands/post-compact.md`, `commands/prepare-compact.md`, `scripts/resume-block-card-rule-test.sh`, `Makefile`, `CHANGELOG.md`.

## v0.166.0

- fix: **the necessity rule is now one rule everywhere, and it is SC + DoD — a goal's one-line summary sentence no longer counts.** The texts disagreed about what "needed" meant: the knowledge-base rule was success-criteria-only, while `verify-goal`, `verify-task`, `goal-manager-agent` and `task-manager-agent` all accepted *{goal sentence, Success Criteria, Definition of Done}*. The sentence is broad by design and nothing closes against it, so accepting it re-admitted the resemblance link the check exists to catch — a task could read as "needed" by a goal whose criteria it advanced none of. All four now test **a named `SC<n>` or a named `DoD<n>`**, with the goal sentence excluded everywhere, and the now-callerless `parse_goal_sentence` operation and its mirror **deleted** — a parser retained for a source that no longer exists is the drift this change removes. `agents/task-creator.md` gains the rule at creation time — the point where a link is actually chosen — as **Goal and topic linkage — the necessity test**: a search may *propose* candidates but only necessity may *keep* one; the keep-table covers `goals:` (`SC<n>` / `DoD<n>`) and `topics:` (a `# Completion Gate` item or `SC<n>`) — the creator now writes a `topics:` field at all, where it previously never mentioned topics, and the rule states plainly that **a topic is not a theme** (a theme carries neither a gate nor criteria, so it is the fallback and never a necessity pass); every created task records its verdict in `# Progress` on **both** body paths (step 9 generates it, step 7 appends it when a `task_template` supplies the body, since step 9 never runs there); and when nothing open needs the task the creator names the likely **missing criterion** rather than forcing a near-miss link or leaving the verdict silent. `scripts/necessity-rule-test.sh` now pins the two-source rule, asserts the creator's necessity section and both verdict forms — previously the largest behavioural change in the rule set had no assertion at all — and asserts each thin command *no longer* names the goal sentence, with a self-check for that negative so a degenerate check reporting nothing cannot pass silently.

## v0.165.5

- fix: **session-connect's title-match scanned the wrong transcript store, and could not descend a symlinked root — so it silently refused on tasks whose owning session was live and titled after the task.** Two defects sit in one line of `agents/work-on-task-assistant.md` § Session connect step 2. (a) `find "$DIR"` does not descend a **symlinked root**: a renamed vault leaves `~/.claude/projects/<enc>` as a symlink to the pre-rename encoding, and the scan returned **0** files while `find "$DIR/"` returned **22** (measured 2026-10-08 on the private-personal vault, whose encoding resolves to a symlink pointing at the pre-rename directory). (b) `$HOME/.claude` was hardcoded, so `CLAUDE_CONFIG_DIR` was never read: a verify or fleet session writes its transcripts under `$CLAUDE_CONFIG_DIR/projects/…`, and measured 2026-10-08 that session's **own** transcript was **absent** from the hardcoded path and present under the config dir (21542 files in the wrong store vs 333 in the right one). Either defect alone makes the guard return zero matches and emit `ℹ️ Session: not connected — 0 matching session(s), refusing to guess`, so `claude_session_id` is never written for a session that is live and correctly titled — and the failure is indistinguishable from genuine ambiguity. The scan now reads `${CLAUDE_CONFIG_DIR:-$HOME/.claude}` and follows the symlinked root with `find -L` rather than relying on trailing-slash semantics. Further members of the same class are corrected with it: `docs/session-liveness.md` — the canonical rule both agents explicitly defer to, which still stated the hardcoded `~/.claude/projects/…` path, so the document and its consumers would have disagreed after this merge — plus `commands/sync-progress.md`, `docs/output-formatting.md` and `commands/task-status.md`, each of which carried the same hardcoded store and would have contradicted the corrected rule. ⚠️ **This does not close the class, and an earlier revision of this entry wrongly claimed it did.** `pkg/cli/cli.go` (`completeInteractionCounter`) still resolves the store as `filepath.Join(homeDir, ".claude", "projects")`, where the defect is worse than a silent warning: it counts user turns from a store that may not hold the session's transcript, so `task complete` records wrong interaction metrics under `CLAUDE_CONFIG_DIR`. `docs/work-on-session-lifecycle.md` and `scenarios/002-task-lifecycle.md` also still name the hardcoded path. Those are deliberately **not** folded in here — the Go site is production code whose metric-count change deserves its own test and its own PR. Both agent paths now emit a `transcript store not found` warning when the store is absent, and the report line must carry it — a wrong store stays distinguishable from a genuine title ambiguity only if the operator-facing report says so, not merely the raw Bash trace. The scan is also bounded with `-maxdepth 1`, and **not** because the store is flat: measured 2026-10-08, 1955 transcripts sit at depth 1 and 19606 under per-session subdirectories (21561 in all). It is bounded because every *titled* transcript is at depth 1 (1766 titled at depth 1, **0** below — the subdirectories hold only untitled `agent-*.jsonl` subagent transcripts, which the strip rule skips anyway), so bounding loses no candidate, cuts the stat walk roughly 11×, and stops a symlink inside the store from widening the scan past it. `-maxdepth` is non-POSIX, so the flag combination was executed on the platform these agents actually run on — BSD/darwin `find` accepts `-L … -maxdepth 1` in this order with clean stderr, which matters because a rejected flag would fail silently into the suppressed stderr and reproduce the very refusal this change removes.

## v0.165.4

- fix: **`/vault-cli:plan-task` must propagate a criterion edit to the sections that restate it.** The fix loop's instruction — *"Apply each answer via `Edit`"* — bounded the edit to the criterion itself, so a reworded criterion left `# Tasks` and `# Definition of Done` still carrying the claim that had just been removed. The next audit then reports the leftover as a *fresh* defect rather than the same one, and the loop repairs the restatement instead of noticing the half-application — one wasted round per restating section. Measured 2026-10-08 on a single task: the auditor named the same half-application in **two consecutive rounds** (*"the SC3 fix never reached `# Tasks` item 3, which still read 'Confirm the notice precedes any retry affordance', the same vacuous claim"*), each costing an audit round and an operator round-trip for a purely mechanical miss. `commands/plan-task.md` § 6 now requires every section that restates an edited criterion — `# Tasks`, `# Definition of Done`, the Summary, `# Out of Scope` — to be edited in the same pass, and names the check that catches it: grep the task file for the old wording before re-running the auditor. `commands/plan-goal.md` restates criteria across its own equivalents (`# Non-goals` where a task has `# Out of Scope`), so it gains a **pointer** to that rule rather than a copy — the rule keeps one home, and the pointer names it.

## v0.165.3

- fix: work-on-task-assistant's session-connect no longer leaves a task owned by a session that has ended. Step 3 was an unconditional "already connected — do NOT overwrite", so once the recorded owner ended and a different session picked the row up, `claude_session_id` kept naming the dead session — and every consumer reads that field as an **ownership** stamp (the manager sweep's orphan predicate, the vault UI's session column, fleet-drive reap, fleet-verify check 3), so a live worker's row rendered as stale-owned on every tick, until a session claimed it. The branch is now conditional on the recorded owner's liveness per `docs/session-liveness.md`: **`quiet`** (transcript stale, no live process) → this session resolves its own uuid by the same title-match the empty-field branch uses, claims the task, preserves the superseded owner in the accumulating `metrics_sessions` entry (which is never replaced), and reports `✅ Session: claimed (<old-id8> → <new-id8>)` — refusing to claim if that match returns zero or multiple uuids, since a guessed id in an ownership stamp is worse than a stale one; **`live`** or **`indeterminate`** → unchanged, no claim and no metrics append, still reporting `ℹ️ Session: already connected (<value>)`. The bound is deliberate, not incidental: an unconditional overwrite is the documented defect in `docs/work-on-session-lifecycle.md`, which launders a false ownership fact into every downstream artifact written while it was wrong and outlives the restore — and claiming an `indeterminate` owner (a detached spawn's fresh transcript) would hard-lock the task against the session actually working it.

## v0.165.2

- fix: **the resume block's `Open decision:` field must be answerable, not a list of names.** A field naming four or five gates in prose asks the operator nothing: it carries no options, cannot be answered in place, and never reaches their board — so a session can report itself operator-blocked for hours while the operator has nothing to answer. Measured 2026-10-08 on a manager session: the resume block read *"FIVE open decisions, all the operator's"* while the operator's own words were *"It's waiting for me, but on the tension board or here, I have no questions hitting my face."* `commands/prepare-compact.md` now requires **every `Open decision:` entry to be backed by an open attention-board card** — posted through `attention-ask.py post` with **at least two `--option` labels**, the card's item id carried on the entry, a one-option card explicitly failing the rule, and an `AskUserQuestion` named as the fallback when the store is unreachable. `commands/post-compact.md` requires the same for the re-emitted block and points at `prepare-compact.md` as the rule's single home.

## v0.165.1

- fix: `/vault-cli:sync-progress` Phase 2 now probes the disk for a completion the conversation no longer shows. The completion arm read phrases only, so a task this session flipped to `completed` before a `/compact` or a `/branch` fell through to the no-completion STOP and was never recorded — the miss surfaced only when `session-close` Phase 7 found no daily-note entry. The probe runs **ahead** of the PR-only arm, over the union of the tasks this session touched and the tasks whose `claude_session_id` or `metrics_sessions[].session_id` names it, and accepts a candidate only when it reads `completed` **and** the vault's git shows `status: completed` arriving after the session started — in the committed history or uncommitted in the working tree, since obsidian-git autocommits on a schedule and a `git log --since` test alone would silently no-op on a just-completed task. That second test is what keeps a side-reference to an already-finished task from becoming a duplicate "Done" entry. The session-start lookup and the flip test both fail closed rather than reporting "no completion" as though the probe had run, and the block states what the entry contains when the probe rather than the conversation established the completion.

## v0.165.0

- feat: goal `# Tasks` entries must name the Success Criterion they close — `- [[Task]] — closes SC<n>` (several: `closes SC2, SC3`; optional `: <clause>`). `docs/goal-writing.md` § Format mandate replaces the old `(→ SC2)` context form. `goal-auditor` reports, as MAJOR under Critical Issues, any entry with no `closes SC<n>` — even when the task fits a criterion by topic — and any entry naming an `SC<n>` the goal does not define. Goals created before `CLOSES_SC_REQUIRED_AS_OF` (`2026-10-08`) are grandfathered to WARN; completed/aborted goals are never flagged. `execute-topic` now names `/verify-topic` as running eleven checks (the vault-local command gains a `## Goals` Completion-Gate reference check).

## v0.164.0

- feat: `verify-goal` and `verify-task` now name **which** of three sources each linked task serves — the goal sentence, a specific Success Criterion (`SC<n>`), or a specific Definition of Done item (`DoD<n>`) — instead of testing success criteria alone, and report `none` when it serves none of the three. A passing verdict must quote the served line **and** the task line that advances it; a match inferred from a task title, a shared theme, or a loosely related criterion is reported `unproven` and counts as a fail, not a pass. A goal carrying no `# Definition of Done` is evaluated over the two sources it has — the absent section is never itself reported as a necessity defect. Struck rows (`- [ ] ~~[[Task Name]]~~`) are dropped from the check on the same rule `get_subtask_statuses` uses, so retired work is no longer reported as not-needed. The semantic anchor's foundation-task path keeps its documented route to a pass: it gets its own `✓` row — `foundation for SC<n>`, quoting the task's own foundation line — instead of being forced into `unproven` by the stricter quotation rule. Two shared operations back the widening: `parse_definition_of_done` and `parse_goal_sentence`. The rule is pinned by a new `scripts/necessity-rule-test.sh` (wired into `make test`), which asserts all three source names and the four-term reconciliation per agent with a self-check; `scripts/struck-row-rule-test.sh` now asserts the struck-row rule per enforcing step rather than per file, since a file-level match cannot tell a dropped step from a present one.

## v0.163.3

- fix: `task-creator` no longer claims `task-auditor` flags a `# Verification` section as a Critical Issue — no such rule exists, and the section is simply not one of the canonical ones. Its step 7 no-template fallback also stops prescribing "a single section heading or an empty body" and now points at step 9's section list, which that fallback had made unreachable.

## v0.163.2

- fix: `complete-task` no longer claims the goal is updated on completion. The goal's `# Tasks` list is a derived copy of the task's `goals:` frontmatter and has deliberately not been written since 2026-09-19 (`pkg/ops/complete.go`); the process step and the success criteria now say so. The daily-note claim is scoped to *today's* note, which is what `updateDailyNote` actually touches.

## v0.163.1

- fix: `task-creator` no longer prescribes a fixed order for the task body sections, and no longer claims `task-auditor` enforces one — the auditor checks that the sections are present, not the order they appear in. `docs/task-writing.md` § Required sections now says the same, and a loaded template's order takes precedence.

## v0.163.0

- feat: Add `vault-cli task answer <task> --answer <index>=<text>` to record operator answers into a task's `Open Questions` section in place — preserving each item's list marker and replacing a previous answer rather than appending a second one — and expose that section as the `open_questions` array on `task show --output json`.

## v0.162.0

- fix: `storage.PageStorage.ReadPage` rejects a page name containing a path separator, so a caller-supplied name can no longer escape the pages directory; the interface now documents that `name` is a bare base name without the `.md` extension

## v0.161.0

- feat: `storage.PageStorage` gains `ReadPage` for single-page reads, byte-identical to the corresponding `ListPages` entry

## v0.160.3

- fix: `sync-progress` Phase 3.4 now gates its Jira progress comment behind a project allowlist (`allowed = ["BRO"]`), checked **before** any lookup. The phase detected tickets with the free-text heuristic `[A-Z]+-\d+` and then commented on every key whose lookup succeeded — treating a successful lookup as proof of relevance, which it is not. Observed 2026-10-06: a decision-register ID (`DEC-79`, from decisions.seibert.group) resolved against a real Jira `DEC` project to an unrelated 2022 closed ticket, so the phase would have posted a progress comment on a stranger's ticket. The pre-existing `IT-*` carve-out is generalised into the allowlist rather than left beside it, so a project that is not listed is skipped silently — no lookup, no comment, no transition, no error or warning — while daily-note detection is unchanged. Change set: `commands/sync-progress.md`.

## v0.160.2

- fix: the task auditor's **Premise Fidelity** pass (§18) gains two clauses. It previously accepted any read the file named — including *"a config"* — as evidence for a premise, with no requirement that the artifact **govern** the claim it is cited for; and it said nothing about what `unverified` means for a **hard gate**, which left an auditor that must return a gate verdict resolving the ambiguity by asserting. Evidence must now be the artifact that governs; naming a governing artifact you have not read **is** the `unverified` case; and an unverified premise never fails a hard gate — it is reported `unverified` with no gate verdict either way, and the pass never asserts the contradicting fact. Grounded in an observed incident: an auditor's hard-gate finding asserted that a vault's MCP server launches from the plugin cache, inferred from the plugin's own `.mcp.json`, while its own reasoning had already named the governing declaration (`~/.claude/mcp-<vault>.json`) and declined to read it — the claim was false, and the session settled it by inspecting ~35 live processes. Change set: `agents/task-auditor.md`.

## v0.160.1

- fix: point `session-close` Phase 7's daily-note flag at the writer that actually works for an `in_progress` anchor. The flag told the reader to run `/vault-cli:sync-progress`, but that command records a *completed* session and declines for an anchor still `in_progress` — exactly the case that raises the flag — so the flag could not clear and named a dead end. It now branches: `/vault-cli:update-task` for an in-progress anchor, `/vault-cli:sync-progress` for a completed one, each phrased as an imperative so a reader agent cannot resolve the flag to the wrong branch. The accompanying note records that `update-task` is itself gated on noteworthy progress, so a session with nothing noteworthy leaves the flag standing on purpose rather than by defect — and the flag no longer restates `sync-progress`'s own decline text, which this file forbids elsewhere as drift-prone. Complements v0.159.1, which gave the `aborted`/`hold` arm a resolution path and left this arm open. Observed 2026-10-06: an in-progress anchor at close, `sync-progress` run twice and declining twice, `session-close` run twice, the flag persisting until the task completed. Change set: `commands/session-close.md`.

## v0.160.0

- feat: the task auditor gains a **Premise Fidelity** pass (§18) and `/vault-cli:plan-task` a matching hard check. Both close a gap the existing checks leave open: a task's `# Impact` or Summary may assert an **empirical fact about the running system** — *"nothing else reads this DB"*, *"the data is disposable"*, *"X is unused"*, *"the functional window is one minute"* — and the checks interrogate the **criteria** (falsifiable? shape-matched?) but never the **premise** beneath them. The auditor now requires such a claim to be evidenced in the file (a query, a log line, a config, an artifact § 17 already resolved) or reported as **`unverified`** with the one read-only command that would settle it — naming the command, never running it, because auditing is a read-only text pass. Grounded in an observed incident: a task claimed *"the data is disposable… nothing else reads this DB"* and was audited 9/10 three times before the claim proved false — the change was built, merged and deployed, then reverted. Reported as `Premise fidelity:` in the Rigor Passes block; §18 Formatting renumbered to §19. Change set: `agents/task-auditor.md`, `commands/plan-task.md`.

## v0.159.1

- fix: record a session whose anchor ended in a terminal non-completion (`status: aborted` or `hold`) by writing the daily-note entry headed with the outcome, instead of declining with `No task completion or PR detected`. An abort is a finished session, and the old gate left `session-close` Phase 7's "run `/vault-cli:sync-progress` before closing" flag with no resolution path at all. The arm resolves the anchor's status by probe (`vault-cli task get … status`), not from the conversation, so it also fires for an anchor aborted in an earlier session or on another branch — the case it exists for.

## v0.159.0

- feat(filename sanitize): sanitize Windows-invalid characters in filenames generated for tasks and goals, and expose it as `vault-cli filename sanitize`.
- fix(filename sanitize): let `vault-cli filename sanitize -` read the name from stdin so an untrusted title reaches the sanitizer as data instead of being spliced into a shell command line, and point the `task-creator` and `goal-creator` agents at a quoted-heredoc invocation of that form. Also trim trailing spaces and dots from the reserved stem before the device-name comparison so `NUL .txt` yields `NUL_.txt`, remove ASCII control characters after the whitespace collapse, and document the `Untitled` fallback, the lossy `:` to ` -` mapping and the `--` escape for a `-`-leading name in the README.

## v0.158.7

- fix(session-close): Phase 4.5 gains a third anchor-gate exclusion for a task the session only **mirror-promoted**. A sync that mirrors Jira state onto the vault — `/jira-sprint-sync` is the one that ships here — writes `status` / `phase` / `assignee` to bring an in-sprint task onto the board, which marks the file "touched" although the session never worked it. Close then hard-flagged that row, and the only honest resolution left was "leave it open", which keeps mode 3 — so a sync-and-close session could never reach `⚪ DONE`. The exclusion reuses the same scope test as the two existing ones: a `claude_session_id` naming this session, or the session actually working the task, keeps the gate. Observed 2026-10-02: close flagged one such row **twice** in a session whose own anchor was already `completed`.

## v0.158.6

- fix(task-auditor): §17 Citation Fidelity reads the revision the task will execute at, not the checkout at hand. A task that says "start from fresh `origin/master`" is executed against *that* revision, but the pass opened whatever tree was local — so on 2026-10-02 it reported a cited line as 161 from a checkout 4 commits behind, while `origin/master` carries it at 209, and the worker applied the wrong number. The pass now checks `git status -sb` on the cited repo and reads behind-revision artifacts with `git show <revision>:<path>`, stating which revision it read when the task names none. A path that resolves in several local checkouts is now reported as under-anchored, asking for `<repo>@<sha>:<path>`.
- fix(task-auditor): the DoD section's Reference-checks line resolves `[[Closure Patterns]]` / `[[Goal Closure Checklist]]` in the task's own vault before recommending either. A wikilink resolves only inside the vault holding the page, so recommending one the target vault lacks yields a dead link and costs the worker a verification round — on 2026-10-02 it recommended a `private-personal` page for a `seibert-personal` task, and the recommendation survived a re-audit before the worker disproved it by grepping the vault.

## v0.158.5

- fix(work-on-task, plan-task): a worker session now also posts its questions to the attention controller, not only to its manager over `SendMessage`. Both commands already told a spawned worker to send content questions upward, and both justified it with the claim that the send "makes the question visible without the operator visiting this tab" — but the operator reads the attention board, not the panes, so a question that reached only a manager's roster could sit unseen until a relay caught it. The guidance now names the second channel explicitly: `attention-ask.py post` (dedup key, payload, options, recommendation), then `poll` for the answer. Added 2026-10-02 after a worker's SC1 question sat in its own pane while a manager session relayed the operator's standing instruction — *"they should send attention to the attention controller"*.

## v0.158.4

- fix: **`plan-task`'s evidence gate accepted an artifact a probe names without asking whether anything produces it, so an untestable criterion could pass every check and fail only at execution.** The concrete-shape taxonomy lists *"an artifact to inspect"* beside a procedure and an observable, and nothing in it asks what writes that artifact. Measured 2026-10-02 on a shipping task: a Success Criterion required reading `~/.claude/state/manager-predispatch/<slug>.watcher.log`, and **nothing in the plugin, the marketplace clone, `~/.claude/scripts/` or the vault's runbook writes that path** — the one file on disk had been written by an improvised wrapper, which its own format proved (an `owned=<n> [<panes>]` prefix the shipped filter never emits). The criterion survived **seven audit rounds** and failed only at execution, the direction that costs most: it reads as rigorous while being untestable. The artifact shape now carries the requirement, phrased as a producer question — *what writes this, and have I seen it?* — because a name is not a producer. ⚠️ **Distinct from its neighbours, not a duplicate:** the `Resolution steps are resolvable` gate covers a *subtask* naming a lookup, join or key; this covers a *criterion's probe* naming an artifact, which no check owned.

## v0.158.3

- fix: Bound the `skipping unreadable page` warning so one malformed vault file can no longer take a read-only listing out of action. The warning's `error` field is now the plain cause (`errors.Cause(err).Error()`) truncated to at most 200 bytes on a UTF-8 rune boundary with a `…` suffix and the head kept — so the leading `already defined` survives and no Go stack is rendered — and a directory of unreadable pages now stops the per-file lines at ten and emits one `skipping N unreadable pages` summary instead. `vault-cli task list` against a file with 2,992 duplicate `task_identifier` keys wrote ≈332 MB to stderr before this change and now writes ≤1 KB while still exiting 0 with its rows. Change set: `pkg/storage/page.go`, `pkg/storage/page_test.go`, `integration/cli_test.go`.

## v0.158.2

- fix(session-close): read the merge commit's parents in **one pass** — `git log --merges --format='%H %P' origin/master | awk '{print $3}'` — instead of spawning a `git rev-parse` per merge commit. The per-commit form was correct but did not finish in 120s on a repo carrying thousands of merge commits, and that cost is paid on every `session-close`; the one-pass form matches the same commit in 0.03s.

## v0.158.1

- fix(session-close): detect a merged branch by the merge commit's **second parent** instead of its subject line. The subject is forge-specific — GitHub writes `Merge pull request '…'`, Bitbucket `Pull request #N: …`, Forgejo `Merge pull request '…' (#N) from … into …` — so the old match failed in the dangerous direction: a genuinely merged branch in a non-GitHub repo read as freshly created and its orphaned worktree was left in place. The note also records that `git merge-base --is-ancestor` is not a substitute, being equally true for a branch freshly cut from master's tip.
- fix(sync-progress): skip `IT-*` issues in the Jira sync — no progress comment and no transition on an IT / helpdesk ticket. Detection still runs, so the ticket can appear in the daily note; an IT queue item is resolved by IT, not by a sync run.

## v0.158.0

- feat: the task auditor gains a **Citation Fidelity** pass (§17) that opens the artifacts a task cites, closing a gate that until now read only the task and the writing guides — so a brief founded on a fact false on disk could clear the readiness bar and reach a worker. The pass checks four claim classes against the artifact each claim points into: cited **file paths** (does the path resolve?), cited **line numbers** (does that line carry the claimed content?), **quoted text** (does the quote appear verbatim?), and **named counts** (does the count match?). A count disagreement is reported only when both sides count the *same population* — counting a convenient token instead of the population the task counted yields a false finding that fires on a correct task. On any failure the disposition is **hold and name**: the finding quotes the task's claim beside the contradicting disk state, and the pass does not re-derive the task, rewrite the brief, or repair the artifact, because that is the planning gate's job. The pass adds **reads only** — the agent's `tools` list still grants no write tool. Reported as `Citation fidelity:` in the Rigor Passes block; §17 Formatting renumbered to §18. Fixture at `agents/fixtures/citation-fidelity/`.

## v0.157.0

- feat: **`/vault-cli:plan-task` gains a hard non-negotiable for authority, not just shape — the task's own session must be able to run what its criteria name.** A criterion or subtask naming a command the executing session's **tier** may not run is unsatisfiable by construction, however concrete it reads; `claude-supervisor`'s manager-only verbs (`/supervisor:open`, the `manager-*` / `fleet-*` family) are the common case, so a worker-anchored task naming one is a flag-and-ask in step 6 rather than a plan. It is the *authority* sibling of § 5's existing premise check, which asks whether the actor holds the **key**; this one asks whether it holds the **right**. Added 2026-09-30 after an SC requiring *"one live run shows both halves … read from that session's own output"* passed every shape check and was satisfiable only by routing the run to a manager session.

## v0.156.0

- feat: `vault-cli task set <name> flag true` now records who set the flag, in the same single write that sets it. `flag_set_by` names the actor — a new `--by <actor>` flag, accepted only for the `flag` key and defaulting to the literal `unknown`, so a write that declares no actor is recorded as unattributed rather than as an approval — and `flag_set_at` carries the injected clock's instant as a bare `time.Time`, which yaml.v3 renders unquoted exactly as `approved_by` / `approved_at` do. Both keys are composed onto the same map as the flag and persisted by the operation's one `WriteTask`, so no read can observe an unattributed flag; a blank actor is refused with nothing written, and a direct `task set <name> flag_set_by <actor>` or `flag_set_at <value>` is refused so provenance can only ever be written by the invocation that sets the flag. `flag_set_by` follows the last writer; `set flag false` keeps writing `flag: false` (spec 043) and drops only the two provenance keys; clearing the flag (`task clear <name> flag`, or `set flag ""`) removes all three. Both fields are exposed on `task show` / `task list --output json` as `flag_set_by` and `flag_set_at`. Two sibling writers must be updated to pass `--by operator` — `vault-ui`'s flag toggle and `/plan-day` (`commands/session-close.md` § Phase 4.5), which writes `flag` only through `vault-cli task set`; both live in other repositories and ship in their own releases, so until they land an operator-set flag is recorded as `flag_set_by: unknown`, which is deliberately not an approval. Change set: `pkg/ops/frontmatter.go`, `pkg/domain/task_frontmatter.go`, `pkg/ops/show.go`, `pkg/ops/list.go`, `pkg/cli/cli.go`, `mocks/frontmatter-set-operation.go`, `docs/task-writing.md`, `pkg/ops/frontmatter_test.go`, `pkg/ops/show_test.go`, `pkg/ops/list_test.go`, `pkg/domain/task_frontmatter_test.go`, `integration/cli_test.go`.

## v0.155.4

- docs: `commands/complete-task.md` step 2a now reads the task with `vault-cli task get "{task_name}" status` and counts checkboxes with `grep -cE '^\s*-\s+\[[ x/]\]'`, instead of `vault-cli task show` — which returns the entire task body, so a task carrying a long `# Progress` log made a whole-file read (48 KB on a real 2026-09-30 task) to learn one frontmatter field and a box count. The cheap form is already what `commands/session-close.md` step 4.5 uses. Change set: `commands/complete-task.md`.

## v0.155.3

- fix: `vault-cli task approve` now writes `status: next` instead of `status: in_progress`, so an approved row reaches the fleet's spawn offer. The approval transition had been writing the one status value the manager sweep reads as *someone already owns this*: the `ready-to-start` bucket requires `status: next` in both renderers — the vault's model-free sweep gate returns `🚀 ready-to-start` only inside `if status == "next"` and renders `🔄 progressing` for `status == "in_progress"`, and the claude-supervisor plugin's manager-sweep reader states the same rule in words — so the write meant to release a row for spawn was the same write that disqualified it. The net effect was that an approved row was never offered at any point in its life: before approval it sat at `phase: todo` held as waiting on the operator, and after approval it read as already in flight. Measured 2026-09-30: two operator-approved rows had been swept for hours by two live managers and drew no action, the `To open` set was empty for both, and the only remaining route — the orphan/auto-resume gate — refused terminally on clause 11 (`mode=interactive`). An approved row with no live session is *queued to be started*, not *active*: the vault's own status vocabulary defines `next` as queued and `in_progress` as active, and the plugin's reader documents the `in_progress`-with-no-real-session shape as a missed dispatch rather than a false alarm. Nothing else in the transition moves: `phase: planning`, `approved_by`, `approved_at` and the resolved assignee keep their exact spellings and formats and still travel in the same single write, the plain and `--output json` output are byte-identical, and all four refusals (a row past the inbox, a row already carrying an approval key, an empty `--by`, and a row with no resolvable owner) still exit non-zero with their files untouched. Rows approved before this change keep `status: in_progress` and stay out of the offer — this changes the writer, not the data. Change set: `pkg/ops/task_approve.go`, `pkg/ops/task_approve_test.go`, `integration/cli_test.go`, `docs/task-writing.md`, `commands/plan-task.md`.

## v0.155.2

- fix: `agents/task-auditor.md` §17 Formatting now exempts a deliberate tombstone from the checkbox-marker rule. A bullet in `# Success Criteria` or `# Definition of Done` that is deliberately *not* a checkbox because it records a superseded criterion — its own text says `DROPPED`, `SUPERSEDED`, `Not a criterion any more`, `not ticked` or `not moved` — is no longer reported as an inconsistent checkbox marker and carries no recommendation to change, because converting it to `- [ ]` would block `/vault-cli:complete-task` forever on a line the operator has ruled is no longer a criterion, and ticking it would assert a criterion that was never met. The exemption is a rule keyed on the bullet's own text, not a per-run waiver, and it deliberately does **not** cover a non-checkbox bullet that is not a tombstone — a stray note or a blocker annotation parked in an SC/DoD section is still an inconsistent marker and is still reported. Change set: `agents/task-auditor.md`.

## v0.155.1

- docs: `docs/task-writing.md` now documents the `flag` field and its provenance — the `flag` / `flag_set_by` / `flag_set_at` trio in the frontmatter example, plus a new *The approval flag (`flag`)* section under Task Structure. It records that `flag: true` is an approval for `/supervisor:open --flagged` only and that an agent-set flag opens nothing; that `flag_set_by` names who last set the flag and `flag_set_at` carries the timestamp, both written in the **same single write** as the flag (a second call leaves a window in which the flag is unattributed, and that window is the bypass); that `flag_set_by` follows the last writer, so a re-set through the operator's own path is a real approval rather than a stale label; and that an absent `flag_set_by` marks a pre-field row explicitly and is never read as operator-set, following the attention store's `provenance_class` precedent. Documentation only — the writer-side enforcement lands separately. Change set: `docs/task-writing.md`.

## v0.155.0

- feat: `vault-cli task approve` now resolves an assignee and writes it in the same single write that moves a task `todo → planning`. An empty `assignee` is filled from `current_user` (or from the new `--assignee <name>` flag when the operator names someone else), an already-set `assignee` is kept untouched and silently, and `--assignee` overrides both cases. When no owner can be resolved — no flag, no existing assignee, no configured `current_user` — approve refuses outright and writes nothing at all, so a task can never enter planning ownerless. An empty `--assignee` is treated as "flag not given" rather than a request for an unowned task, and clearing an assignee after approval is unchanged (`task set "<name>" assignee ""` still parks the task and still publishes the `agent-escalation` notification), because an empty `assignee` is the escalation channel an agent uses to hand work back to the operator. Change set: `pkg/ops/task_approve.go`, `pkg/ops/task_approve_test.go`, `pkg/cli/cli.go`, `mocks/task-approve-operation.go`, `integration/cli_test.go`, `docs/task-writing.md`.
- feat: `/vault-cli:execute-task` warns at the planning → execution gate when the task has no owner — it prints one `assignee is empty` line naming the empty field before it flips `planning → execution`, and prints nothing at all when the assignee is set. The warning is a notice, never a block: the phase transition still happens, because an empty `assignee` is the escalation channel an agent uses to hand work back to the operator and a gate that refused here would close it. Change set: `commands/execute-task.md`.

## v0.154.2

- fix: Replace `session-close` Phase 8.6's shell-specific vault-path array pair with one portable form. The command offered a zsh form (`${(@f)…}`) and a bash form (`mapfile -t …`) side by side, and warned in the same breath that *"the shell here is often zsh"* — so the bash spelling sat one copy-paste away in the shell that cannot run it. `mapfile` does not exist in zsh: the command substitution yields nothing, the array comes back empty, `find "${ALL_VAULT_PATHS[@]}"` searches nothing, and **every** wikilink in the vault reads UNRESOLVED. The failure is silent in the direction that matters — a reader who picks wrong gets a confident all-broken report rather than an error, which is the exact false-flood mode the surrounding prose says it is guarding against. Observed 2026-09-29 on `seibert-personal`: the sweep reported every link in the session's pages broken, and the result was relayed to the operator as a finding before being caught; rebuilt with a working array (14 vaults, positive control resolving) the true count was **one**. Same trap on 2026-09-06 (18 of 18 reported unresolved, real answer 5) and 2026-08-16. The pair is now a single `while read` loop portable across both shells, the positive-control instruction is unchanged, and check #2's cross-reference no longer names a form that no longer exists. Change set: `commands/session-close.md`.

## v0.154.1

- fix: Give `session-close` Phase 4.6's PR match a trailing word boundary. The phase instructed the reader that qualifying a reference by owner/repo (`<owner>/<repo>#<N>`) is what prevents a wrong match, and that guidance is insufficient — the qualified form still matches as a *prefix*. Observed 2026-09-29: the prescribed scan returned five tasks for a `bborbe/claude-supervisor#2` reference, and what they actually cite is `#207`, `#209`, `#210` and `#217`; none cites `#2`. Because every match is surfaced to the operator as work the session set in motion and walked away from, the collision reported phantom tasks for adjudication, and the error is silent — the hits look like ordinary results. The bullet now names the boundary requirement, gives `grep -rE '<owner>/<repo>#<N>([^0-9]|$)'` as the form, and requires confirming each hit cites the number meant before surfacing it. Change set: `commands/session-close.md`.

## v0.154.0

- fix: Stop two artifacts sending the operator and the auditor to the wrong place on a CR-materialized recurring task. `agents/task-auditor.md` § `<finding_classification>` defined template-level vs instance-level findings without naming the artifact to compare against, while warning that the `# Source` footer's repo path can be stale — which left the deployed CR as the obvious oracle. The CR is a lagging copy: it carries the template body last *applied*, not the one on master, so a merged-but-unapplied port makes the instance byte-identical to the CR and returns every finding as `[template-level]` — the label that makes a finding verdict-coverable and therefore suppressible — while a defect the template already fixed reads as correct. Observed 2026-09-29 on `cleanup-email-inbox-work`: PR #339 was merged, the prod CR still sat at `metadata.generation: 8`, the report read *"byte-identical to the schedule template's `template.body` (verified by diff, 0 lines)"*, and it certified the pre-port rule-number enumeration — the exact defect the 2026-09-28 verdict had already adjudicated — as a strength. The section now names source control as the comparison source and requires provisional labels when only the CR is reachable. Separately, `commands/plan-task.md` § 3 and § Notes and `commands/execute-task.md` § 3 treated `phase: todo` and an empty `phase` as one state with one remedy — but `task approve` accepts only `todo`, and a `recurring-task-creator` instance carries no `phase` key at all, so the prescribed approval failed with `task is at phase "(none)", not "todo"`. Measured 2026-09-29: four sessions hit that wall in one day and resolved it four different ways, one of them via `task set … phase planning`, which this repo bars outright. The two states are now separated — `todo` is the approval inbox, an empty phase is an unentered row that only the entry path advances — and neither command prescribes a transition. The same split is applied to the task-side readiness table in `agents/work-on-task-assistant.md`, which grouped `PHASE == ""` and `PHASE == "todo"` under one remedy. The goal and topic lifecycles are deliberately **not** changed: they have no approval inbox and no approve verb, so their single `set … phase planning` remedy is correct for both states. Change set: `agents/task-auditor.md`, `agents/work-on-task-assistant.md`, `commands/plan-task.md`, `commands/execute-task.md`.

## v0.153.2

- fix: Repair the date basis in the `topic defer` integration spec, which computed its expected `defer_date` from the UTC calendar date (`time.Now().UTC().AddDate(0, 0, 7)`) while the CLI resolves it from the process's local calendar date (`parseDeferDate` calls `libtime.ToDate(now.AddDate(0, 0, days))`, and `libtime.ToDate` takes the calendar date in the time's own location), so the two disagreed by exactly one day whenever the local date differed from the UTC date and `make test` went red on a tree with no changes. Because `.dark-factory.yaml` sets `preflightCommand: "make precommit"` and a preflight failure is terminal, that window blocked every dark-factory run on this repository. The suite's own `time.Local = time.UTC` assignment hid the divergence: it made the test process agree with the UTC expectation but never reached the spawned binary, and it overrode `TZ` for the parent, which is why pinning `TZ` alone moved only one side. The expectation now reads on the local calendar date and is asserted against both candidate bases, so a move back onto the UTC basis fails; the parent-process zone assignment is gone, so a `TZ` selected for a run governs the test process and the binary it spawns alike; the local-basis decision is documented above the resolution in `pkg/ops/defer_date_parser.go`; and a unit case pins the basis with an explicit non-UTC location, independently of the host zone. No user-visible behaviour changes: `defer_date` was already the local-basis date and stays that way. Change set: `integration/cli_test.go`, `integration/integration_suite_test.go`, `pkg/ops/defer_date_parser.go`, `pkg/ops/topic_defer_test.go`.

## v0.153.1

- docs: Let the approval be delegated, aligning `docs/task-writing.md` with `commands/plan-task.md` — the guide's § Phase transitions now states that the operator need not type `vault-cli task approve` themselves: a session may run it when, and only when, the operator has given the approval in their own explicit words, putting the approval to the operator and running the command on their yes. `approved_by` records whose approval it was, not whose keystroke ran it, so a delegated approval still reads `approved_by: operator`. Plan-task's step 3 narrows its unconditional "never run `vault-cli task approve` yourself" to "never without the operator's explicit instruction" and now asks the operator rather than printing the command for them to run; the same framing is realigned on the `:25`, `:68`, `:225` and `:226` surfaces and the phase table's `todo` row. The prohibition on `task set <name> phase planning` is unchanged and stays absolute, and no wording permits approval on a session's own initiative, an inferred approval, or an approval read from task content. Change set: `docs/task-writing.md`, `commands/plan-task.md`.

## v0.153.0

- fix: Refuse `vault-cli task set <name> phase planning` on a task at `phase: todo`, closing the last unrecorded route out of the operator's approval inbox — the command exits non-zero naming `vault-cli task approve` and writes nothing, so a `todo` row can no longer reach `planning` without an `approved_by`/`approved_at` record. The refusal is pinned to that one combination (key `phase`, canonical value `planning`, current phase `todo`) and is not bypassed by `--force`; every other phase, every other key and the `--force` phase-regression override keep their behaviour. Change set: `pkg/ops/frontmatter.go`, `pkg/ops/frontmatter_test.go`, `integration/cli_test.go`.
- feat: Add the `TaskApproveOperation` behind `vault-cli task approve`, which records the approval of a `todo` row in a single storage write — composing `status: in_progress`, `phase: planning`, `approved_by` and an RFC3339 `approved_at` read from the injected `libtime.CurrentDateTime` onto the existing frontmatter map, preserving every other key. It refuses a task that is not at `phase: todo` (including one with no `phase` key) and a `todo` task that already carries an `approved_by` or `approved_at` record, writing nothing on any refusal path.
- feat: Expose the approval operation as `vault-cli task approve <task-name> [--by <approver>]`. Plain output names the task and its new phase; `--output json` emits `name` and `phase`. The approver defaults to `operator`, and an explicitly empty `--by` is refused rather than recorded as a blank. A refusal exits non-zero in both output modes — including `--output json`, where the error object is printed and the command still fails (unlike `task set`, whose JSON error branch exits 0).
- feat: Document the `todo → planning` approval and realign `commands/plan-task.md` onto it — `vault-cli task approve <task-name>` is the command that performs the transition, writing `status: in_progress`, `phase: planning`, `approved_by` and `approved_at` together in one write, with the approver defaulting to `operator` (`--by <approver>` names another) and the command refusing a row that is not at `phase: todo`, a row that already carries an approval record, and an empty approver, writing nothing in each case. `docs/task-writing.md`'s phase table now names the verb in the `todo` row and as the entering step of the `planning` row, and the section states that a phase set without an approval record is not an approval (`task set <name> phase planning` writes the phase and nothing else, so a row moved that way is indistinguishable from one moved by accident). Plan-task no longer moves a `todo` row with `task set`: step 3 refuses to plan a row at `phase: todo` and points the operator at `vault-cli task approve <name>`, re-running `/vault-cli:plan-task` afterwards, and never calls `task approve` itself — that would record `approved_by: operator` for an approval the operator never gave. The `status`-only `next` → `in_progress` promotion and the `planning → execution` hand-off to `/vault-cli:execute-task` are unchanged. Change set: `pkg/ops/task_approve.go`, `pkg/ops/workon.go`, `pkg/ops/frontmatter.go`, `pkg/cli/cli.go`, `docs/task-writing.md`, `commands/plan-task.md`.

## v0.152.0

- feat: **`/vault-cli:create-task` stops at `phase: todo` and no longer auto-chains `/vault-cli:plan-task`.** `create-task` was the last path that let a task plan itself past the approval gate — an agent session filed a task and the chain ran `plan-task` immediately, so everything filed that way arrived already planned. `task-creator` now writes `phase: todo` on every new task, making that the operator's approval inbox, and planning runs only in a session the operator opened (`/vault-cli:work-on-task`, or an explicit `/vault-cli:plan-task`). Change set: `commands/create-task.md`, `commands/plan-task.md`, `agents/task-creator.md`, `docs/task-writing.md`.

## v0.151.2

- fix: session-close flags a merged worktree whose remote branch was never deleted, by running the merge test on the branch-present arm too

## v0.151.1

- fix: **`session-close`'s caused-task scan matches the session's owner-qualified PR URL, not a bare repo name.** Phase 4.6's third condition read *"references a repo or PR URL from Phase 1's `Repos` / PR list"*, which blesses a bare repo-name match — and when the repo is the one the tooling itself ships from, that name appears in most of the fleet's tasks, so the scan returns the whole board instead of the session's work. A bare `pull/<N>` collides across repos for the same reason, since every repo that has merged that many PRs has one. ⚠️ **Observed 2026-09-27:** a name match over `25 Tasks/` returned **~120 tasks** and the result had to be re-derived by hand; the owner-qualified URL returned the single task that mattered, and even a bare `pull/294` still over-matched — 2 of its 3 hits were a different repo's `#294`. Change set: `commands/session-close.md`.

## v0.151.0

- feat: **`task-auditor` now asks the falsifiability question per Success Criterion, not once per task, and `docs/task-writing.md` states the general form.** § 14's adversarial-laziness pass produced one verdict per *file*, so a single non-discriminating criterion inside an otherwise strong file was absorbed into the file's one PASS and the task still scored 9/10. § 14 gains a mandatory per-criterion sub-pass — *could this criterion pass while the thing it tests is broken?* — with one recorded verdict per criterion and a **Critical** finding for a non-discriminating one, on the ground that it produces a falsely green completion record rather than a merely weak criterion. The task-level one-liner stays mandatory; this adds a granularity, not a pass. `docs/task-writing.md` § Evidence Shape gains the general statement beside the existing negative-criterion clause (which is unchanged), naming the two observed failure shapes: a probe scoped wider than the thing it tests, and a tolerance the executor picks.

## v0.150.3

- docs: **`blocked_by` gains a second exclusion — do not record it for a blocker whose named condition has already shipped.** `docs/task-writing.md` § Dependencies (`blocked_by`) and `docs/goal-writing.md` § Dependencies (`blocked_by`) now state the failure and its test. Blocked state is read as `status: completed` on the blocker's *file*, and nothing flips a status when a blocker completes — so a blocker whose own prose names a condition already **met** (a merge that landed, a release that cut, a binary that deployed) while its file still reads `in_progress` blocks its dependent **forever**, with no future event to release it. A task with an operator-owned closure box reads exactly like this, and legitimately so. The test: read the condition the blocker's own body names, from its own source (`gh pr view <n> --json mergedAt,mergeCommit` for a merge, the tag for a release), and if it is already met, record the dependency as prose naming the condition rather than the field. This is the field-side counterpart of the rule a manager's ready-to-start check applies to a prose blocker.

## v0.150.2

- docs: `docs/releasing-vault-cli.md` no longer presents dark-factory's `autoRelease` as a live release driver. Its § Binary release opening, § Driver 2 section, behaviour matrix and GitHub Release prose all stated `.dark-factory.yaml: autoRelease: true` and described a per-prompt tag-and-push flow, while the repo has run `autoRelease: false` since `26e62a2` (2026-05-31), with release ownership on `github-releaser-agent` via `.maintainer.yaml: release.autoRelease: true`. Every driver attribution now names the flow that actually ships the tag, Driver 2 is documented as off, and its six-step per-prompt list is removed rather than reworded.

## v0.150.1

- docs: `docs/task-writing.md` § Audit gains **re-scope after a regression, never patch** — a criterion that has reached a passing verdict and then scores lower is re-scoped or cut rather than repaired again, with the trigger named as the **first regression after a held verdict**. The rejected alternatives (a clause budget, a delete-symmetry rule, a raw round count) are each recorded with the failure it would produce, and the rule is checked against two rows that cycled **14** and **5** audit rounds without converging — both ended by a re-scope, not by a successful patch.

## v0.150.0

- feat: `vault-cli task remove-metrics-session <task-name> <session-id>` removes every `metrics_sessions` entry carrying the supplied session id from one task, preserving every other entry and every other frontmatter key, and deletes the key outright when the last entry goes. A call whose id matches nothing fails loudly and writes nothing, and an empty, non-UUID or path-bearing id is refused before the task is read. `task set`, `task add` and `task remove` keep refusing `metrics_sessions` unchanged.
- fix: **the `task-auditor` agent's Task-Goal Alignment check no longer recommends a goal link its own alignment check would then score as an orphan.** When the goal can be marked complete without the task, the check now recommends theme-only linkage instead and says so explicitly, so the recommendation and the orphan verdict that follows it agree.

## v0.149.1

- fix: `task-auditor` notes a goal link its task body explicitly frames as non-advancing — the task names the goal but advances none of its criteria, and records why the link is kept — as MINOR instead of scoring it a MAJOR orphan, mirroring `goal-auditor`'s existing explicit-framing carve-out. The framing is read from the task body and never from the goal page, and the clause states that it mitigates the underlying modelling gap (a task cannot declare a topic as its parent) rather than closing it.

## v0.149.0

- docs: document the rollup baseline file (`docs/baseline-file.md`) — its location and config rules, the frozen five-key frontmatter contract, the mapping of each stored figure to the rollup figure it has an analogue in, the recorded definitional mismatches, and the frozen report layout.
- feat: `vault-cli rollup weekly` prints a vault's recorded baseline figures above the figures it computes and the delta from each computed figure to its baseline analogue below them, and `vault-cli config set-baseline <vault> <path>` records the vault-relative path of the baseline file the rollup reads. The five stored figures are echoed verbatim — never recomputed, normalised or rewritten — the per-family median's delta row carries `[definitional mismatch]` because the stored figure is a per-task median while the computed one is a median of per-family medians, and a vault whose config names no baseline prints exactly what it printed before.

## v0.148.0

- feat: `vault-cli rollup weekly` reports a week's human interactions, unattended deliveries and per-family median interactions from task frontmatter, stating the unattended-delivery rule and the filename-stem grouping rule in its output. It reads one vault — the `--vault` flag, or the config's `default_vault` when the flag is omitted, never every configured vault — accepts `--week YYYY-Wnn` and defaults to the last complete ISO week, supports `--output plain|json`, and writes nothing to the vault.

## v0.147.0

- fix: **the README's Personal-vault config example still named the pre-renumber folders.** It listed `tasks_dir: "24 Tasks"` and `goals_dir: "23 Goals"`, but the Personal vault renumbered to `25 Tasks` / `24 Goals` on 2026-09-13, and neither old path exists on disk (verified 2026-09-25) — a reader copying the example would point vault-cli at two directories that are not there. This is the documentation half of the same renumbering that produced the silent `GOALS_DIR=24` / `TASKS_DIR=Goals 25 Tasks` split fixed in v0.146.5: that release repaired the code path, this one repairs the example that would recreate the bad config.
- feat: `vault-cli task append-metrics-session <task> <session-id>` appends one `{session_id, started_at}` entry to a task's `metrics_sessions` through the existing domain append, so a run whose session-connect does not route through `task work-on` — a fleet-spawned worker — records its session in the same shape and the same accumulate-never-replace semantics as the older path; the plugin's session-connect step invokes it after writing `claude_session_id`, and a non-zero exit is a warning that leaves the id write in place. The session id is validated as a well-formed UUID before the task is read, so an empty, non-UUID or path-bearing id is refused with nothing written. `task set`, `task add` and `task remove` now refuse the field before any mutation, with a message naming the field and pointing at the new verb, because a scalar or a comma-split list is a shape every reader discards; `--force` does not bypass the refusal.

## v0.146.5

- fix: **the vault-identity snippet in `goal-status` and `task-status` no longer splits directory names containing a space.** Both commands built `VAULT_NAME` / `VAULT_PATH` / `GOALS_DIR` / `TASKS_DIR` with `read -r … <<< "$(… print(a, b, c, d))"` — four space-separated fields read back under the shell's default `IFS`. A vault whose `goals_dir` is `24 Goals` therefore read as `GOALS_DIR=24` and `TASKS_DIR=Goals 25 Tasks`, and every path built from them pointed at a directory that does not exist. Measured 2026-09-25 on the Personal vault: the snippet printed `Personal /Users/bborbe/Documents/Obsidian/Personal 24 Goals 25 Tasks` and yielded exactly those wrong values, with **no error** — the failure is silent, which is why it survived. Both sites now emit tab-separated fields and read with `IFS=$'\t'`, and each carries a one-line note naming the tab as deliberate so it is not "simplified" back. `mapfile` was rejected as the repair — absent from bash 3.2 (macOS) and from zsh. A sweep of every `read -r` under `commands/`, `agents/` and `skills/` found exactly these two sites affected; the rest are `while read -r <var>` filename loops, which have no field-splitting ambiguity. ⚠️ **The first sweep used `read -r [A-Z_]+ [A-Z_]+` as its test and reported the two *fixed* files as hits** — a fixed line still carries several variables after `read -r`, so the separator, not the read, is the discriminating fact; the check is now stated as *unguarded* (`^read -r …`, no `IFS=`).

## v0.146.4

- fix: **the struck-row exclusion is stated in the spec and enforced at every site that renders a goal's subtasks.** A struck `# Tasks` row — `- [ ] ~~[[Task]]~~` — is the goal page's convention for a task deliberately removed from the tracked set: struck rather than deleted, so the two lists stop disagreeing without erasing the provenance. It is still a checkbox carrying a wikilink, so the literal token rule counted it as an **unmet** subtask and the leading-`[[…]]` walk named it as the goal's **next open task** — both wrong, both reporting work where there is none, and the walk is the sharper of the two because it keys on list items rather than checkboxes, so a struck row resolves and wins. Measured 2026-09-22 on a goal whose `# Tasks` holds 16 checkbox rows (12 live + 4 struck): the literal rule scored **12/16** against a truth of **12/12**, and the walk named the struck task; `goal-status` printed the correct figure only because the calling session excluded the struck rows by hand and said so. `docs/output-formatting.md` § Counts and § Conditional segments carry the rule, and the four sites that implement it — `agents/goal-manager-agent.md` `get_subtask_statuses`, `commands/goal-status.md` next-task resolution, `commands/execute-goal.md` step 7, `commands/session-close.md` goal-anchored open-task resolution — now name the exclusion instead of leaving it to the spec's reader. The rule is prose, so the prose is the implementation and an edit to it is a behaviour regression: `scripts/struck-row-rule-test.sh`, wired into `make test`, asserts each artifact names the struck form and that the spec carries it in **both** sections, and proves it measures rather than recites by stripping the pattern from one artifact in a throwaway copy and requiring exactly that artifact to be reported. The manager-facing twin landed in the Personal vault's `65 Runbooks/Manager Session.md` § Sweep output on 2026-09-22; this closes the plugin half, which had been leaving the two frames disagreeing about the same page.

## v0.146.3

- docs: **`task-writing.md` § Evidence Shape gains the producibility rule** — naming an evidence shape is not enough; the named artifact must be one the mechanism can produce. An inline slash command has no subprocess, so it emits no exit code, yet `exit 0` sits unqualified in the canonical Observable list and `goal-writing.md` lists `Exit code` among its acceptable shapes — both actively invite the claim. Measured across six instances on 2026-09-21, three of them criteria on one goal in one night; the worst shipped closed, a criterion requiring a wrapper to *"exit non-zero"* ticked with that wording intact on a command that has no exit code. `goal-writing.md` carries a cross-reference rather than a restatement — `task-writing.md` § Evidence Shape is the canonical list and `plan-task` / `task-auditor` cite it.

## v0.146.2

- docs: **`task-writing.md` § Shipping Checklist now warns against prescribing a manual version bump on an auto-releasing repo.** Item 2 covered auto-release only for *subtask necessity* — whether a standalone "verify tag exists" step is needed — and said nothing about the clause *prescribing the bump itself*. Observed 2026-09-24 on a `claude-supervisor` task whose Definition of Done read *"release bumping all four version strings together"* while the repo carries `release: autoRelease: true`: the releaser owns both the bump and the tag, so following the clause literally races the releaser and can duplicate a tag. Caught at execution; the guard now names the check (`.maintainer.yaml`) and states the clause is correct only where `autoRelease` is off.

## v0.146.1

- fix: `/vault-cli:plan-task` now records a template verdict's `body_hash` from the **fresh materialization** (the step-2 value) instead of re-hashing after the fix loop's edits. The most common answer is "fix the instance + port to YAML", which edits the instance *before* the verdict is written — so the recorded hash described a corrected body that no future materialization could reproduce, making the comparison unreachable and re-asking the same question every period. Observed in production 2026-09-22 on `cleanup-obsidian-inbox`, whose verdict page documents the failure and was re-baselined by hand.

## v0.146.0

- feat: `/plan-task` hard check *Premise matches the ask* — flags a task whose Summary/Success Criteria diverge from, or exclude a reading of, the operator's verbatim quote in `# Impact`

## v0.145.2

- docs: point `plan-task` and `session-close` at `/supervisor:worker-drive` (the command moved into the claude-supervisor plugin)

## v0.145.1

- docs: `plan-task` and `session-close` name the user-level `/worker-drive` command (renamed from `/drive`, session-tier naming); `plan-task`'s `/vault-cli:drive` reference never resolved.

## v0.145.0

- feat: `plan-task` gains a sixth hard check, **resolution steps are resolvable**. A subtask naming a lookup, join or key (*"resolve the gate to its store `item_id`"*) is now checked against whether that key exists and is derivable by the actor that will run it — the one hard check about the plan's *premise* rather than its shape. A subtask can name a concrete verb, artifact and outcome and still be unsatisfiable by construction, and the cost is paid at execution, where the premise has already collapsed and the task file needs revising mid-flight. Observed 2026-09-21: a subtask assumed a gate→item join that did not exist — the store wrote `item_id` itself, the producer's dedup key hashed a value the manager never holds, and the third candidate field was documented as `<session id or pane id>`, two kinds of value in one field. Two unsatisfiable-by-construction subtasks in one task is the signal this check was missing, not that the author was careless.

## v0.144.2

- fix: `commands/` and `agents/` no longer name a numbered vault directory as a resolution default. Seven commands prepended a literal folder with no config lookup at all — `verify-task`, `audit-task`, `verify-goal`, `audit-goal`, `audit-theme`, `audit-objective`, `verify-theme` — so a bare argument resolved into a folder the vault may not use. The two manager agents carried the same literals as lookup paths, and `goal-status` / `task-status` carried them as `Glob` and shell fallbacks. All now read `<tasks_dir>` / `<goals_dir>` / `<themes_dir>` / `<objectives_dir>` from `vault-cli config`, which is what `execute-task.md` and `execute-goal.md` already did — `verify-task` was the outlier, not the convention. Root cause: the Personal vault renumbered its folders on 2026-09-13 (`23 Goals` → `24 Goals`, `24 Tasks` → `25 Tasks`) and the literals were never updated, so `24 Tasks/` — removed from disk 2026-09-16 — was still being prepended a week later. `execute-topic.md` had already been fixed for this exact class, in one file, which is why the sweep is stated as an invariant over the surface rather than a file list: three successive enumerations found 1, then 12, then 23 sites. The `work-on-*-assistant` `(default: …)` lists were wrong in the *other* direction — they named `24 Tasks` / `23 Goals` while `pkg/config/config.go` falls back to the bare `Tasks` / `Goals` — and `daily_dir` claimed `60 Periodic Notes/Daily` against the code's `Daily Notes`. All three now match the source, and the list says so, so the next reader checks `config.go` rather than guessing which of the two is authoritative.

## v0.144.1

- fix: `commands/session-close.md` § Phase 3.5 — the worktree-liveness guard no longer believes a hit from the checking session's own process tree. `lsof +D <worktree>` reports the sweep's own harness shell once the sweep has `cd`'d into a worktree, so an orphaned worktree reads as "actively used" *because* the sweep just visited it — the guard silently disabling itself on exactly the worktrees it is closest to judging. Observed 2026-09-21 on `tts-mcp`: two orphaned worktrees each showed a live `zsh` inside them, and both were the checking session's own shell, left by a `cd` one command earlier. The step now compares each hit's pid against `$$` and its parent chain, then re-checks with `ps -p <pid> -o pid=,etime=,command=`, where an already-exited pid proves the hit was transient.

## v0.144.0

- feat: `commands/execute-topic.md` — the hard gate between a topic's planning and execution, mirroring `/execute-goal`'s shape one hierarchy level down. It refuses to flip `phase: planning → execution` unless four structural checks pass, collecting **all** failures rather than short-circuiting: `# Success Criteria` present, `# Completion Gate` present, `## Goals` present with at least one entry, and `# Success Criteria` carrying ≥ 2 binary checkboxes. The check set is closed at four because topics carry no `# Definition of Done` — `# Completion Gate` is the analogue at this level, and a gate demanding a DoD heading would fail every real topic. The member-links-resolve half of the `## Goals` check is **delegated** to the shipped `/verify-topic` verifier rather than reimplemented, preserving the flow-vs-instrument split and keeping one implementation of link resolution; only that verifier's **check 2** result gates this transition, never its ten-check aggregate verdict, so a topic is never refused here for a reason outside this gate's four. Refusal prints the failing checks by name and exits non-zero with **no** phase mutation, leaving the page reading `phase: planning`; the flip happens only on a clean pass. Idempotent on `phase` — re-running on `phase: execution` writes nothing to `phase` and confirms the topic is past the gate. Refusal cases mirror the goal level: a terminal `status` (`completed` / `aborted`) and `phase: done` name the reopen sequence, and `phase: todo` on an `in_progress` topic is refused as an unrun planning gate rather than silently promoted. The command resolves the vault's `topics_dir` from `vault-cli config` and never a hardcoded folder.

## v0.143.1

- docs: `/vault-cli:plan-task` § 5 gate 3 and the `task-auditor` agent's § 15 gain a **claim-shape** check, closing the gap that let one Success Criterion fail three consecutive audits three different ways without ever being recognised as unsound. Sub-checks 2 and 3 both interrogate the **probe** — is it specific, does it discriminate — so a criterion can satisfy both and still be unanswerable, because the **claim** is shaped for evidence that will not exist. The new question is *will the evidence that will exist support a verdict, or only a mechanism / an elimination?*, naming the recurring case as a **frequency verdict** — *"is this one-off or structural"*, *"does it recur on ordinary days"* — over a population that has aged out or has not yet accrued. **Repetition is the diagnostic**: the same criterion failing audits in *different* ways is the signature that the claim, not the probe, is wrong. Observed 2026-09-21 on an SC2 that failed as (1) no probe, (2) a probe naming weeks that had already aged out, making "zero further orphans" trivially true, and (3) a fallback tickable without running the sweep; each patch satisfied the gate as written, and reframing the claim to derive the call from the *nature* of the identified cause moved the audit 6 → 8 and flipped the adversarial-laziness pass to PASS. Both files name the two honest repairs — reframe the claim to what the evidence can carry (a cause-nature verdict, or an **eliminative** result: what was ruled out, by which probe, and what remains), or state the investigation depth required — and reject any fallback satisfiable without running the probe, requiring `undetermined` to be recorded alongside the quoted result that establishes the loss. `task-auditor` grades a claim-shape mismatch **Critical**, distinct from a merely missing shape which stays a Recommendation; `plan-task`'s item states that its enclosing block is skipped for non-shipping-class tasks, so the auditor's § 15 — not the gate — is the universal home, the 2026-09-21 case having been a diagnosis task. `plan-task`'s gate-3 preamble is also corrected from "Two sub-checks" to "Four sub-checks", stale since the falsifiability item landed.

## v0.143.0

- feat: topics carry a validated `phase` frontmatter field — `todo`, `planning`, `execution` or `done` — set through `vault-cli topic set <page> phase <value>` and surfaced by `topic show` in plain and `--output json` output. The topic phase is its own type, member-for-member identical in shape to the goal phase and sharing none of it; a non-canonical value is refused before any write with the validator's own wording, an empty value clears the `phase:` line, and a topic page that predates the field parses, shows and mutates unchanged with no phase value invented and no file backfilled. The goal and task phase types, their constants, their normalizers and their commands are untouched.

## v0.142.2

- fix: `/vault-cli:plan-task` step 6 hashed the **whole instance file** when checking a recurring template's recorded verdict, while its own prose said "the instance **body**" — so the per-instance `task_identifier` UUID the creator writes was folded into the hash and every materialization hashed differently. A recorded verdict could therefore never match, which made the de-duplication the mechanism exists for *unreachable* rather than merely flaky. Measured across three firings of the same template: the shipped whole-file command returned three distinct hashes (`e1625c1c…` / `cb4646af…` / `8a7a8a4a…`) where the body-only basis returned one (`971dd148…`). The command now strips frontmatter before the date normalization, matching its own prose, with a note stating why the strip is not optional.

## v0.142.1

- fix: `/vault-cli:post-compact` read the open-items ledger from `~/.claude/scripts/open-items.py`, a path the claude-supervisor plugin moved out from under it, and its own "no ledger file, or no open entries → print nothing" contract rendered the resulting `[Errno 2]` as *nothing open*. A missing **script** was therefore indistinguishable from a missing **ledger** at the one call site whose entire job is to stop an operator's ask going missing across a compaction — measured 2026-09-20 in a Fleet Manager session that ran a full night with 13 open `asked-of-me` entries invisible. The ledger step now reads the script at its real location under the claude-supervisor marketplace clone, and the command's instructions key on the **exit code** rather than the output text: the absent script exits `2` with empty stdout while a present script with no ledger exits `0` printing `(none open)`, so a non-zero exit is now reported as an unreadable ledger naming the path and the code, never as a clean bill. The `allowed-tools` entry was the same stale literal — a permission pattern is matched against the command text as written, so `Bash(python3 ~/.claude/scripts/open-items.py:*)` matched nothing and the corrected invocation would have hit a prompt; it is now the generic `Bash(python3:*)` with the resolved path pinned in the body, matching the claude-supervisor commands' own convention. `prepare-compact`, the write half of the pair, carries no ledger reference and is unchanged.

## v0.142.0

- feat: add the `topic` command family, at exact parity with the `goal` family: the same twelve leaves (`add`, `clear`, `complete`, `defer`, `get`, `lint`, `list`, `remove`, `search`, `set`, `show`, `work-on`), each addressing a topic page in the vault's configured topics directory. A topic page's `phase` value is observable through `topic show --output json` at `.fields.phase` — the same key path and value shape `goal show` uses — and a page with no `phase` line reports no `phase` key at all; this change writes no phase onto any page. Listing honours the configured `topics_dir` verbatim with no fallback to `23 Topics`, and a name that would resolve outside that directory is refused. The goal, task, theme, objective and vision command families are unchanged.
- feat: add the `topic` command family at the binary root with exactly the twelve leaves the goal family has — `add`, `clear`, `complete`, `defer`, `get`, `lint`, `list`, `remove`, `search`, `set`, `show`, `work-on` — so a topic page can be listed, inspected and mutated through supported commands instead of hand-edited markdown. The ops layer gains `TopicCompleteOperation`, `TopicDeferOperation`, `TopicWorkOnOperation` and the six generic per-field operations (`NewTopicGetOperation`, `NewTopicSetOperation`, `NewTopicClearOperation`, `NewTopicShowOperation`, `NewTopicListAddOperation`, `NewTopicListRemoveOperation`) over `storage.TopicStorage`; `entityShowOperation` gains a `case *domain.Topic`, which is what makes `topic show --output json` emit `.fields.phase` at the same key path and in the same string shape `goal show` uses. A topic page with no `phase` line emits **no** `phase` member at all rather than an empty one, and `topic get <page> phase` prints an empty line and exits 0 — no default is substituted and no phase is written, backfilled or normalised by any path added here. `topic complete` writes only `status: completed` and refuses a second completion before any write, leaving the file byte-identical; it carries none of the goal close-out machinery — no `--force`, no `--reason`, no `--gate-successor`, no open-task gate, no `completed` date. `topic defer` reuses the goal's `parseDeferDate` unchanged, so `+Nd`, weekday names, ISO dates and RFC3339 all resolve identically and a past date is refused before the page is read. `topic add` / `topic remove` allow `tags` and only `tags`. `topic work-on` moves the page into `in_progress`, applies the blank/equal/different assignee rule and starts or resumes a session; with no `claude` script on `PATH` the missing starter is a soft warning and the command still exits 0 with the status written. `topic lint` validates a topic page's `status` against the same value list `goal lint` uses — that shared behaviour is unchanged and not gated by the page type. The watch surface is untouched: `validKinds`, `buildWatchTargets` and the resolve type set still name task, goal, theme and objective only. The goal command family's output, flags, exit codes and frontmatter allowlists are unchanged.
- feat: add `storage.TopicStorage` and thread the vault's topics directory through the storage configuration, the second layer of the `topic` command family. `Config` gains a `TopicsDir` key, `NewConfigFromVault` reads `vault.GetTopicsDir()` and `DefaultConfig` carries the `23 Topics` literal, so a vault that declares no topics directory keeps working and a configured override is used verbatim with no fallback. `FindTopicByName` refuses a name that would resolve outside the topics directory before any file is read, and refuses it as an `ErrNotFound`-class error so `ops.VaultDispatcher.FirstSuccess` treats a traversal attempt as a miss in that vault rather than aborting a multi-vault search; a name nested inside the directory still resolves. The check is local to the topic path — `baseStorage.findFileByName` is byte-identical, so the goal and task families keep their current behaviour. `WriteTopic` creates the parent directory it needs and otherwise mirrors the goal write path exactly: symlink refusal, `0600` file mode, unknown frontmatter keys preserved. A configured-but-absent directory reads as a miss rather than a fallback, and `ListPages` on it returns an empty result with no error. No command, flag or output changes yet.
- feat: add the `domain.Topic` entity and its own `TopicFrontmatter` wrapper, the first layer of the `topic` command family. A topic page now reads into a typed value carrying its frontmatter, its filesystem metadata and its markdown content, and every frontmatter key the entity does not recognise survives a read-write cycle untouched. The wrapper exposes a generic per-field `GetField` / `SetField` / `ClearField` view and deliberately carries no typed phase accessor and no phase/status enum: `GetField("phase")` returns the raw on-disk string with no validation, no default and no normalisation, so a page carrying a non-canonical phase stays readable and a page with no `phase` line reports no phase at all — the key stays absent from `Keys()` rather than being invented. No file is written, backfilled or defaulted by this change; the goal phase type, the task phase type and their normalisers are untouched.

## v0.141.1

- fix: `blocked_by` was the vault's only machine-readable dependency signal and nothing could write it — `task add` / `goal add` rejected it as an unknown field because the per-entity list-field allowlist named only `goals` and `tags`, and `remove`, which gates on the same allowlist, failed identically, so an entry could be neither appended nor pruned. The silent half was worse than the loud one: `task set <task> blocked_by "[[X]]"` took the unknown-field branch and wrote a **scalar**, which the list reader discards by design, so the command reported success while recording a dependency every reader ignored, and `task validate` passed on both shapes. The cost surfaced as an ordering inversion in the Sunday shutdown maintenance chain that went undetected because the dependency data was silently absent from the files meant to declare it. `add` and `remove` now append and drop one entry on the field's existing list for tasks and goals; `set` refuses any non-empty value, names the field and points at `add`; a write on a file whose `blocked_by` is a non-empty scalar is refused with the field, the expected list shape and the `clear` remedy named, and writes nothing; `set "<name>" blocked_by ""` and `clear "<name>" blocked_by` remain the legal clears, and `tags` / `goals` keep their comma-split coercion. The divergence is now visible: `vault-cli task validate`, `vault-cli task lint` and `vault-cli goal lint` report a scalar-shaped `blocked_by` as one non-fixable issue naming the field and the expected list shape, plain `task validate` exits non-zero, the JSON path keeps its exit-zero contract, and `task lint --fix` leaves the file byte-identical. The read side is unchanged: a scalar still reads as an empty list, and the `blocked_by` JSON field, the computed `blocked` boolean and `next-task` filtering keep the semantics spec 046 fixed.

## v0.141.0

- feat: stop `/vault-cli:plan-task` re-asking the same auditor question for every materialized instance of an unchanged recurring schedule template. A per-template verdict keyed on the `# Source` slug now suppresses already-adjudicated template-level findings, detects staleness with a date-normalized hash of the materialized body, and auto-files one deduped port-to-YAML follow-up.
- feat: `task-auditor` labels every finding on a CR-materialized instance as template-level or instance-level and reports the template slug, so the caller knows which findings a verdict can cover.

## v0.140.0

- feat: `commands/complete-goal.md` gains a recorded route past its Success-Criteria gate, distinct from `--force`. The command doc has always parsed the criteria (step 2a) and offered only `--force` (step 2b) — and `--force` records nothing, so a goal with real on-disk evidence for a criterion nobody will rubber-stamp was unclosable except by a silent flip. The new step 2b runs **before** `--force` is ever offered: it reads the goal's tasks from **frontmatter** (`vault-cli task list --goal "[[<Goal>]]" --all` — the page's `# Tasks` list has had no writer since v0.139.0 and may be stale or absent), compares **rows rather than totals** (a count difference is never drift; a per-row `status: completed` paired with `[ ]` is), and reads an `unticked_criteria:` frontmatter register whose entries must be `evidenced-not-ticked` with a matching `# Results` quote at their cited source. An `evidenced-and-tickable` entry **refuses** closure — leaving it unticked is a defect, not a choice — which is what stops the route quietly converting "should tick" into "won't tick". Both modes honour it: `--non-interactive` returns `success: false` on a refusal rather than falling through to `--force`. The mechanism and its precedence rule are documented vault-side in `Goal Closure Checklist` § Closing with evidenced-but-unticked criteria.

## v0.139.1

- fix: `vault-cli task set <task> phase planning` silently regressed finished tasks. `checkPhaseRegression` rejected only a **`todo`** target, so a write back to `planning` passed unguarded on any task already at `execution`, `ai_review` or `human_review` — and on a `status: completed` task the guard was never consulted at all. Observed 2026-09-19 in the Personal vault: six finished tasks had `phase` flipped from `execution` back to `planning` in a single obsidian-git autocommit (`bd76e6b4b1`), which is the state a reader trusts least — a merged PR and a deployed plugin beside `phase: planning`, indistinguishable on disk from a task that genuinely needs re-planning. The writer was **vault-ui's `PATCH /api/tasks/{id}/phase`**, which shells out to exactly this command, so a drag back to the planning column on the board was sufficient; the vault-ui access log names four of the six affected files, and the direction was established by port order against the known commit rather than assumed. Two prior guards missed it for independent reasons: this one knew only about `todo`, and the `work-on-task-assistant` stale-read fix is a *reader* repair with no write path at all. The guard now rejects a `planning` target on an in-progress task past planning and on a completed task, while leaving forward moves (`todo` -> `planning`, `planning` -> `execution`) untouched so the entry contract keeps working. `--force` remains the deliberate escape, and the error names it.

## v0.139.0

- feat: add `scripts/goal-task-link-count.sh`, the re-runnable form of the 2026-09-19 measurement that 112 of 256 non-terminal task→goal declarations in the Personal vault had no matching entry in the goal's `# Tasks` list. Re-derived under a named rule set the same day it gives **259 declarations / 111 missing (42.9%)**, plus 14 declarations naming a goal file that does not exist. The original figure was rule-sensitive — the headline moves 14 on the dangling-parent rule alone — so the script now **prints its counting rules alongside the numbers** rather than documenting them once: a dangling parent is excluded and reported separately (a different defect with a different remedy, since no link can be backfilled into a file that is not there), terminal tasks are excluded from the denominator, `|alias` / `#heading` / `dir/` wikilink forms resolve to one title, and membership is the **union** of every `# Tasks` section in a goal file. That last rule is not hypothetical: `Automate General Alerts Monitoring` carries two `# Tasks` headings, and the obvious first-heading-only implementation moves 2 declarations from linked to missing. It was found by running against the vault, not by reading the code — as were the two bugs the script shipped and fixed during authoring (goal existence derived from the link stream, so a goal with an empty `# Tasks` section read as absent; and the membership stream emitted after the declarations that test against it, which reported every declaration missing — the exact shape of the defect being measured, failing silently green). Tested against a fixture whose answer differs from the real vault's, plus a mutation case that proves the numbers are derived rather than recited.

- feat: demote the goal-side `# Tasks` list to a **derived view**, removing the last writer that kept it in step. `task-creator` step 11b appended a checkbox to each parent goal and `vault-cli task complete` flipped it, but the list is a denormalised copy of the tasks' own `goals:` frontmatter and it drifted: measured 2026-09-19 in the Personal vault, **111 of 259** non-terminal declarations had no matching entry. The largest ongoing class was never this code's output at all — those declarations were attached to an existing task *after* creation, on a path where **no code of ours runs**: a hand edit in Obsidian, or `vault-cli task add goals`, which writes the task's own frontmatter. `markGoalCheckbox` was the only writer of a goal's `# Tasks` list and had exactly one caller, so no hook on step 11b could ever have reached them. Writing harder on the one path that does run cannot fix a copy other paths mutate freely, so the writers are gone: `complete` no longer reads or writes any goal — its `GoalStorage` dependency is removed rather than left unused, so nothing can quietly start writing again — and with no checkbox to flip the `checkbox not found for task %s in goal %s` warning goes with it. Rollup reads `goals:` frontmatter. **Behaviour change:** `vault-cli task complete` no longer touches goal files, and the warning some workflows used as a divergence signal no longer exists. Existing goal pages still carry a stored list; migrating them to the derived form is a separate batch. It also removes a **correctness** defect found while implementing: the match was unscoped to `# Tasks`, so a goal whose Success Criteria reference a task by wikilink had the *criterion* ticked on completion instead of the task's own entry. Reproduced on disk 2026-09-19 — a rollup flipped a Success Criterion at line 45 and left the task's `# Tasks` entry at line 67 untouched, emitting no warning, because it had found a checkbox, just the wrong one. A criterion ticked by a rollup is indistinguishable on disk from one ticked deliberately, and Success Criteria are what goal closure reads. **The machine-readable contract is unchanged and already existed:** a goal's tasks are enumerated with `vault-cli task list --goal "[[<Goal Name>]]" --all`, which filters the `goals:` frontmatter. Consumers that cross-checked the stored `# Tasks` list against frontmatter — `/supervisor:worker-manager`'s goal branch is one — now have one side only, and must read both from frontmatter. Note the exact-match caveat: the filter compares the raw frontmatter value, so `--goal "Fleet Communication"` returns **JSON `null`** with exit 0 while `--goal "[[Fleet Communication]]"` returns the list. `null`, not `[]` — a consumer calling `len()` on it crashes with a type error pointing nowhere near the cause, and one testing truthiness reads it as "this goal has no tasks" and reports a clean sweep. Treat `null` as an error, not as empty.

## v0.138.3

- fix: the `/rename` hint in the work-on artifacts told the operator to run `/rename "<task>"`, but `/rename` takes the rest of the line verbatim — so following the suggestion named the session with literal quote characters. `commands/work-on-task.md` already carried the corrected form and the rationale; `agents/work-on-task-assistant.md` (×2), `agents/work-on-goal-assistant.md` (×2) and `commands/work-on.md` still emitted the quoted one. All five sites now emit the unquoted form. Found 2026-09-19 by `/coding:self-improve` on a probe session.

## v0.138.2

- fix: `execute-task` carried no manager redirect, so half of `work-on-task`'s chain still asked in the worker's own tab. v0.138.0 put the redirect in `plan-task` § 6 and narrowed `work-on-task`'s claim to `/plan-task` to match — honest, but it left `execute-task`'s step 1 ambiguity ask (the `Multiple matches → AskUserQuestion` site) as a question that goes nowhere, and `execute-task` already declared `AskUserQuestion` in `allowed-tools` without the paragraph that says where else to send it. It now carries the same redirect and declares `ListAgents`/`SendMessage`; `work-on-task`'s scoping sentence names both chained commands again, which is now true rather than narrowed. Found 2026-09-19 by `/coding:audit-slash-command` while reviewing PR #180.

## v0.138.1

- fix: work-on-task-assistant never connected a **fleet-spawned** session to its task. The session-connect title match was an exact string compare, but a supervisor prefixes the title it gives a spawned session (`⚙ <task>`) at spawn — before the step runs — so the compare returned zero and the guard took its "refusing to guess" branch, leaving `claude_session_id` and `metrics_sessions` both empty. Measured 2026-09-19 on the Personal vault: exact match 0 sessions, decoration-stripped 1; three tasks spawned through the documented fresh-start shape that afternoon carried 0 session-id fields each, against 2 for a task spawned the older way. The guard was correct and the matcher was wrong. The match is now **strip + scope + require uniqueness**: strip the leading decoration, restrict the scan to **live** transcripts (`LIVE_WINDOW` = 5 min, per `docs/session-liveness.md`), and still refuse on zero or multiple. Stripping alone is not sufficient — across a real fleet 81 stripped titles collide, and the scan carried no recency filter, so a strip-only fix would also bind tasks to sessions that had already ended.

## v0.138.0

- worker manager channel, second pass: **the block alone did not bind.** Verified live 2026-09-19 on a spawned worker — it loaded v0.137.0's `## You are a worker` section, hit a genuine content question ("a literal reading records a pre-runbook number as the post-runbook measurement — pin SC1 to the first rep after the runbook landed?"), and still raised it with `AskUserQuestion` in its own tab, never calling `ListAgents` once. The tool sequence says why: the question came from **`plan-task`'s** fix loop, whose body explicitly directs `AskUserQuestion` — a more specific and more recent instruction than a block at the top of `work-on-task`, ~130 lines earlier in the same context. So the redirect now lands where the asking happens: `plan-task` § 6 sends each gap question to the manager as well, both commands name the `AskUserQuestion` case explicitly, and the claim is scoped to `/plan-task` rather than to "any chained command" — `execute-task` also asks, and a claim it does not implement is worse than a narrower true one. `plan-task` gains `ListAgents`/`SendMessage` for the same reason `work-on-task` did.

## v0.137.0

- work-on-task: tell a worker it is a worker. The entry path stated nothing about the role — measured 2026-09-19 at v0.136.0 it was 128 lines with zero occurrences of "manager" — so a worker with a question wrote it into its own chat, where only someone sitting in that tab could see it, and the operator had to go find it. It now states the role, names the manager channel, and separates the two classes: **content questions** go upward via `SendMessage`, **permission prompts** never do — a peer message cannot release a harness gate, so routing one upward stalls the worker on a reply that never comes. Adds the resolution rule (an explicit name given at spawn wins; otherwise the `ListAgents` row matching the worker's topic, accepting either `<Topic>` or `<Topic> Manager`; nothing resolves → raise it in chat and keep working) and `ListAgents`/`SendMessage` to `allowed-tools`, without which the channel is not callable.

## v0.136.0

- work-on-task-assistant: treat a **deploy-shape claim** as a state pre-check, never as a fact. An assertion derived from repo state — "no image change → no `make mirror`" — cannot see the *running* pod, and stating it flatly invites a restart against a tag the cluster never pulled. The agent now surfaces the check the operator must run (compare the pod's `image` against the spec's) instead of asserting the outcome. Bit 2026-09-18: a token-only re-point plus `rollout restart` took prod Telegram delivery down ~40 minutes on an unmirrored tag, and `rollout undo` could not recover it because every revision named the same tag.

## v0.135.1

- sync-progress: never wikilink a file from another vault — a dated cross-vault name silently self-resolves to this vault's daily note

## v0.135.0

- feat: post-compact re-surfaces the open-items ledger (`📋 Open with the operator`) after compaction, so an operator instruction that is not yet a task — or a question not yet answered — survives the context wipe; report-only, keyed to the same session id as the checkpoint

## v0.134.1

- fix: the `agent-escalation` body the CLI publishes on an assignee clear is now byte-identical to the body `bborbe/agent-task-controller` publishes for the same transition — it names the task's status and phase and carries an Obsidian link into the parked task file, and it no longer repeats the task name and identifier that already travel in the notification metadata.

## v0.134.0

- feat: add an opt-in, bounded escalation transport. `pkg/config` gains a top-level `notification: {brokers, topic_prefix}` section, and `pkg/ops/escalation.go` adds `EscalationPublisher`/`NewEscalationPublisher` plus `NewKafkaNotificationSenderFactory`, which publishes an `agent-escalation` notification through the shared notification core on `<prefix>-core-notification-v1-request` — the same transport `bborbe/agent-task-controller` uses. An empty `brokers` value publishes nothing and opens no broker connection, so a standalone vault-cli is unchanged; a publish is a single attempt bounded to `EscalationPublishTimeout` (5s) and a failure is logged through `log/slog` and swallowed. Nothing publishes yet — the assignee-clear write paths are wired in a follow-up.
- feat: clearing a task's assignee through `vault-cli task set "<task>" assignee ""` or `vault-cli task clear "<task>" assignee` now publishes one `agent-escalation` notification into the shared notification core, so a park performed by hand reaches the operator's chat instead of staying silent. The publish is opt-in — with no `notification.brokers` in the config file vault-cli publishes nothing and opens no connection — and bounded to a single five-second attempt whose failure is logged and never fails the command, never changes its exit code or output, and never delays it past the bound.

## v0.133.2
- fix: narrow the numbered-sequence match in `/vault-cli:reflect`'s ENHANCE path from `^#+` to `^#{2,6}`, so a `#`-prefixed line inside a fenced code block is no longer counted as a section heading. v0.133.1 shipped `^#+`, which matches any heading depth — on a page whose code blocks contain `# 1. what is suppressed` / `# 2. the unfiltered source`, those comments were read as sections 1 and 2 and `uniq -d` reported collisions that do not exist. Observed on the **first real run** of the step it had just added: the check returned `1 2 17` against a page whose only true duplicate is `17`. The `tail -1` max is exposed to the same defect — a numbered comment higher than any real heading would silently inflate the next number. Excluding depth-1 is safe because vault notes never carry `# H1` (the filename is the title), and it leaves the collision detector working: a fabricated `### 5.` duplicate is still caught. **Worth recording why this reached a release:** the step was verified before shipping with a positive and a negative control, both synthetic, and neither contained a code fence — the failure mode existed only in real input. Fails safe in the meantime (it over-reports collisions, so a reader investigates a phantom rather than missing a real one), which is why this is a follow-up rather than a revert

## v0.133.1
- fix: teach `/vault-cli:reflect`'s ENHANCE path to handle numbered-sequence pages. The step said only "append as a subsection", which is right for `## Additional Insights` and silent for a page whose sections are a numbered list — so the next number gets guessed from whatever listing happened to be on screen. Observed 2026-09-17: a structure survey run as `grep -nE '^#{2,3} ' <page> | head -20` showed 17 numbered shapes on a page that had **37**, the new section was appended as `### 18.`, and it collided with an existing one; the duplicate was caught only by an unprompted re-validation. ENHANCE now derives the next number from the whole file (`grep -oE '^#+ [0-9]+\.' | sort -n | tail -1`), appends at `max + 1`, and verifies with `uniq -d` — renumbering its own entry on collision, never the existing one, whose number may already be cited elsewhere. Same read → write → verify shape `/email-inbox` already applies to its rule table. The `head` trap is named explicitly in the step, because a truncated structure grep reads exactly like a complete outline

## v0.133.0

- feat: a vault's config accepts a `topics_dir` key naming its topic-pages folder, read through `GetTopicsDir` and defaulting to `23 Topics` when the key is absent or empty. `vault-cli config list --output json` reports the key for a vault that sets it and omits it otherwise, exactly like the seven sibling directory keys. No command, flag, output format or existing config file changes.

## v0.132.2

- fix: `vault-cli task search` no longer exits 2 on every query. `pkg/ops/search.go` passed `--limit <n>` to `semantic-search-mcp`, which accepts `-n TOP_K`; the mismatch made the documented operator command fail with `unrecognized arguments: --limit 5` for any vault, and `--top-k` was unusable. The flag is now `-n`, so `--top-k 1` and `--top-k 3` return 1 and 3 results as documented. `--limit` was the only emitter outside `vendor/`. Separately, `prepare-compact` and `post-compact` prescribed `pgrep -af 'dark-factory|docker'` for the live-background check; `-a` prints full command lines and the pattern matched ~46 processes on a loaded machine, so following the checklist copied MCP `Authorization` headers into the transcript. Both now use PIDs-only `pgrep -f`, matching the rule `and.md` already documented, with a comment recording why.

## v0.132.1

- fix: `session-close` no longer hard-flags a bot-created queue task the session merely nudged. Phase 4.5's in-progress gate counts any `vault-cli task set` as "touched", so a session that parked or re-drove a fleet task — an `Analyze Sentry issue …` alert, a healthcheck probe — made the operator resolve it before the verdict could go clean, even though the session's own anchor was `completed`. Such a task is now excluded on the same terms as the created-this-session exclusion: no `claude_session_id` naming this session, not created here, carrying a producer's `task_type`. Observed 2026-09-14: two parked `sentry-fix` probes forced exactly that round trip.

## v0.132.0

- feat: `vault-cli watch --vault a,b` accepts a comma-separated vault list, watching every named vault in one process and stamping each event with its own `vault`. Whitespace around names is ignored, empty entries between commas are skipped, and a value that names no vault (for example `,`) fails with an error naming the value instead of silently widening to every vault. A single name and an omitted flag behave exactly as before, and every other command keeps single-vault `--vault` semantics through `getVaults`.

## v0.131.10

- docs: the four writing guides in `docs/` no longer instruct the reader to run commands that were never shipped. `theme-writing.md` and `objective-writing.md` each opened their TL;DR with a `Create:` line naming `/vault-cli:create-theme` and `/vault-cli:create-objective`; neither exists — not as a command (the plugin ships `create-task.md` and `create-goal.md` only), not as an agent (`theme-auditor` and `objective-auditor` ship, but there is no `theme-creator` or `objective-creator`), and not as a CLI subcommand (`vault-cli theme` and `vault-cli objective` expose `add`/`clear`/`get`/`lint`/`list`/`remove`/`search`/`set`/`show`, with no `create`). A reader following either guide dead-ended, and the correct path was documented nowhere. Both now state it: hand-author the file in the configured `themes_dir` / `objectives_dir`, with the vault's own `theme_template` / `objective_template` available as a pointer. Separately, `task-writing.md` and `goal-writing.md` documented the legacy `todo` status as canonical — in their frontmatter examples, their valid-values lists, and their lifecycle tables — while `pkg/domain/task_status.go` declares `next` canonical and maps `"todo" → next` on read. Both now list `next` first and name `todo` as a read-only legacy alias. Phase `todo` is deliberately untouched: it remains canonical for `phase` (`pkg/domain/task_phase.go`, `pkg/domain/goal_phase.go`), and only the `status` occurrences changed. Finally, both docs hardcoded a vault directory (`24 Tasks/`, `23 Goals/`) on the very line that states the agent must never hardcode paths; those values are another vault's shape, so the parenthetical is gone and the "never hardcode paths" sentence now stands alone. Docs-only.

## v0.131.9

- fix: `execute-task` and `execute-goal` no longer tell the operator to run `reopen`, a command that does not exist. Five refusal messages across the two commands instructed `Run reopen if you need to continue work` / `if work needs to resume`, and there is no such subcommand — not among the 34 shipped commands, and not in `vault-cli task` or `vault-cli goal`. An operator who hit a closed task followed the instruction and failed, and the real recovery sequence was documented nowhere. Both commands now carry it inline: `vault-cli task set "<name>" status in_progress`, then `phase execution`, then `vault-cli task clear "<name>" completed_date` — the last step because `task complete` writes that stamp and nothing removes it on reopen, leaving a stale completion date on an active task. `execute-goal.md`'s output list is also brought in line: it had dropped the instruction its sibling refusal case still carried, so the command was inconsistent with itself as well as with the CLI. Text-only change to two command files.

## v0.131.8

- fix: `session-close` Phase 3.5 now detects detached-HEAD worktrees, which the branch-based orphan tests cannot classify. For a detached worktree `git branch --show-current` returns an empty string, so the remote-branch probe matches nothing, the merge-commit name comparison never fires, and the commit count reads zero because a release tag is an ancestor of master. All three negatives are read by the existing rule as "leave it alone". These worktrees are common: rebuilding a component at its deployed pin creates one per component, and a single fleet rebuild creates a dozen. Observed 2026-09-13 with 15 such worktrees across 11 repos, none of them flagged; they were found only by listing worktrees by hand. Phase 3.5 now flags a detached worktree outright and skips the two branch tests, since it holds no branch and therefore no unpushed work. Text-only change to one command file.

## v0.131.7

- fix: `work-on-task-assistant` now extracts **traps** from surfaced runbooks and carries them into the digest as a `⚠️` line. Runbook extraction was scoped to procedural content ("slash commands, quick checks, fix procedures"), so the lines that make a correct run *look* broken never reached the session — while the guides channel one rung down already extracted decision rules verbatim on the grounds that they "gate analysis conclusions". Traps gate conclusions the same way. Observed 2026-09-13: `Agent - Re-Drive Parked Tasks` line 144 warns *"Treat the delay as unbounded… Do not size a watcher's timeout from the 90 s figure… During the wait the re-drive looks like it silently failed."* The digest carried only the quick action; working from it, a session sized a 5–6 min watch against a ~10–13 min dispatch, declared two levers dead, and built a split proposal on that conclusion — against a warning already present in the file the digest was built from. The runbook was correct; the digest was the defect. Text-only: one agent file, no script or command change.

## v0.131.6

- fix: task-auditor skips agent-pipeline task artifacts (`task_type:` + one of `trigger_scope:`/`target_vault:`/`job_started_at:`) instead of grading them against the human Task Writing Guide, which they were never written to satisfy. Takes a reduced path before the reference reads: no score, no structural findings, MAJOR/MINOR-tagged content findings only (status-vs-outcome contradictions, live-state contradictions, stale superseded text, missing owner). Human-authored tasks are unaffected.

## v0.131.5

- docs: Correct scenario 005's trust precondition — it listed "a fresh tmux session" among the environments that do not inherit Claude Code's folder-trust decision, which is false and stopped an operator from running a walk that would have passed. The decision is path-keyed in `~/.claude.json`, not tied to a terminal, so a same-`HOME` tmux inherits it; only an isolated `HOME` or a sub-agent shell loses it. A tmux walk of this scenario then passed end to end.

## v0.131.4

- fix: `plan-task` sub-check 3 (Falsifiable) now names a second failure shape — a constructed probe whose input shape the system never produces. A hand-built case passes for reasons unrelated to the claim when the shape it exercises never occurs, and it reads as a positive control, which is worse than having none. Observed 2026-09-11: a criterion required flagging a worktree carrying commits beyond base; a probe was built to exactly that shape and passed, but these repos merge with merge commits only, so every real orphan's tip stays an ancestor of master and the count reads **0** — probe shape and real population disjoint, caught by a peer review rather than by the gate. The check now asks whether the exercised input exists in the real population, and requires the evidence to be drawn from the population the claim quantifies over.

## v0.131.3

- fix: `session-close` Phase 3.5 no longer reads a merged worktree as freshly created. v0.131.1 added a commit-count test to stop the phase flagging never-pushed worktrees, but that test is not a merge detector on these repos: they merge with merge commits only, so a merged branch's tip stays an *ancestor* of master, `git merge-base HEAD origin/master` returns HEAD itself, and the count reads **0** for precisely the case the phase exists to catch. The guard therefore classified every merged worktree as just-created and silently disabled orphan detection — observed 2026-09-11, where all ten orphaned worktrees in `vault-cli` computed 0 commits beyond base and none would have been flagged. Phase 3.5 now runs a second test beside the count — a merge commit on `origin/master` naming the branch — and flags the worktree when **either** is positive; both negative is the only "leave alone". Verified against a freshly-created probe (both negative → left alone) and all ten orphans (merge record positive → flagged).

## v0.131.2

- fix: the `work-on-task` → `plan-task` chain no longer plans or edits a task a live sibling session already owns — `plan-task` reads the owner's session state at step 2 and re-checks it before every mutation, hard-stopping in NO-ASK mode and requiring an explicit answer in interactive mode
- fix: `work-on-task-assistant` no longer spawns a second session onto a task the calling session is already working — the status flip stops routing through `vault-cli task work-on` when session-connect left `claude_session_id` empty, which is the one case where `work-on` spawns instead of taking its cached path
- docs: three inline session-liveness definitions (`work-on-goal-assistant.md`, `output-formatting.md`, `task-status.md`) collapse into `docs/session-liveness.md`; fresh-transcript-with-no-process is now `indeterminate`, not `live`

## v0.131.1

- fix: `session-close` Phase 7 invoked its checker by a cwd-relative path, so the check never ran in a real session. `scripts/daily-note-has-entry.sh` ships inside the plugin, but Phase 7 executes from a vault — which has no `scripts/` — so `bash scripts/daily-note-has-entry.sh` resolved to nothing and the phase silently degraded to a hand-check. It passed under `make test` only because there the cwd *is* the plugin repo. The script is now resolved under the plugin root, independent of cwd. (`CLAUDE_PLUGIN_ROOT` is not set in a session, so it could not be used.) Separately, Phase 3.5 called a freshly-created worktree "orphaned": a branch absent from the remote has two causes, and the bare `ls-remote` test could not tell a merged-and-deleted branch from one never pushed. A worktree with **zero commits beyond its base** is now recognised as just-created and left alone — observed 2026-09-11, where two such worktrees both read "remote gone", one of them a sibling session's created minutes earlier, and the closer would have named live work for removal.
- fix: `prepare-compact` recorded machine-wide `pgrep` hits as this session's carry-over `background` items even when they belonged to sibling sessions. The checkpoint's "Live background" line must name only processes this session spawned (conversation `run_in_background` / `Monitor` calls); possibly-sibling hits are now marked as such and left for `post-compact` to verify ownership before re-arming. Observed 2026-09-11: three recorded pids turned out to be a sibling session's vault-ui watch plus a dead process.

## v0.131.0

- feat: `blocked_by` frontmatter on tasks and goals is now a typed dependency list — `vault-cli task list --output json` and `vault-cli goal list --output json` emit the raw `blocked_by` array plus a computed `blocked` boolean (blocked iff any named blocker is not `completed`; a missing, unreadable or status-less blocker counts as blocked). Additive only: an entity without `blocked_by` emits neither key and every existing field is unchanged.
- fix: `/vault-cli:next-task` no longer recommends tasks whose dependencies are unmet — it reads the typed `blocked` flag from `vault-cli task list --output json` instead of content-scanning for `**Blocker:**` / `Blocked by:` / `Prerequisites` patterns, and reports filtered tasks as a count rather than by name.
- docs: `task-writing.md` and `goal-writing.md` now describe `blocked_by` as a dependency list whose derived blocked state is orthogonal to `status` — the "`blocked_by:` field populated triggers `hold`" phrasing is removed, the resolution rules (case-insensitive, wikilink-aware, same-kind, unverifiable-blocker-counts-as-blocked, no transitive walk) are documented, and the JSON surface (`blocked_by` / `blocked`) plus the next-task behaviour are named.
- feat: `work-on-goal-assistant` groups and recommends from the typed `blocked` flag emitted by `vault-cli task list --output json` instead of scanning task file contents for blocker patterns — every plugin recommendation path now reads blocked state from one typed source.

## v0.130.3

- fix: `task-status` and `goal-status` output now always leads with the Async State Closer anchor pair — a clickable `🎯 Goal:` line (goal link, SC + subtask counts, optional `binding:` segment from goal frontmatter) and a clickable `📌 Task:` line (task link, phase, session suffix `(this one)` plus `⚠️ also claimed by peer <prefix>` when a live foreign session id is recorded). Both lines use `obsidian://open?vault=<vault>&file=<percent-encoded relpath>` links per the Obsidian rules; the pair sits above the existing assessment block and replaces the standalone `📎` task-link line. `goal-status` now resolves the goal inline and passes it to the agent, fixing sub-agent goal detection. Anchor-pair recipe codified in `docs/output-formatting.md` § Anchor pair; `binding:` documented as an optional goal frontmatter field in `docs/goal-writing.md`.

## v0.130.2

- fix: `session-close` verdict mode 2 ("clean, but reflect/self-improve fired") now emits a **numbered** list instead of bullets, and its closer offers `pick — 1. … · 2. … · 3. nothing — close` instead of `nothing — session closed`. Mode 3 has always been numbered; mode 2's bullets were an inconsistency, and the items are invocable commands the operator answers by pointing at (`do 1 + 2`). The old closer also asserted "nothing" directly above a list of actions, which the global closer rule already forbids.

## v0.130.1

- fix: `task-status` output now always leads with a clickable `obsidian://` link to the resolved task (emitted on every run, including `Next:` / `✅ Task complete` / `❌` branches). The link is built from the resolved task path — vault basename + path from `vault-cli config list`, percent-encoded per Obsidian links rules.

## v0.130.0

- docs: add `docs/output-formatting.md` — codifies the terminal-report conventions (glyph mapping `[x]`/`[/]`/`[ ]` → `✅`/`⏳`/`❌`, `ℹ️` legend, section-header counts, `▶ Next:` anchor) and cross-references the vault's [[Icons.md]]. `task-status` gains the `ℹ️` legend line under Status when any item is incomplete.

- feat: `task-status` grouped-checkbox output now renders state as display glyphs (`✅` done / `⏳` in-progress / `❌` pending) instead of echoing raw markdown tokens; disk checkboxes stay `[x]`/`[/]`/`[ ]` untouched. `goal-status` is unaffected (aggregate-only output, already emoji).

## v0.129.0

- feat: `work-on-task-assistant` Phase 6 now extracts **methodology content** from surfaced guides, not just runbook content. It previously read the first ~100 lines and pulled only slash commands, quick checks, and fix procedures — so decision rules that gate analysis conclusions (30-trade minimum sample, REDUCE/MONITOR option, ±5–10% win-rate variance bands) never reached the orientation report, and sessions re-derived methodology from first principles (observed 2026-07-21: a V6 GBPJPY post-mortem misclassified DECLINING as FAILED). The agent now reads the whole guide (≤300 lines) and extracts decision tables, numeric thresholds, and classification checklists verbatim, naming the source section; the report gains a `🔑 Methodology rules` block separate from runbook quick-action bullets.

## v0.128.0

- feat: `plan-task` gains a third sub-check on the E2E-verify gate — **falsifiability**. The gate previously tested whether a verify subtask was *specific* (procedure + observable) but not whether its evidence could *discriminate* a working implementation from a broken one. The recurring miss is an absence assertion over a window shorter than the period of the event it rules out (`"no writes in 15 min"` when writes fire every ~25 min), which passes on a no-op. The new check names the shape, requires widening the window past one full period, and requires leading with a positive count rather than an absence. `/vault-cli:drive` Axis B already asked this question, but only after work had started.
- docs: add the matching authoring rule to `task-writing.md` § Evidence Shape, so the constraint is stated where criteria are written, not only where they are gated. Also qualifies the dev-ladder's `≥15 min` — it is a floor for *alert* watching, not a valid window for an absence-based symptom check, which was the exact source of the defect.

## v0.127.0

- feat: add task-auditor Task Scope Fit smell 8 — a recurring task carrying a one-off criterion. Fires on its own rather than counting toward the 3-smell threshold, since it is a per-criterion correctness defect, not a size signal. Includes the "would this be true again next firing?" test, both recurring-detection signals, and a successor-check clause so the scaffolded next instance is fixed too.
- docs: add the matching task-writing authoring rule to § Scope Check, so the constraint is stated where tasks are written, not only where they are audited.

## v0.126.3

- fix: session-close offers "leave it open" as an anchor-task resolution — a task gated on a scheduled event is neither finished nor abandoned, and the previous complete/defer/hold menu had no correct option for it

## v0.126.2

- fix: `pkg/ops` a failed headless `work-on` turn now surfaces the child's own reason as the FIRST line instead of burying it. `sessionFailureResult` and `goal_workon`'s equivalent no longer re-log an error they already return — that second copy carried a full `bborbe/errors` stack to stderr, and vault-ui concatenates stderr into its red banner. The secondary "turn rejected by predicate" signal drops from `Warn` to `Debug` for the same reason. Measured against a seeded failing turn: stderr goes from ~45 lines to 2, leading with `start claude session: <child result text> (<failed predicate>)`. Completes spec 045 SC5.

## v0.126.1

- fix: `/vault-cli:post-compact` now reads the anchor task's parent goal from the task file's own `goals:` frontmatter instead of trusting the checkpoint's `Goal:` line. That line is prose written at checkpoint time and validated against nothing, and a wrong goal name still returns a valid status — so the anchor check passed while the goal was misattributed for a whole session, including its success-criteria counts in every closer panel.

## v0.126.0

- fix: `pkg/ops` `runDetachedTurn` precedence — a validated turn result now overrides a non-zero child exit, so a clean headless-turn blob is a success even when the child exits non-zero. Parsed-but-rejected output leads with the child's own `result` text (predicate named in parentheses), and the child's exit status is reported only when the output is unparseable or missing.
- test: `pkg/ops` write-back specs prove the spec 045 clear-vs-retain consequence end-to-end through `Execute` on real vault files — the task path retains the pre-persisted session id (and the goal path persists it) when a non-zero-exit turn's result validated, and both paths still leave no session id when the turn reported its own failure, with the child's reason leading the surfaced error.
- fix: `docs/work-on-session-lifecycle.md` contract — the validated result outranks the exit code, so a headless `work-on` turn that completed successfully is no longer discarded because its child process exited non-zero: the session id persists and the Vault UI offers Resume. A genuinely failed turn still clears the id and now reports the child's own reason instead of `exit status 1`.

## v0.125.1

- docs: `commands/verify-goal.md` rule matrix updated to match the relaxed forward `in_progress` rule (goal `in_progress` → subtask `backlog`/`next`/`in_progress`/`completed` all aligned).

- fix: `verify-goal` forward status-consistency rule for `in_progress` goals relaxed — subtasks at `backlog`/`next`/`in_progress`/`completed` are all aligned under an active goal (queued work is normal), matching the documented matrix (goal `in_progress` → task `backlog`/`next`/`in_progress`/`completed`). Previously every subtask had to be `in_progress`/`completed`, false-positiving active goals with queued subtasks. The `completed`-goal → all `completed` rule and the inverse rules are unchanged.

## v0.125.0

- feat: `verify-goal` status-consistency check gains the inverse direction — a subtask may not outrank its goal. If a goal is not `in_progress` (`next`/`backlog`/`hold`/`aborted`) no subtask may be `in_progress`; if a goal is `backlog` no subtask may be `next` or `in_progress`. Report-only, matching the goal-necessity check; never modifies goal or task files.

## v0.124.1

- fix: `session-close` goal-anchored detection now also fires on the conversation signal — a touched goal that this session ran `/vault-cli:work-on-goal` on is goal-anchored even when the goal carries no `claude_session_id` (the assistant refuses to guess when its title-match finds 0 sessions: headless runs, un-renamed sessions). Previously such a goal session was mis-detected as task-anchored and the open goal flagged as outstanding — the exact close-offer-on-an-open-goal defect the goal-session mode exists to fix. Found by e2e on 2026-09-06.

## v0.124.0

- feat: `work-on-goal` is now a management session — Phase 3 ("Drive to execution") drops the `plan-task` → `execute-task` auto-chain and hands the recommended task off instead. It classifies the task's session state (live / quiet / indeterminate / none, per vault-ui's `classify_session_state` contract), reports an existing session, or offers an approval-gated `vault-cli task work-on "<task>" --mode headless` background start with a returned resume command. Headless / NO-ASK mode surveys, records the recommendation, and stops — no task is ever flipped to `phase: execution`. The goal's next-open-task walk is reused from `execute-goal`, not re-implemented.
- feat: `session-close` gains a goal-session mode. A goal-anchored session's `in_progress` goal with open tasks is no longer an outstanding item (the designed steady state); the close offer is gated on the goal draining (all tasks terminal); the closer names the next open task under the anchored goal; and the "never name a specific next task" prohibition is explicitly scoped to task sessions.

## v0.123.0

- fix: work-on-task-assistant labelled its runbook section as if it were the runbook — it is a derived digest, and acting on it skipped a linked runbook's preflight steps
- feat: work-on-task-assistant names runbooks that a retrieved runbook links onward to, instead of folding their summaries into the digest

## v0.122.4

- fix: `session-close` Phase 8.6 check #2 (broken outbound links) now carries the same array-construction and sanity-check mandate that check #1 already documents. Both checks search every path in `VAULT_CONFIG`, but only check #1 warned that zsh does not word-split an unquoted `$paths` — so a check #2 sweep built the naive way passes all paths to `find` as one argument, the search fails, stderr is swallowed, and every target reads UNRESOLVED. Observed reporting 18 of 18 links broken (including a page whose absolute path had just been printed) where the true count was 5; the 13 false positives buried the real dead links. Negatives must now be proven against a non-empty path array and a known-good link before they are believed.

## v0.122.3

- fix: `vault-cli task set phase todo` on a task with `status: in_progress` whose current phase is `execution`, `ai_review`, or `human_review` is now rejected as a lifecycle regression — a bulk `task set phase todo` loop regressed 80 active tasks on 2026-09-02, silently stalling their execution pipeline. A deliberate reset passes the new `--force` flag on `task set`. Also raised the `lint` target's golangci-lint timeout to 10m (the 5m config timeout was exceeded in practice).

## v0.122.2

- fix: `session-close` Phase 3 now scopes dirty files and unpushed commits to what THIS session edited. A repo the session merely visited can hold a sibling session's work; flagging it asked the operator to adjudicate work that was not theirs. Phase 5 already applied this reasoning to processes ("flagging someone else's is a false positive that makes the verdict untrustworthy") — files never got the same treatment. Non-overlapping paths are now reported as informational and never named in the closer's `approve:` line.

## v0.122.1

- fix: session-close Phase 1 counted only `Edit`/`Write` tool calls as "touching" a task or goal file, so a session whose vault writes went through `vault-cli task set` reported zero touched tasks and Phase 4.5's anchor gate never ran. `/plan-day` writes exclusively via `task set`, so plan-then-close sessions closed clean over `in_progress` anchors. Phase 1 now states that CLI frontmatter mutations count. Observed with three unflagged `in_progress` tasks.

## v0.122.0

- feat: task-auditor runs four rigor passes on every task — hedge-word audit (flags decision deferrals, not descriptive English), adversarial laziness (mandatory concrete laziest-work one-liner, -2 on FAIL), evidence shape per Success Criterion, and MVP framing. The first three are ported from dark-factory's spec-auditor and adapted spec→task; MVP framing is new.
- feat: task-writing.md gains a canonical "Evidence Shape" section — the procedure / observable / artifact triad that plan-task already enforced, now written down once and extended with state-transition and negative-evidence shapes. plan-task and task-auditor both cite it instead of defining rival vocabularies.
- feat: Scope Check and the Preflight Checklist gain MVP-framing, evidence-shape and hedge-word questions.

## v0.121.5

- fix: daily-note-has-entry reported a present entry as absent on real notes — `awk | grep -q` under `set -o pipefail` let awk die of SIGPIPE (141) once grep short-circuited, which pipefail promoted to the pipeline status. Replaced the pipeline with a command substitution + here-string. Added a generated large-note regression case; the existing fixtures were all too small to reach the pipe buffer, so every one of them passed while real daily notes failed.

## v0.121.4

- fix: session-close Phase 7 representation check could pass on zero entries — the `awk` range ran to EOF (`,0`) and the grep was unanchored, so a `[[wikilink]]` in any later section (e.g. a checkbox inside another session's entry) counted as representation. This failed in the intolerable direction: Phase 2's exception consults the same test, so a false pass silently suppresses the entry-writing Phase 7 exists to guarantee.
- refactor: extract that check to `scripts/daily-note-has-entry.sh` with `scripts/daily-note-has-entry-test.sh` (13 cases, wired into `make test`). It had shipped three bugs as an inline snippet — hardcoded heading level, unescaped title metacharacters, and the range/anchor pair — each invisible to reading and obvious to running. Three of the regression cases fail against the pre-fix implementation. `commands/session-close.md` shrinks 588 → 567 lines.

## v0.121.3

- fix: `/vault-cli:post-compact` now re-reads the anchor task's live status — and its parent goal's, when it has one — instead of re-emitting the checkpoint's `State:` line as current. That line is a snapshot from checkpoint-write time; work continues after `prepare-compact` runs, including completion, so it is stale by construction. The new "Re-verify the anchor task and goal" step resolves both via `vault-cli task get` / `vault-cli goal get`, drops carry-over items that existed only to advance a now-terminal anchor, reports the delta as `⚠️ anchor task completed since checkpoint`, and surfaces a failed lookup as unverified rather than falling back to the checkpoint. It runs before the re-arm step so a watcher is never re-armed for finished work. Observed 2026-09-04: a checkpoint recording `SC 3/5 ... status: in_progress` outlived the task's completion 3.5h later, and post-compact reported a soak check as the next action for criteria already signed off. Mirrors `session-close.md` Phase 4.5, which already checks goals alongside tasks.

## v0.121.2

- fix: `vault-cli resolve <name> --output json` without `--vault` now searches every configured vault — a vault that does not contain the name no longer terminates the search, the first vault that resolves it wins, and `found:false` is emitted only after all vaults have been searched (with the internal "not found in any vault" error consumed rather than surfaced).

## v0.121.1

- fix: `/vault-cli:work-on-task-assistant` Phase 7.5 readiness nudge now resolves `STATUS` and `PHASE` via live `vault-cli task get "<task>" status|phase --output json` instead of the run-start file snapshot. The nudge (and the `(phase: …)` suffix appended to the report's `Status:` line) previously used the task file as loaded at Phase 3, so a phase transition that landed mid-run — a concurrent session's `/execute-task`, an operator flip, or an auto-chain — was invisible, and the assistant emitted a stale `phase: planning` gate warning on a task that was already past planning. Observed 2026-08-08/09 and reproduced via a controlled mid-run phase flip. Matches the file's own Phase 3 prerequisite rule ("Resolve each via CLI — never by reading the file or its frontmatter").

## v0.121.0

- feat: `vault-cli task show "T" --output json` and `vault-cli task list --output json` now report the boolean `flag` field from frontmatter — `"flag": true` / `"flag": false` / omitted when un-flagged (omitempty), so downstream consumers like vault-ui can render and sort flagged cards.

## v0.120.0

- feat: `/vault-cli:task-status` now re-evaluates the task's phase and plan state before reporting. The `task-manager-agent` status action (which already parses the task's frontmatter and `# Success Criteria` / `# Tasks` / `# Definition of Done` sections) now classifies the task into one of nine branches (closed / ai_review / human_review / not-started / plan-ready / gate-not-run / plan-unvalidated / plan-complete / in-progress), emits a `Plan:` line (`validated · N/M subtasks · complete|not complete` vs `not started (missing SC/Tasks)`), and recommends the next gated command (`/execute-task`, `/plan-task`, `/complete-task`, `/work-on-task` or none) at the top of its grouped output. The assessment is recommend-only — neither the command nor the agent mutates status, phase, or checkboxes, keeping `/execute-task` and `/complete-task` the sole phase flippers per the Task Lifecycle Guide. The classification stays in the agent (single parser); the slash command remains thin and orchestrates detection + delegation only.

## v0.119.0

- feat: task frontmatter gains a boolean `flag` field — `vault-cli task set "T" flag true|yes|false|no` writes it (case-insensitive; invalid values error and write nothing), `vault-cli task clear "T" flag` removes it, and `vault-cli task get "T" flag` reads `true`/`false`/empty. The flag round-trips with the same omitempty semantics as the rest of the map and is orthogonal to status, phase, priority and the date fields.

## v0.118.6

- fix: `/vault-cli:session-close` Phase 4.5 no longer hard-flags follow-up tasks the session itself created. "Touched" is implemented as "edited a file under `tasks_dir`" and creating a file counts as editing it, so every session that filed a follow-up tripped the anchor gate — a whole legitimate category, since new tasks default to `in_progress` by vault convention. The only lever available at close was a status flip, which silences the gate without changing anything real; the operator reported it as near-daily. A touched task is now excluded when its file was created this session AND its `claude_session_id` does not name this session, so a task that was created *and then worked* still hard-flags as the anchor. Phase 4.6 excludes the same category, so the two phases stay consistent rather than handing the false positive to each other. Phase 4.5's original scoping (v0.77.0) weighed *mine vs sibling-session*, and the hard-gate tightening (v0.117.3) closed the annotation loophole — neither considered *created-this-session*.
- fix: `/vault-cli:reflect` no longer calls `check_duplicates` on a file that does not exist yet. CREATE step 2 passed `file_path` for the page step 3 then creates, so the pre-write duplicate check could never fire; it is now a `search_related` on the drafted summary sentence, with `check_duplicates` moved to a post-write backstop. Step 3's candidate search also required ≥2 queries framed by domain rather than by the drafted title — a title-derived query returns pages phrased like the draft and misses pages stating the same thesis in different vocabulary. Observed 2026-09-02: a near-duplicate of an existing page was written and then deleted after the existing page surfaced only incidentally. The non-semantic-search fallback carries the same ≥2-framings requirement — keyword matching is weaker at exactly the miss this guards against — and when `check_duplicates` is unavailable the report now says the page was pre-write-checked only, rather than implying a backstop ran.

## v0.118.5

- fix: `/vault-cli:sync-progress` now resolves the daily-note date with `date +%Y-%m-%d` instead of leaving `YYYY-MM-DD` as an unexplained placeholder. A session spanning midnight or resumed days later has a stale sense of "today", so the entry landed in a past day's note where the work is invisible on the day it happened — observed 2026-09-02, an entry written to `2026-08-30.md` three days late and caught only incidentally by `session-close` Phase 7, which already resolves the date correctly. Sibling of the existing stale-copy guard in the same section: stale input, different field.

## v0.118.4

- fix: `/vault-cli:execute-task` auto-invoke no longer strands a headless run at a confirmation gate. The NO-ASK mode now propagates into the auto-invoked subtask command (` --non-interactive` is appended, matching what `/vault-cli:work-on-task` Phase 5 already does when chaining inward), and a command that defines no non-interactive contract — or whose contract needs a confirmation it cannot obtain headlessly — is printed rather than invoked. Previously the contract declared this branch "unchanged" under NO-ASK, so a `claude --print` run could auto-invoke an interactive command, do substantial work, then stall at a gate with no operator to answer it, leaving the task parked in `execution` with its first subtask unchecked.
- fix: `/vault-cli:execute-task`'s auto-invoke allowlist no longer contradicts its own examples. The rule said "bare-name commands and skills shipped by those same plugins" while citing `/start-day`, which is vault-local (`<vault>/.claude/commands/`) and shipped by no plugin; resolving that ambiguity by matching the example widened the blast radius, the opposite of the section's purpose. Vault-local commands are now explicitly in scope, which is what `recurring-task-creator`-generated task files require — their first subtask is routinely a bare vault-local command.

## v0.118.3

- fix: `task work-on` now persists the fresh `claude_session_id` and its `metrics_sessions` entry to the task file before the headless Claude session is spawned, so the session's own `/vault-cli:work-on-task` session-connect reads the field already set and keeps the fresh session instead of scanning the transcript directory and attaching whichever transcript was most recently modified (in a fleet of concurrent sessions, rarely the fresh one); a failed spawn now triggers a re-read-based compensating clear that removes the id and that run's metrics entry, preserving the invariant that an id on disk means a resumable session — frontmatter the child wrote before failing survives, and a failed clear never masks the spawn error

## v0.118.2

- fix: `/vault-cli:work-on-task` session-rename suggestion now emits `run /rename <name>` without quotes — `/rename` takes the rest of the line verbatim, so a quoted suggestion named the session with literal quote characters.

## v0.118.1

- fix: a second `task work-on` / `goal work-on` (or a second Resume) against a session id whose per-session lock is already held is now refused with `ErrSessionBusy` instead of spawning a second claude process onto the same transcript — two writers on one jsonl silently corrupt it. An exclusive, non-blocking flock (`LOCK_EX|LOCK_NB`) is taken before any claude process is started or resumed, keyed by session id, released on every start-return path and by the kernel on process death (normal exit, crash, SIGKILL — no stale lock), and the interactive resume's lock fd survives the exec so the resumed claude holds it until exit. The interactive TTY branch and scenario 005 are unchanged.

## v0.118.0

- feat: `work-on-task` / `work-on-goal` / `work-on` now connect the current session to the entity — when the task/goal's `claude_session_id` frontmatter is empty, the assistant writes the current session's real UUID (detected from the transcript dir, falling back to the entity name), and the report suggests running `/rename "<entity>"` so the session is named after the task/goal. Task↔session link is now visible in the session list / Vault UI.

## v0.117.3

- fix: `session-close` now treats an `in_progress` anchor task as a hard gate on the clean verdict — an unfinished touched task forbids the `✅ Nothing to do` / `⚪ DONE` output entirely (mode 3 outstanding is forced), and the closer's `approve:` line must name that task's resolution (complete / defer / hold / abort), never a different item. Previously the task was surfaced as outstanding but the operator could name another item (e.g. a worktree cleanup) in the closer and the session closed `⚪ DONE` with the anchor still `in_progress`. Observed 2026-08-30 on a standing-trigger task that stays `in_progress` by design; it now blocks the clean close until explicitly resolved.

## v0.117.2

- fix: `session-close` Phase 2 now decides from the daily note itself, not from memory of what ran. Its "already synced" exception fired only when `/vault-cli:sync-progress` had run earlier in the same conversation, which misses the common route where the entry was written during task execution — recurring operational tasks routinely carry a `Document findings in today's daily note` subtask, so the record is a task deliverable that lands before close. Observed 2026-08-29 on a Prometheus alert-triage session: the entry was present, the clause did not recognise it, the command reported the skip as a deviation, and the operator had to invoke `/vault-cli:sync-progress` by hand — which wrote nothing, confirming the record was already complete. The exception is now keyed on Phase 7's representation check (route-agnostic: "is the record there") rather than on the proxy "did the skill run", and both routes must still state the skip explicitly in the Phase 9 output.

## v0.117.1

- fix: non-interactive `task work-on` / `goal work-on` now wait for the detached headless turn to finish before persisting `claude_session_id`, so the Vault UI only offers Resume against a complete transcript — previously the id landed within ~10s while the turn was still writing, and `claude --resume` failed with "session not found" or replayed partial output. The wait is bounded by a 30m turn timeout (a wait bound, never a kill — the child stays detached), and the turn's JSON result is now validated on both branches, so a failed or zero-turn session persists no id at all. The interactive TTY branch is unchanged.
- fix: a failed session-id persist (re-read or write error) no longer reports the id back to the caller — nothing landed on disk, so returning it advertised a session the Vault UI could not resume. Affects `task work-on` and `goal work-on` on every branch, including the cached-session path.
- test: fix a data race in the work-on session specs — the blocking-waiter and turn-bound channels were `Describe`-scoped and reassigned per spec, while the waiter goroutine parked on them outlives the spec that started it (`StartSession` can return via the child-exit branch first). Both are now captured spec-locally, and the turn bound is read through a channel so the assertion has a real happens-before edge. `go test ./... -race` is clean.

## v0.117.0

- feat(plan-task): add a `Blast radius named` hard non-negotiable — a task whose subtasks push to a registry, deploy, mutate a cluster, or need a credential/secret must name the external system AND the account written to. Closes the gap where the owner only discovers what was automated at the credential request, after the work has shipped (observed 2026-08-27: a publish-on-tag CI shipped and was then reverted across two PRs once its Docker Hub push became visible).

## v0.116.6

- fix: bump errcheck to v1.20.0 for Go 1.27 compatibility

## v0.116.5

- docs: correct `commands/update-task.md` — checkboxes are ticked by direct body edit, then `vault-cli task update` syncs the derived status; the CLI cannot tick a specific checkbox (it recomputes status from checkbox counts via `statusFromProgress`)

## v0.116.4

- test: assert the liveness window against `livenessWindow` via the injected waiter instead of a wall-clock tolerance — the previous spec finished in microseconds against a no-op waiter and would have passed for any window value, including zero

## v0.116.3

- fix: `task work-on` / `goal work-on` no longer wait for the entire headless bootstrap turn before returning a session id. `StartSession` now takes a caller-minted session id and, on the non-interactive branch, spawns the child detached (`exec.Command` + `Setpgid` + `os.DevNull`) and returns within a 10s liveness window while the turn continues independently; the TTY branch keeps its blocking 5m behaviour unchanged. The misleading "claude session start timed out" error is renamed to name the bootstrap turn
- fix: on the non-interactive `task work-on` branch the session id and its metrics entry are persisted to the task file before the child is spawned, so the session's own read-modify-write always reads a file that already contains the id; a spawn failure inside the liveness window triggers a re-read-based compensating clear that removes the id and that run's metrics entry while preserving any frontmatter the child wrote before dying, and a failed clear is surfaced as a warning rather than masking the spawn error
- fix: the non-interactive `goal work-on` branch now persists the session id to the goal file before the child is spawned, and a spawn failure inside the liveness window triggers a re-read-based compensating clear of the id that preserves any frontmatter the child wrote before dying (goals carry no metrics_sessions, so there is no metrics rollback)
- docs: document the work-on session lifecycle (`docs/work-on-session-lifecycle.md`) — caller-minted session id, pre-spawn persist ordering, why `stream-json` was rejected, why the TTY branch blocks, the fate of `--output-format json` on the detached branch, and the liveness window's scope — and update `scenarios/002` for the fast non-TTY return (returns within ~10s with `session_id:`, turn continues after CLI exit, `~/.claude/projects/<encoded-cwd>/<uuid>.jsonl` existence check added)

## v0.116.2

- fix: `completed` transitions no longer require the close-out fields — `TaskFrontmatter.SetStatus` / `GoalFrontmatter.SetStatus` now consult `aborted_reason` + `gate_successor` only for `aborted` (spec 037 semantics unchanged); `task complete`, `goal complete`, `task set <name> status completed`, `goal set <name> status completed`, and the `task update` checkbox sync all succeed and persist `status: completed` on a field-less task/goal, with `--reason` / `--gate-successor` still recorded when supplied (spec 039)
- fix: `completed` transitions no longer require the close-out fields — `task complete`, `goal complete`, `task set ... status completed`, `goal set ... status completed`, and the `task update` checkbox sync now succeed without `aborted_reason` / `gate_successor`; spec 037 over-applied the close-out guard to a status that is not a close-out, so this reverses the 037 breaking change for completion only. The fields remain optional on completion and are still persisted when `--reason` / `--gate-successor` are supplied; the `aborted` transition is unchanged and still requires both fields.

## v0.116.1

- fix: `metrics_interaction_count` no longer double-counts a task worked on more than once in the same Claude session — the interaction counter now deduplicates `session_id`s before summing `type:"user"` turns, so a session recorded N times in `metrics_sessions` contributes its user-turn total exactly once and the stored count for a double-worked task matches the ground truth of the single underlying session log instead of reporting double

## v0.116.0

- feat: Enforce close-out fields at the `SetStatus` chokepoints — `TaskFrontmatter.SetStatus` / `GoalFrontmatter.SetStatus` now reject a transition to `aborted` or `completed` unless the frontmatter already holds a non-empty `aborted_reason` AND `gate_successor` (or `none`), naming the missing field(s) and leaving the frontmatter unchanged on rejection; non-close-out transitions are unaffected
- fix: task complete, goal complete, and the `task update` checkbox sync no longer swallow the `SetStatus` close-out guard error — a rejected close-out returns `MutationResult{Success: false, Error: ...}` and writes nothing, so a task/goal missing `aborted_reason` and `gate_successor` can no longer be silently completed through any of the three paths
- feat: closing out a task or goal (`status: aborted` or `status: completed` via `task set`, `task complete`, `goal set`, `goal complete`, or the `task update` checkbox sync) now requires an `aborted_reason` and a `gate_successor` frontmatter field — the literal `none` when no risk gate is owned — and is rejected otherwise with an error naming the missing fields, the owned-risk categories (trigger / gate / threshold / recurring check), and the succeeding command form. `--reason <text>` and `--gate-successor <successor|none>` on the four close-out commands record both fields with the status in one step. Breaking change: existing scripts that close out without the fields now fail. Pre-existing reason-less close-outs are not backfilled.
- feat: Passive per-task time and interaction metrics — `task work-on` appends one `{session_id, started_at}` entry per run to the task's `metrics_sessions` frontmatter; `task complete` writes `metrics_completed_at` and (when worked on) `metrics_interaction_count` derived from the task's Claude session logs, archiving finished recurring cycles into `metrics_cycles` and resetting the accumulator; no new flags or operator steps

## v0.115.0

- feat: post-compact re-anchors on conventions after re-arm — emits a one-line `📌 Conventions: run /recall if you feel drifted` pointer (full doc re-read skipped; CLAUDE.md re-injects each turn), skipped when drift risk is low

## v0.114.7
- fix: sync-progress re-reads the daily note immediately before writing and merges — prevents a sibling session's concurrent write from being silently clobbered (lost entries never reach git history)

## v0.114.6

- fix: `work-on-task-assistant` daily-note tracking claim now requires `grep -n` evidence (`<file>:<line-no>: <matched line>`) instead of a prose quote. v0.114.5 added a "quote it verbatim" guard after the agent reported `Already tracked` for a task absent from the note; the same day, with that guard in place, it did it again — a fabricated quote satisfies "quote verbatim" perfectly, since a plausible nonexistent line reads identically to a real match. A line number is cheaply spot-checkable and does not survive fabrication the same way.

## v0.114.5
- `work-on-task-assistant`: the Phase 4 daily-note report may no longer claim `Already tracked` without a matching line in hand, and must quote the matched line verbatim. The phase searched the note correctly but nothing bound the report to the search result, so it could assert a task was tracked in the Must section when the note contained no reference to it at all — indistinguishable from a real match, and leaving the task absent from the day's record until a later `sync-progress` caught it. Observed 2026-08-22, where the gap went unnoticed for roughly three hours

## v0.114.4
- `task complete`: the parent-goal roll-up now accepts an in-progress checkbox (`- [/]`), not just `- [ ]`. It matched only the pending marker, so a goal entry that existed and correctly named the task was skipped whenever the task was marked in-progress — and that is precisely the state a task being completed is usually in. The result was a `checkbox not found for task ... in goal ...` warning, task completion succeeding anyway, and the goal silently left stale. Both markers now roll up to `- [x]`

## v0.114.3
- `sync-progress`: daily-note entry template now wikilinks the task name (`### [[{Task Name}]] — Done ✅`). The plain-text form it emitted before failed `session-close` Phase 7, which verifies the session's work is represented by matching `[[wikilink]]` against touched task/goal titles — so every sync-then-close pair produced a false "no entry for this session's work" flag that had to be hand-patched. Producer and consumer now agree

## v0.114.2
- Bump golangci-lint to v2.13.1 (honnef.co/go/tools v0.8.0) — fixes the Go 1.27 staticcheck `buildir` panic that fails the lint step on CI
- feat: verify-task now runs a goal-necessity forward check — for each linked goal, a task whose outcome advances none of the goal's success criteria (or whose domain the goal's `# Non-goals` explicitly exclude) is flagged in the verify report as not needed by the linked goal; goals with missing or unparseable `# Success Criteria` yield an informational line instead. Advisory only — nothing is auto-fixed.
- feat: verify-goal now runs a goal-necessity inverse check — a task linked in a goal's `# Tasks` section that advances no success criterion of the goal (and is not explicitly framed as a needed foundation task, or whose domain the goal's `# Non-goals` explicitly exclude) is flagged in the verify report as not needed to complete the goal; goals with missing or unparseable `# Success Criteria` yield an informational line instead. Advisory only — nothing is auto-fixed.

## v0.114.1

- Update Go module dependencies (bborbe/collection, errors, time, validation, math, parse, run; ginkgo; sentry-go; prometheus; protobuf)
- Bump Go toolchain to 1.27.0
- Fix Makefile format target ordering so gofmt runs after golines
- Reformat pkg/ops files for gofmt/golines compliance (no logic changes)

## v0.114.0

- feat: add `/vault-cli:post-compact` — post-compaction verification that reads the session checkpoint, verifies carry-over items against live state, re-arms watchers, and surfaces next actions (idempotent, verify + surface only, never auto-commit/push/kill)
- feat: `/vault-cli:prepare-compact` classifies open state as carryable, writes carry-over items into the checkpoint, and returns "Compact-safe — N carry-over items; run /vault-cli:post-compact after /compact" instead of hard-blocking; the hard "Not compact-safe" verdict is now reserved for a failed vault sync or checkpoint write

## v0.113.2

- fix: actually implement the `session-close` Phase 8.6 `Tags:`-line exclusion that v0.113.1's changelog already described. The v0.113.1 entry shipped without its code — the bullet was folded into an unrelated commit that touched `CHANGELOG.md` and `commands/sync-progress.md` but not `commands/session-close.md`, so the release announced a fix that was not present. This commit lands the rule itself: check #2 now skips wikilinks on a line matching `^Tags:`, so tags that intentionally have no page are no longer reported as broken links. The v0.113.1 section is left as written rather than rewritten after release.

## v0.113.1

- fix: `/vault-cli:session-close` Phase 8.6 no longer reports `Tags:`-line wikilinks as broken outbound links. Vaults routinely tag with wikilink syntax for tags that intentionally have no page, so resolving them like body links flags the vault's own convention. Observed 2026-08-20: `[[OmniFocus]]` was flagged on a generated recurring task — one of 14 unresolved tag names across that vault's 74 generated tasks — and the false flag sent the operator to edit a source template, where a one-file "fix" would have created drift against 73 siblings. Check #2 now skips wikilinks on a line matching `^Tags:`.

- fix: `/vault-cli:sync-progress` no longer hardcodes the daily-note section as `## What happened today`. Templates differ across vaults — the Personal vault uses `# What happened today` (h1) — so a `^## ` grep returned nothing and the section read as absent, silently skipping the session entry and leaving `session-close` Phase 7 to catch it. Phase 3.1 now instructs locating the heading with `grep -nE '^#+ What happened today'` at any level, and the Phase 3.5 `section` field no longer claims h2. Same defect class `session-close.md` § Phase 7 already fixed on its own side.

## v0.113.0

- feat: add `/vault-cli:prepare-compact` plugin command — a pre-`/compact` checkpoint that syncs vault progress (via the sibling `Skill: vault-cli:sync-progress`), sweeps touched goals/tasks, runs compact-safety checks (git status/log, live background processes, daemon state, containers, unanswered gates), emits a 4-field `RESUME AFTER COMPACT` block, writes a per-session `~/.claude/compact-checkpoints/<session-id>.md` resume file, and returns a `✅ Ready to compact` / `⚠️ Not compact-safe yet` verdict. Promoted from the per-machine commands directory into the plugin bundle; `allowed-tools` is now a granular per-capability list (no unscoped `Bash`), keeping the command read-and-report-only — it never auto-commits, auto-pushes, or kills anything.

## v0.112.0

- feat: `/vault-cli:work-on-goal` now behaves like `/vault-cli:work-on-task` on a miss — when the goal is not found in any source it **always creates the goal page** (via `Skill: vault-cli:create-goal`) and then proceeds with work preparation, instead of erroring with "suggest creating the goal". Mirrors `work-on-task`'s Phase 4 find-or-create: the `work-on-goal-assistant` now emits a structured `not_found:` verdict (with `Suggested goal name:` — Jira summary when the input is a Jira key) and stops; the slash command owns creation, re-invoking the assistant on success. The assistant also now finds an existing goal by its `jira:` frontmatter when given a Jira key, and can resolve Jira summaries via `mcp__atlassian__getJiraIssue` for the suggested name. `/vault-cli:work-on` already created task-or-goal on free-text not_found; this closes the goal-route gap so all three work-on commands are find-or-create.

## v0.111.5

- fix: `goal`, `theme`, `objective` and `vision` lint no longer report `MISSING_TASK_IDENTIFIER` / `INVALID_TASK_IDENTIFIER`. `task_identifier` is a task-only invariant, but the lint walker applied it to whatever collection it was pointed at, flagging 268 of 269 goals across all vaults. The page type now comes from the lint entry point — not from frontmatter, which only 178 of those 269 goals carry — and the two identifier checks run only for the task page type. `task lint` and `task validate` are unchanged.
- fix: `task complete`'s refusal message reported only the pending count, so a task blocked purely by in-progress `[/]` items failed with the literal text `incomplete subtasks: 0 pending` — a count of zero given as the reason for refusing. The guard has always refused on `pending > 0 || inProgress > 0`, but the message interpolated `pending` alone. It now reads `incomplete subtasks: N pending, M in-progress`. Misleading at exactly the moment someone is trying to close out work correctly; found alongside the missing `--force` flag (v0.111.0), first reported 2026-08-11.
- feat: `vault-cli task backfill-identifiers` assigns `task_identifier` to every task missing one in the selected vault (or all vaults), skipping tasks that already have one and reporting modified/skipped counts. Wires the existing `EnsureAllTaskIdentifiersOperation`, which had no CLI entry point.
- fix: the `MISSING_TASK_IDENTIFIER` lint message named "backfill", an operation no command exposed, so the 248 tasks across five vaults that legitimately lack `task_identifier` pointed at a remedy nobody could run. It now names `vault-cli task backfill-identifiers` verbatim.

## v0.111.4

- fix: `work-on-task-assistant` Phase 5.5's permission-mode precheck matched only command literals (`kubectl`, `make apply`, `helm install`), so it stayed silent on tasks whose subtasks describe cluster mutations in prose. Observed 2026-08-16 on the same task that motivated the v0.111.1 gating fix: every subtask on "Decommission MinIO on Hell" was an operator-run mutation — *"Remove `minio` and `minio-console` ingresses"*, *"Scale the Tenant to zero"*, *"Delete Tenant CR, StatefulSet, services, PVC"* — none containing a command string, and the session's first `kubectl delete` was denied by the auto-mode classifier. The precheck now also fires on a destructive verb applied to an infra noun. A literal matcher cannot see work not yet written as commands, which is the normal state of a task at planning time and exactly when the warning is worth giving.
- fix: `task-creator` wrote `goals:` into a new task's frontmatter but never added the task's checkbox to the goal file, leaving the link one-way. `vault-cli task complete` ticks that checkbox and warns when it is absent, so every goal-linked task emitted `checkbox not found for task <name> in goal <goal>` on completion and had to be patched by hand — and until then the goal's task list under-reported its own scope. The creator now appends `- [ ] [[<task title>]]` to each parent goal's `# Tasks` section, idempotently, and the self-audit checks for it.

## v0.111.3

- fix: `session-close` Phase 8.6's link check searched only the vault owning the file, so every legitimate cross-vault wikilink read as broken. Observed 2026-08-16: a `Personal` task linking `[[Boss Memory]]` was flagged unresolved because the search covered only `Personal` and `Trading` — the page lives in the `Boss` vault and is referenced by 20+ files across two others. Both the orphan check and the broken-outbound-link check now search every path in `VAULT_CONFIG` and treat a hit in any vault as resolved. Also fixes a shell trap in the same snippet: the paths must be read into an **array**, because the shell here is often zsh, which does not word-split an unquoted `"$paths"` string — a bare `grep ... $ALL_VAULT_PATHS` passes every path as one argument, grep fails, stderr is swallowed, and the empty result is indistinguishable from a clean one. Added a sanity check to run before trusting a negative.
- fix: `task-auditor` could report findings quoting text that does not exist in the file. It now must re-read each cited line and confirm the quote appears verbatim, dropping any finding whose quote it cannot locate. A well-formed quote with a line number is the most credible-looking form of a wrong finding, so reconstructing one from what the file "should" contain is worse than omitting it.

## v0.111.2

- fix: scenario 005's "no approval turn" assertion could not distinguish a real failure from two unrelated causes, and two walks on 2026-08-16 duly contradicted each other. A prompt between resume and invocation has three sources: the classification bug (what the scenario tests), the trust-folder gate (a precondition the walk never proved), and — new since v0.110.0/v0.111.1 — the Phase 5.5 permission-mode precheck, which now runs for *every* task. The assertion now names all three and tells the walker to identify which before recording FAIL, plus a dedicated `🔐 Permission mode:` assertion: the fixture's only command is `/vault-cli:next-task`, so Phase 5.5's own rule ("emit nothing … do not warn on read-only or docs-only tasks") means seeing it is a Phase 5.5 trigger defect to file separately, not a classification failure. Also hardened two things the contradicting walks got wrong: the trust precondition must be *proven in the environment the walk runs in* (a fresh tmux / isolated HOME / sub-agent shell does not inherit it), and `claude_session_id` is now marked necessary-but-not-sufficient — one walk reported PASS from it alone after losing the scrollback. `PLUGIN_VER` is now required in the result, since this flow's behavior moved twice in a single day.

## v0.111.1

- fix: the permission-mode precheck added in v0.110.0 never fired for ops tasks. It sat inside Phase 5, which is gated on the code-task heuristic (`fix|implement|refactor|add|bug|deploy|build`), so a task whose entire body is `kubectl delete` skipped Phase 5 wholesale and the precheck with it — every `decommission` / `renew` / `rebuild` / `migrate` task was silently excluded, which is exactly the ops work that needs the switch. Moved to its own Phase 5.5 that runs for all tasks and keys on the task's own commands. Caught by exercising v0.110.0 on "Decommission MinIO on Hell" the same day it shipped.

## v0.111.0

- feat: `task complete` gains `--force`, bypassing the incomplete-checkbox guard. `commands/complete-task.md` has advertised the flag since it was written — `argument-hint` lists `[--force]`, and the abort path tells the operator to "re-run with `--force` to complete anyway" — but only `goal complete` implemented it (`cli.go`, "Complete even if open tasks are linked to this goal"). On the task path the advice was a dead end: the run failed with `incomplete subtasks: N pending` and the only way through was editing the task file to remove the checkboxes, which is lossy — out-of-scope follow-up items have to be relabelled as prose to satisfy a gate that was never meant to be absolute. Hit twice in one session on 2026-08-16, and first reported 2026-08-11.

## v0.110.0

- feat: `work-on-task-assistant` Phase 5 now prompts the `accept edits` permission-mode switch when the extracted workflow assigns cluster/deploy mutations to the operator. Stating the operator/agent split was not enough on its own — observed 2026-08-16, the block correctly said "the **operator** runs the cluster mutations" and the session still spent ~40 minutes handing back command blocks until the owner interrupted. The split says who may run the command; the new line makes the switch that lets the agent run it in-session.

## v0.109.3

- fix: make `session-close` Phase 2 idempotent. It mandated invoking `/vault-cli:sync-progress` with no guard for having already run in the same conversation — but the command's own Integration section lists `sync-progress` as the mid-session checkpoint, so running it and then closing is the expected path, and the second invocation appends duplicate "What happened today" entries. Phase 2 now documents the skip and requires stating it in the Phase 9 output, so Phase 7's representation check still has something to verify against.
- fix: document scenario 002's real runtime. The `task work-on` step spawns a headless `claude --print` turn that produces no output for ~2-3 minutes (measured 2m49s); nothing said so, and a walk using `timeout 10` reported the resulting exit 124 as a broken `work-on`. The step now states the expected silence, the ≥300s budget, and that a short timeout is a false FAIL.

## v0.109.2

- fix: `task work-on` and `goal work-on` no longer revert frontmatter written by their own headless bootstrap session. `StartSession` blocks for the entire `claude --print` turn (~3 min measured), and since v0.109.0 that turn auto-chains `plan-task` → `execute-task` and writes `phase: execution` to the entity file. Both operations then wrote back the in-memory copy loaded *before* the session ran, silently reverting `phase` and any other field the turn changed while adding only `claude_session_id`. Both now re-read the entity from disk once the session returns and apply `claude_session_id` to that fresh copy. Also corrects the stale comment in `pkg/ops/workon.go` claiming the non-interactive turn prints the next-step signal and stops

## v0.109.1

- fix: correct `docs/releasing-vault-cli.md` § "Plugin release", which claimed `autoRelease` does **not** bump the plugin JSONs and prescribed a manual bump as the default. Driver 1 (`github-releaser-agent`) bumps all four version strings in lockstep, as the same doc's Driver 1 section and `CLAUDE.md`'s Plugin Release Checklist both already said — so the section contradicted its own page and steered operators into the version race `CLAUDE.md` warns about. Manual procedure is now labelled FALLBACK, with the precondition to confirm the releaser is actually down. Also fixed the two upstream spots repeating the stale claim (the two-surfaces table's "Bumped how" cell, and the `autoRelease` implication note, which describes Driver 2 only). Verified empirically on v0.109.0: a `commands/`-only PR released with all four strings aligned and nothing hand-bumped.

## v0.109.0

- feat: `--non-interactive` work-on commands now auto-chain plan → execute instead of stopping at the next-step signal. `work-on-task`, `work-on`, and `work-on-goal` run the same chain in both modes, under a NO-ASK contract when headless: no `AskUserQuestion` anywhere in the chain, and a gate that would ask prints the unresolved gaps and stops at `phase: planning` instead. `plan-task` and `execute-task` gained matching `--non-interactive` contracts. Reverses the "non-interactive chaining is out of scope" call from v0.98.0, which assumed headless callers always get a second interactive turn — they do not: the Vault UI Start button runs the headless turn and then hands the operator a bare `--resume` with no prompt argument (`vault_ui/api/tasks.py` `_build_resume_command`), so vault-cli's own turn-2 continuation (`pkg/ops/workon.go`) never fires on that path. Every dashboard-started task therefore stopped at the signal and needed a manual confirmation plus two manual commands.

## v0.108.0

- feat: add delegation-shaped ticks to `docs/task-writing.md`'s dishonest-tick list, so `plan-task` and `task-auditor` reject them. Handing work to an async producer (agent pipeline, watcher, autoRelease bot) is a handoff, not a landing — but "handed to the pipeline" reads like completion and ticks clean. Surfaced 2026-08-14 during the Go 1.26.6 fleet sweep: a success criterion reading "all active libs + apps on 1.26.6" was ticked on `fleet catch-up handed to the agent pipeline` and the task completed, while 83 of 84 repos were still on the old version with zero PRs opened. The operator caught it, not the gate.

## v0.107.2

- fix: align `task-creator`'s body-section order with `docs/task-writing.md`, which `task-auditor` enforces — the agent emitted a non-canonical `# Verification` section, placed `# Definition of Done` last instead of after `# Success Criteria`, wrote DoD items as plain bullets rather than `- [ ]` checkboxes, and never emitted `# Progress`. Every task it created was therefore flagged Critical by the auditor on creation and hand-fixed afterwards. Also documents `themes:`/`goals:` as YAML lists — the scalar form `themes: [[A]] [[B]]` is one string, not two links.

## v0.107.1

- fix: clear two pre-existing advisory blockers that failed `make precommit` and prevented any commit to this repo — Go 1.26.5 → 1.26.6 in `go.mod` and CI (GO-2026-5972, GO-2026-6090), and `golang.org/x/mod` v0.37.0 → v0.40.0 (CVE-2026-56864, CVE-2026-56865), which pulled `x/net`, `x/sync`, `x/text` and `x/tools` forward with it

- fix: a vault whose configured directory does not exist no longer aborts a cross-vault lookup. `ops.VaultDispatcher.FirstSuccess` continues to the next vault only when the error satisfies `errors.Is(err, storage.ErrNotFound)`, but `findFileByName` wrapped `filepath.WalkDir`'s ENOENT on a missing walk root as `"walk directory"` — so one vault configured with a `goals_dir` that was never created failed the entire search, and the error named a vault the caller never queried. Vault iteration order is randomized, so it presented as flaky rather than deterministic: measured 9 of 20 `goal get` runs failing against a config with three such vaults. `findFileByName` now reports a non-existent directory as `ErrNotFound`, which fixes goal, task, theme, objective and vision lookups in one place — tasks never surfaced it only because every configured vault happened to have a valid `tasks_dir`

## v0.107.0

- feat: `session-close` gains Phase 4.6, which checks tasks the session CAUSED rather than touched. Every prior phase asks "what did this session edit?" — Phase 4.5 scopes to touched tasks by design, so a task an external producer writes in response to a trigger (PR-review, release, build-fix) is invisible: the session that set the work in motion reports clean while the work sits open. Observed 2026-08-12, where a review task stayed `in_progress` after its PR merged and close still reported `nothing queued`. Matches non-terminal tasks in any configured vault against the session's repos/PRs, excludes anything Phase 4.5 already owns, and never auto-closes. Producer-agnostic: no hardcoded task types, vault names, or sweep-script paths, and gated behind a new `CLOSER_SWEEP` runtime detection so installs with one vault and no pipelines skip it silently

## v0.106.5

- fix: `session-close` Phase 7 now ships the concrete `T_RE` escaping snippet instead of only asserting "with regex metacharacters escaped". Task titles routinely contain parentheses (`Cleanup Email Inbox (Personal) - <date>`, `(Work)`, `(Recurrence)`); unescaped, `grep -E` reads them as a capture group and never matches the literal title, so the check false-flags even though the entry is present — the same always-flag failure class as the heading-level bug, reached differently

## v0.106.4

- fix: `session-close` Phase 7's section range no longer hardcodes the `##` heading level. The Personal vault's daily notes use `# What happened today` (h1), so the `awk` range never matched, the grep received empty input, and the check returned 0 unconditionally — flagging on every run regardless of content. Fail-safe in direction but useless in practice, since a check that always fires trains the reader to ignore it. Now matches `^#+ What happened today`

## v0.106.3

- fix: `session-close` Phase 7 now verifies THIS session's work is represented in the daily note, instead of only checking that "What happened today" is non-empty. The old test passed trivially on any day earlier sessions had written entries — observed going green while the current session's work was entirely absent. It now requires a `###` entry referencing a Phase-1-touched task or goal, falling back to the weaker test only when the session touched neither. The match covers aliased (`[[T|alias]]`), heading (`[[T#sec]]`) and path-prefixed (`[[Folder/T|alias]]`) wikilinks — all three occur in real daily notes, and a bare `[[T]]` match would false-flag on each
- fix: `session-close` Phase 4.5 now checks touched **goals** as well as touched tasks. Phase 1 already detected goals for the summary block, but nothing verified their status, so a goal left `in_progress` sailed through close while the equivalent task was flagged
- fix: `session-close` Phase 2 and `task-status` Phase 1 now name the explicit `Skill: vault-cli:sync-progress` invocation instead of describing it as "run the sync-progress logic". The prose form was read as licence to reimplement the steps by hand, which skipped the daily-note write in both commands
- fix: `task-status` Phase 1 no longer restates sync-progress's phase list — it points at `commands/sync-progress.md` as the single source of truth, since a duplicated list drifts on the first change to that command
- fix: `session-close` Phase 7's flag text no longer attributes a missing daily-note entry solely to a skipped Phase 2. Skill abort ("No vault context detected") and a legitimate nothing-to-write both produce the identical symptom, and naming only one cause sends the reader to debug the wrong thing

## v0.106.2

- fix: an invalid `--output` value now produces a clear error listing the valid options instead of silently falling back to plain output. `OutputFormat` is now a typed `string` with `Validate`, `IsJSON`, and `IsPlain` methods
- fix: `ParseRecurringInterval` now uses `github.com/bborbe/errors` with context instead of `fmt.Errorf`
- feat: add `ParseRecurringIntervalDefault` as a parsing-then-fallback helper replacing hand-rolled fallback logic in `complete.go`
- fix: `calculateNextDeferDate` now takes `context.Context` and `resolveSessionMode` uses `errors.Errorf` with context
- fix: Justify `#nosec G204` suppression in `pkg/ops/search.go` — arguments are passed via `Cmd.Args`, never through a shell, so shell metacharacters in the search query are not interpreted
- fix: Add context cancellation guard to `EnsureAllTaskIdentifiersOperation.Execute` loop so long-running backfills can be interrupted. On cancellation it returns the partial `BackfillResult` — the files in `ModifiedFiles` are already written to disk, so discarding it would hide completed work from the caller
- fix: Add context cancellation guard to `pageStorage.ListPages` loop so vault page walks can be interrupted. On cancellation it returns the pages read so far rather than `nil`
- fix: Add `log/slog` diagnostics around the external `semantic-search-mcp` subprocess call so failed searches are diagnosable. The failure path returns the wrapped error without also logging it — the caller logs, so doing both duplicated every failure
- fix: Add context cancellation guards to the `VaultDispatcher.FirstSuccess` vault loop and the goal-update loop in `Complete`, both of which do file I/O per iteration
- fix: `ParseRecurringIntervalDefault` now returns `(RecurringInterval, bool)`, so `calculateNextDeferDate` can report the fallback without parsing the interval a second time
- fix: `VaultDispatcher.FirstSuccess` error message now includes which vaults were tried

## v0.106.1

- fix: scenario 005's plugin precondition resolved the load path from the latest git tag instead of the installed plugin version. `autoRelease` tags on every merge, so the tag routinely runs ahead of what is installed while `commands/execute-task.md` is unchanged — the check failed walks that should have passed, which is the same tag-vs-installed confusion the check exists to catch. Now resolves from `claude plugin list`.

## v0.106.0

- feat: add `scenarios/005-work-on-resume-auto-invokes-subtask.md`, locking the `task work-on` resume path end-to-end. This is the one behaviour in the repo that neither unit nor integration tests can reach: the classification rule lives in `commands/execute-task.md` (a markdown command with no test harness) and only executes behind `term.IsTerminal` → `syscall.Exec` → a live Claude session. Deliberately not sandboxed — `StartSession`/`ResumeSession` pass only cwd and `os.Environ()`, so the spawned session uses the installed binary and default config regardless; a temp-vault sandbox would test nothing while appearing to. Runs against the live vault with a named throwaway fixture and documents what it mutates. Must be walked from a real TTY (a non-TTY caller skips the resume branch and exits 0 having tested nothing) and re-walked after every *plugin* bump, since `commands/` ships on a channel `vault-cli --version` does not track.

## v0.105.0

- feat: publish a Homebrew cask to `bborbe/homebrew-tap` so the CLI installs with `brew install bborbe/tap/vault-cli`. Adds `.goreleaser.yaml` and `.github/workflows/release.yml`, triggered on `release: published` rather than tag push — `autoRelease` tags every merge, so a tag-triggered build would ship a cask per merge and bypass the scenario gate. Publishing a GitHub Release (the existing manual milestone step) is now also the promotion to brew; a tag alone does not reach it.
- fix: the `gh release create` notes command in `docs/releasing-vault-cli.md` produced **empty** notes. `awk "/^## $TAG/,/^## v/"` is a range whose END pattern is evaluated on the same record the START matched, and `## vX.Y.Z` matches `^## v` itself — so it emitted only the heading, which `| head -n -1` then stripped. Replaced with a flag-based form and documented the pitfall inline. Same bug was fixed in `dark-factory` (PR #74); the doc had been copied between repos.

## v0.104.2

- fix: an unquoted Obsidian wikilink in frontmatter (`related_task: [[Some Task]]`) is no longer destroyed by a write. `[[X]]` is valid YAML flow-sequence syntax, so every vault-cli write path silently re-emitted it as the nested block sequence `- - X`, removing the link and its backlink with no error and no exit-code change. `parseToFrontmatterMap` now quotes a value that is exactly a bare wikilink before `yaml.Unmarshal` sees it, so it round-trips as `related_task: '[[Some Task]]'` — a working link — for Task, Goal, Theme, Objective, Vision, and Decision alike. Already-quoted wikilinks, quoted list forms, values that merely contain a wikilink, and block-scalar bodies are untouched; aliases (`[[X|alias]]`), heading anchors (`[[X#Section]]`), and apostrophes in titles survive intact. A wikilink carrying a trailing YAML comment is knowingly not rewritten. The rewrite loop honours context cancellation, returning the frontmatter unmodified on cancel rather than emitting a half-rewritten block

## v0.104.1

- fix: remove the `exclude cloud.google.com/go v0.26.0` directive from `go.mod`, which made `go install github.com/bborbe/vault-cli@<version>` fail with "the go.mod file for the module providing named packages contains one or more exclude directives". The directive was injected fleet-wide by an old version of the `updater` tool and never reflected a real dependency — `go mod tidy` after removal is zero-churn. Remote install now works from a clean module cache, and the repo no longer violates its own `docs/dod.md`

## v0.104.0

- feat: Add `FrontmatterMap.GetBool` — a coercing bool accessor that reads a YAML bool as-is and the case-insensitive strings `true` / `yes` / `false` / `no`, returning `false` for a missing key or an unrecognised value
- fix: `vault-cli decision ack` no longer deletes frontmatter fields it does not manage. `domain.Decision` now carries the full parsed frontmatter map and `WriteDecision` overlays only `needs_review`, `reviewed`, `reviewed_date`, `status`, `type`, and `page_type` onto it, so a Trading Decision Record keeps `selected_option`, `decision_status`, `review_date`, `related_task`, `related`, and `supersedes` — with list, integer, and boolean values keeping their YAML types
- fix: decision name lookup now honours context cancellation — the path-match, substring-match, and ambiguity-reporting loops return early instead of scanning a large vault to completion after the caller has gone away

## v0.103.0

- fix: `task work-on` now resumes into a session that continues the work-on chain interactively, instead of dropping the operator on the tail of the headless bootstrap turn — which had been told to print the next-steps signal and stop. `goal work-on` is unchanged
- feat: `/vault-cli:execute-task` now invokes the first unchecked subtask when it is a bare first-party slash-command call (e.g. ``Run `/start-day` ``) instead of printing it and waiting for an approval turn. Auto-invoke is bounded by an allowlist — shell commands, file paths, URLs, mixed prose, and multi-command lines are always printed, never run

## v0.102.7

- fix: `work-on-task-assistant` now gates on the union of the task file's `# Prerequisites` **and** the retrieved runbook's, instead of the task file's alone. The task file is a snapshot that drifts — most of all for CR-generated recurring tasks regenerated weekly from a template nobody revisits — so a prerequisite the task file omits was structurally invisible to the gate. Observed: a `Turn off sun` task named 1 prerequisite while its runbook named 3, and the omitted one (a cluster rebuild for which the host is the build machine) was the only one actually blocking; the agent's verdict would have powered off a build host mid-cycle. Extraction is deliberately structure-agnostic — runbooks have no schema and `## Prerequisites` exists in only a small minority of them, so gates are read for meaning wherever they sit (checklist blocks, pre-flight sections, inline prose). Task prerequisites resolve via `vault-cli task get`; live-system pre-checks are reported as the operator's to run, never executed by the agent; escape paths are quoted, never applied unilaterally. Adds the missing `Prerequisites` block to `<output_format>` — the agent previously had no prescribed shape for this and improvised a single-prerequisite line. Deliberate carve-out from the command-conflict rule in v0.102.6 (there the *task* wins): that rule is about which command to run, this one about whether work may start at all, and the trust runs the other way

## v0.102.6

- fix: `work-on-task-assistant` no longer ranks a retrieved runbook above the task's own `# Tasks` command when the two conflict. It must read both commands' actual source before characterising either, report what each does rather than which is "current", and recommend nothing when the two differ in blast radius. A doc reached via a supersession banner is the least trustworthy source in the chain; ranking one first led to a production shutdown being run in place of a service stop

## v0.102.5

- docs: document the daily-note task-entry contract in `docs/daily-notes.md` — a task's own entry is a checkbox line beginning with `[[<taskName>]]`, while a wikilink elsewhere on the line is a mention
- fix: `task complete`, `task defer`, and `task work-on` now act on a task's own daily-note entry — a checkbox line whose text begins with `[[<taskName>]]` — instead of any line whose text merely contains the task name. `complete` updates every own entry rather than stopping at the first, `defer` no longer deletes a chain-summary line that only mentions the task, and `work-on` now adds an entry when the note only mentions the task
- fix: `task complete`, `task defer`, and `task work-on` now recognise a daily-note entry whose wikilink is preceded by decoration — a category emoji such as `- [/] 🐟 [[Feed Worms]]`, or markdown emphasis — instead of skipping it as a mention. `complete` and `defer` were silent no-ops on those lines and `work-on` appended a duplicate entry beside the one it failed to recognise. Decoration is matched by character class, not by a list of known prefixes, and is preserved when the line is rewritten

## v0.102.4

- fix: `task lint --fix` now keeps the last occurrence when a top-level frontmatter key is defined more than once, so a duplicated `task_identifier` resolves to the value vault-cli wrote at its sorted position instead of the one prepended at line 1 by an external writer
- fix: `task list` now warns on stderr with the file's full path and the parse error when it skips an unreadable page, instead of hiding the skip behind a debug log — a corrupted task no longer vanishes from a listing that reports success
- fix: the `skipping unreadable page` warning now logs the root cause instead of the fully-wrapped error, shrinking the diagnostic from a ~2 KB single-line stack dump to a readable two-line message

## v0.102.3

- fix: session-close Phase 5 no longer flags background processes from sibling sessions — candidates come from this conversation's `run_in_background` / `Monitor` calls, not a machine-wide `ps aux` scan; each session cleans up only its own daemons

## v0.102.2

- fix(agent): `work-on-goal-assistant`'s batch status call now passes the goal in wikilink form (`--goal "[[Name]]"`). `task list --goal` matches the task's `goals:` frontmatter verbatim, so the bare name shipped in v0.102.1 returned `null` for every real goal — silently, since `null` is not an error. Correctness was preserved by the per-task fallback, but the batch path never fired, so the "one call instead of N reads" claim in v0.102.1 did not hold. Also documents the asymmetry with `goal set`, which takes the bare name, and tells the agent to treat `null` on a goal that lists task refs as a failed call rather than an empty goal.

## v0.102.1

- fix(agent): `work-on-task-assistant` and `work-on-goal-assistant` now resolve task status through the CLI instead of reading it out of frontmatter. Both already used the CLI for writes; only reads bypassed it. `work-on-task-assistant` had no `# Prerequisites` handling at all, so the check was improvised per-run and reported an already-`completed` blocking task as `in_progress`. `work-on-goal-assistant` free-read `status` / `defer_date` / `priority` for every child task, silently feeding the grouping, the `X/Y completed` count, and the task recommendation — it now fetches all of them in one `task list --goal ... --all --output json` call, which is also cheaper than N file reads. Unresolvable tasks render as `unverified` rather than guessed.

## v0.102.0

- feat(command): `session-close` now specs a verbatim closer panel for its Phase 9 verdicts. It is the terminal lifecycle command but defined no closer, so the trailing "name a concrete next action" convention got improvised — reliably producing a next-task recommendation, which the one-task-per-session contract forbids. Mirrors the fix already present in `sync-progress.md` Phase 6.

## v0.101.3

- fix: `task complete` in a multi-vault config now surfaces the real precondition error (e.g. `incomplete subtasks: N pending`) instead of masking it as `not found in any vault`; not-found is now a typed `storage.ErrNotFound` sentinel and the dispatcher short-circuits non-not-found errors.

## v0.101.2

- fix(command): `plan-goal` and `execute-goal` now treat only the **leading** `[[...]]` of each `# Tasks` list item as the task — wikilinks in a task item's trailing description (cross-references to a guide, Success Criterion, or another goal) are no longer mis-read as phantom missing tasks. Found by dogfooding against a real goal whose Task 4 line references `[[Task Lifecycle Guide]]` in prose

- Bump `golang.org/x/text` to v0.39.0 (CVE-2026-56852)

## v0.101.0

- feat(command): add `/vault-cli:plan-goal` slash command — goal-side planning gate mirroring `plan-task`; validates the required decision sections (`# Success Criteria` / `# Definition of Done` / `# Non-goals`) and that every `# Tasks` wikilink resolves to an existing task file (skipping inline-code spans), runs `goal-auditor`, leaves the goal at `phase: planning`, and hands off to `execute-goal` (never flips phase itself)
- feat(command): add `/vault-cli:execute-goal` slash command — goal-side execution gate + task-drain driver mirroring `execute-task`; re-runs plan-goal's hard checks, flips `phase: planning → execution` on a clean plan, then recommends the next open task (first `# Tasks` wikilink whose task file is not `completed`/`aborted`) one at a time until the goal drains, then points to `verify-goal` → `complete-goal`. Recommends only — never runs the task

## v0.100.0

- feat(domain): add `GoalPhase` string-enum type with four canonical values (`todo`/`planning`/`execution`/`done`), mirroring `TaskPhase` but with no aliases — foundation for goal phase validation in a later prompt
- feat(goal): goals carry a validated `phase` frontmatter field (`todo` / `planning` / `execution` / `done`); set via `goal set <name> phase <value>`, surfaced by `goal show` (plain + `--output json`). Legacy goals without a phase are untouched; non-canonical values are rejected on write. Mirrors the task-phase shape without touching the task-phase type.

## v0.99.2

- docs(help): document XDG config path (~/.config/vault-cli/config.yaml, legacy fallback ~/.vault-cli/config.yaml) in vault-cli --help output and README

## v0.99.1

- docs(task-writing): require a human browser end-to-end test for front-end/UI features before their success criteria are met — backend/API round-trips (`curl`), static JS assertions, and code review do NOT satisfy UI verification (they never exercise rendering or interaction). Adds matching dishonest-tick phrases so `task-auditor` / `plan-task` / `execute-task` flag UI tasks that claim "verified" on backend/static evidence alone.

## v0.99.0

- add(goal): `vault-cli goal work-on <goal-name>` marks a goal `in_progress`, applies the assignee-ownership rule, and starts/resumes a Claude session recorded in `claude_session_id` (mirrors `task work-on`, minus daily-note and phase steps)

## v0.98.0

- feat(ops): add `GoalWorkOnOperation` in `pkg/ops` — marks a goal `in_progress`, applies the assignee-ownership matrix, and starts or resumes a Claude session; mirrors `WorkOnOperation` minus daily-note updates and phase advancement
- add(goal): goals carry a `claude_session_id` frontmatter field and vaults accept a `work_on_goal_command` (default `/vault-cli:work-on-goal`)
- change(workon): `/vault-cli:work-on-task`, `/vault-cli:work-on`, and `/vault-cli:work-on-goal` now auto-chain into planning → execution in interactive mode instead of only printing the next-step signal. After orienting, they run `plan-task` and — when the plan is good (`✅ Plan ready`, or `✅ Task sharpened` for a task already past planning) — `execute-task`, landing the task in `phase: execution` (or re-surfacing the work block if already there) with its first subtask shown. The planning gate stays enforced: if `plan-task` finds real gaps the chain stops at `planning` (never force-executes an unready plan). Non-interactive / headless invocations keep the signal-only behavior (no chaining, since `plan-task` / `execute-task` may call `AskUserQuestion`)

## v0.97.0

- change(workon): `/vault-cli:work-on-task` and `/vault-cli:work-on` now always create the local task file on `not_found` instead of prompting first. `work-on-task` creates a task unconditionally (Jira tickets with no matching Obsidian file included); `work-on` free text asks only task-vs-goal with no "don't create" escape, and Jira IDs go straight to task. Non-interactive mode still creates nothing. Softened the "consent gate" wording in `work-on-task-assistant` accordingly (agent behavior unchanged — it still emits the `not_found:` verdict and never creates)

## v0.96.7

- bump bborbe/collection, errors, time, validation deps
- bump indirect bborbe/math, bborbe/parse deps

## v0.96.6

- bump go toolchain to 1.26.5
- update bborbe/collection, errors, time, validation, math, parse, run deps
- update ginkgo, gomega, golang.org/x/term, golang.org/x/sys deps
- exclude cloud.google.com/go v0.26.0 in go.mod

## v0.96.5

- change(lifecycle): decouple the `planning → execution` flip so each lifecycle command has one job — `plan-task` now validates and hands off without flipping phase; `execute-task` is the sole command that flips `planning → execution`; `work-on`, `work-on-task`, and `work-on-goal` stop auto-chaining `plan-task`/`execute-task` and instead print an explicit plan → execute → complete next-step signal. Fixes `execute-task` running as a silent no-op in the auto-chain. Updated `docs/task-writing.md` phase table and `README.md` accordingly

## v0.96.4

- build: add `scripts/check-changelog.sh` (wired into `make check` → `precommit`) that fails the build when a `##` section is placed above the CHANGELOG preamble — guards against the malformed-CHANGELOG class of error a changelog edit can otherwise introduce undetected

## v0.96.3

- docs(dod): specify `## Unreleased` placement in the Definition of Done — must sit below the preamble and above the newest version section, never above the preamble (prevents the malformed-CHANGELOG class of error a dark-factory prompt can otherwise introduce)

## v0.96.2

- fix(workon): append `--non-interactive` to the headless `claude --print` bootstrap prompt in `handleClaudeSession` to prevent the 5-minute hang when `work-on` command needs input that cannot be answered headlessly

## v0.96.1

- refactor(plugin): rename orchestration-mode flag `--tool` → `--non-interactive` and internal label `MODE=tool` → `MODE=non_interactive` across create-task, create-goal, complete-task, complete-goal, defer-task, defer-goal commands and task-creator, goal-creator, goal-manager-agent agents; the command/agent instructions still accept `--tool` as a deprecated alias for one release. These flags are Claude Code slash-command arguments interpreted by the agent instructions — not vault-cli binary flags.
- feat(plugin): `/vault-cli:work-on-task` accepts `--non-interactive` — still orients the task (assistant sets status, tracks the daily note, discovers guides) but skips the create-task prompt (Phase 4) and the plan-task/execute-task sharpening chain (Phase 5), so headless callers (e.g. `vault-cli work-on`'s `claude --print` bootstrap) orient and stop instead of hanging on `AskUserQuestion`

## v0.96.0

- feat: Config loading follows XDG Base Directory spec — new FindConfigDir prefers ~/.config/vault-cli/ over legacy ~/.vault-cli/ with no forced migration

## v0.95.0

- feat(domain): add `ResolveResult` domain type for name-resolution probe outcomes, serializing to `{"type":"task|goal|","name":"...","found":true|false}` JSON contract
- feat(ops): add `ResolveOperation` in `pkg/ops/resolve.go` — probes task storage first, then goal storage, returning `ResolveResult` with task-first priority; miss returns `found:false` with no error
- feat(cli): add `vault-cli resolve <name>` top-level command — resolves a name to its entity type (task or goal) using `ResolveOperation`, JSON-only output via `--output json`, plain mode silent no-op; supports `--vault` flag and multi-vault first-success dispatch
- feat(plugin): add `/vault-cli:work-on` slash command — auto-detects task vs goal from argument (Jira-ID regex, `vault-cli resolve` probe), dispatches to correct assistant; not_found flow offers create-task or create-goal

## v0.94.0

- feat(session-close): add **Phase 8.7 — detect self-improve-worthy signals**, the friction-scoring sibling of Phase 8's reflect detection. Scores general behavior corrections, repeated instructions, misfired commands/agents, documented-rule violations, and manual multi-step workflows with no command; at score ≥ 3 surfaces a suggest-only `/coding:self-improve` nudge in Phase 9 (mode 2 + outstanding list). Never auto-runs — mirrors the reflect contract. Reflect captures durable knowledge; self-improve captures tooling friction.

## v0.93.0

- feat(work-on-goal): `work-on-goal-assistant` now promotes a goal's `status` to `in_progress` when work starts (via `vault-cli goal set`), mirroring `work-on-task-assistant`. Runs in Phase 1 before guide search; skips already-`in_progress` goals and never auto-reopens terminal (`completed` / `aborted`) goals.

## v0.92.1

- fix: use `stderrors.New` instead of `errors.New(context.Background(), ...)` for `ErrStarterUnavailable` sentinel in `pkg/ops/errors.go`
- fix: replace `fmt.Errorf("%w: ...", validation.Error, ...)` with `errors.Wrapf(ctx, validation.Error, ...)` in `GoalStatus.Validate`, `ThemeStatus.Validate`, `VisionStatus.Validate`, `ObjectiveStatus.Validate`, and `TaskStatus.Validate` — enables proper stack-trace wrapping via `github.com/bborbe/errors`
- refactor: extract `expandVaultPaths` helper in `pkg/config/config.go` to deduplicate tilde expansion and template path resolution between `GetVault` and `GetAllVaults`
- refactor: introduce `domain.Page` type to eliminate type contract violation where `PageStorage.ListPages` returned `[]*domain.Task` for all entity types; `ListPages` now returns `[]*domain.Page` and `ops/list.go` uses it directly
- refactor: move all `regexp.MustCompile` calls in `lint.go` to package-level `var` declarations — eliminates per-call regex recompilation when linting many files
- refactor: thread `goalsDir` through the lint pipeline (`Execute` → `lintFile` → `collectLintIssues` → `detectOrphanGoals`) instead of hardcoding `filepath.Join(vaultPath, "Goals")`; `LintOperation.Execute` now accepts a `goalsDir` parameter
- refactor(cli): extract `runMutation` helper in `pkg/cli/cli.go` to deduplicate vault-iteration + dispatcher boilerplate across complete/defer/update mutation commands — eliminates ~100 lines of duplicated `//nolint:dupl` code

## v0.92.0

- feat(work-on-task): Phase 5's past-planning branch (`phase: ai_review` / `human_review` / `done`) now points the operator at the close-out pair (`/vault-cli:sync-progress` then `/vault-cli:session-close`) instead of just printing "no kickoff needed". Surfaces the lifecycle's natural next step when work-on-task is invoked on a task whose work is already done.

## v0.91.2

- refactor(checkbox): DRY out duplicated checkbox parser regex — promote `checkboxRegex` in `pkg/storage` to exported `CheckboxRegex`, add sibling `CheckboxCompleteRegex` and `CheckboxUncompleteRegex` for the force-complete / force-uncomplete rewriters, and replace seven inline `regexp.MustCompile` call sites across `pkg/ops/{update,complete,defer,workon}.go` with references to the shared vars. No behavior change; lint.go's intentionally-broader `[ xX]` regex shape is left untouched.

## v0.91.1

- fix(checkbox): accept `*` as Markdown list marker alongside `-` in checkbox regex across storage and ops packages — vault files using `* [ ]`, `* [/]`, and `* [x]` are now correctly parsed and rewritten by goal-completion, task-completion, task-update, task-work-on, and task-defer operations

## v0.91.0

- feat(work-on-task): add Phase 5 auto-sharpen + auto-gate chain — after the assistant returns `Ready to work on this task.`, automatically invoke `Skill: vault-cli:plan-task` (sharpen), then read the resulting phase: if `execution`, invoke `Skill: vault-cli:execute-task` to print the kickoff (`🎯 Start with: …` + `📋 When done, verify: …`); if `planning`, stop with a nudge to re-run plan-task when the owner has answers; if past planning (`ai_review` / `human_review` / `done`), skip kickoff. End state after `/work-on-task` is always either `phase: planning` (gaps remain) or `phase: execution` (kickoff printed). Removes the operator step of manually chaining the three commands on routine recurring tasks whose plan is already clean.

## v0.90.0

- feat(goal): align `AvailableGoalStatuses` with task statuses — `next, in_progress, backlog, hold, aborted` accepted alongside legacy `active, completed, on_hold` (kept as backward-compat aliases). `goal set status in_progress` etc. now succeed; existing vault files using either set continue to validate. Unblocks task-orchestrator drag-and-drop on the Goals view (bborbe/task-orchestrator#19).

## v0.89.0

- feat(launch-goal): add new `/vault-cli:launch-goal` interview-driven goal framing command — discovery → fan-out exploration (5 parallel semantic searches + duplicate-check gate) → 3-lens framing (parallel subagents → top-3 candidates) → sharpen → draft-to-disk with `status: draft` + Obsidian link → parallel verify (Adversarial Laziness Test + outcome traceability + hedge-word grep) → audit fan-out (goal-auditor + graph-auditor + late dup-check) → status flip on PASS. Resolves the "create-goal jumps straight to writing" failure mode by forcing an outcome-sentence confirmation gate before file creation. Mirrors `/launch-agent` shape; positions as the rigorous front door beside `create-goal`'s template fast-path
- docs(goal-writing): add § "Tooling-Category Exception" extending Title sniff test — artifact-shaped titles ("Multi-Provider Claude Code Proxy", "Goal-Writing Assistant") accepted for goals where the artifact IS the deliverable; rule: don't bounce tool-existence framings back to outcome-only
- docs(goal-writing): add § "Tasks as Business-Value Milestones" — tasks are shippable outcomes, not WBS slices; explicit decomposition hierarchy (Goal → linked Tasks (wikilinks, separate files) → inline Subtasks (checkboxes in task file)); MUST render as `[[Wikilinks]]`, NOT bold text; 1-8 is soft cap NOT floor; foundation/skeleton work allowed when explicitly framed
- docs(goal-writing): add § "Evidence Shape per Success Criterion" — borrowed from `dark-factory/docs/rules/spec-writing.md`; every SC declares observable evidence (exit code / log line / file content / state transition / metric delta / negative evidence / file artifact); kills "tests pass" / "it works" vagueness
- docs(goal-writing): add § "Adversarial Laziness Test" — borrowed from `dark-factory/docs/rules/spec-writing.md`; read SCs assuming laziest possible implementation; if `[x]` everywhere tomorrow would feel "done" without doing the work, SCs are under-specified
- docs(goal-writing): add § "Anti-pattern: soak-time DoD on personal-laptop tools" under Definition of Done — operator IS the runtime monitor for laptop tools; prefer exercise-now verification ("all paths reached in one session") over time-based bake ("runs N days without incident"); soak-time reserved for prod services with silent-degradation risk; updates Tasks-section bullet in Required sections to mandate `[[Wikilink]]` format
- docs(task-writing): add § "Subtask Hierarchy" under Task Structure — Goal → linked Tasks (wikilink files) → inline Subtasks (checkboxes inside task file); subtasks are atomic work units with no independent identity, no separate files; decision rule: shippable milestone → N tasks, sequential steps within one milestone → N inline subtasks; never recreate file-link hierarchy below task level
- feat(goal-creator): step 9 `# Tasks` body composition now requires `[[Wikilink]]` format when tasks supplied at creation time (NOT bold text + description); step 12 audit checks expanded to grep for bold-text task entries and flag soak-time DoD anti-pattern phrases
- feat(goal-auditor): item 8 "Tasks Quality" extended with WARN flags for (a) bold-text tasks instead of `[[Wikilinks]]` (disables Obsidian auto-create-on-click), (b) WBS-shaped task titles (≥3 tasks starting with `Implement`/`Define`/`Add <noun>`/`Refactor`/`Migrate`/`Wire`/`Configure`); count guidance updated to "1-8 soft cap, NOT a floor" — don't flag 1-3 tasks as under-count. Item 12 "Definition of Done Quality" extended with WARN flag for soak-time DoD phrases (`runs for N hours/days`, `one real working day's worth`, `no regressions for a week`) on tooling-category goals; don't flag on production-service goals where soak-time is appropriate

## v0.88.0

- feat(auditors): goal-auditor + task-auditor flag missing/empty `# Definition of Done` section as MAJOR; severity matrix uses `DOD_REQUIRED_AS_OF=2026-06-26` constant with grandfathering (pages `created` before cutoff → WARN, not MAJOR); task-auditor adds dev → prod ladder check for multi-environment shipping-class artifacts (detection requires explicit `dev` + `prod` co-occurrence, not container keywords); 4 new dishonest-tick phrases added to anti-pattern list (`tested on dev only`, `ci passed = tested`, `auto-release tagged ≠ shipped`, `deferred to follow-up goal`)
- docs(task-writing): add `# Definition of Done` as required section for shipping-class tasks + tasks with aspirational SCs (peer to Success Criteria); split Shipping Checklist's end-to-end verification into explicit `Tested on dev` + `Tested on prod` ladder for multi-environment artifacts; references `[[Closure Patterns]]` for per-artifact copy-paste blocks
- docs(goal-writing): add `# Definition of Done` as required section (peer to Success Criteria); new subsection explains two-sided framing (what we want vs how we verify); references `[[Goal Closure Checklist]]` + `[[Closure Patterns]]`; migration note accepts existing 'DoD under SC' pattern as WARN-grandfathered
- docs(task-writing): sharpen `hold` status — reserve for weeks-long blocks (external dependency, unresolved upstream); short waits (hours/days for doc, callback, review) stay `in_progress` with `[/]` subtask. Prevents premature `hold` hiding active work from rotations

## v0.87.0

- feat: Pass `-n "<task-name>"` to `claude` when `task work-on --mode headless` mints a session, so the session's custom-title and agent-name carry the task title from turn 1 (inherited by all later resumes)

## v0.86.0

- feat(work-on-task-assistant): extend Phase 7.5 readiness nudge with phase-aware decision table — covers terminal statuses (`completed`/`aborted` → `/vault-cli:sync-progress` + `/vault-cli:session-close`), review phases (`ai_review`/`human_review` → 🔵 review-feedback nudge with `/vault-cli:execute-task` re-run path), and `phase: done` (→ `/vault-cli:complete-task`). First-match-wins ordering; STATUS short-circuits PHASE which short-circuits SC checks. Adds `SC_HAS_CHECKBOXES` flag to disambiguate "all ticked" vs "section has no checkboxes at all" — the latter now correctly emits a planning nudge instead of a misleading complete-task nudge. Output format updated with all variants spelled out (no `<reason>` placeholder collapse). Success-criteria #9 now lists 🔵 alongside ✅/⚠.

## v0.85.1

- chore(deps): bump ginkgo v2.29.0→v2.31.0, gomega v1.41.0→v1.42.0, golang.org/x/term v0.43.0→v0.44.0, sentry-go v0.46.2→v0.47.0, bborbe/math, parse, run, and assorted x/* transitive deps
- chore(go.mod): drop obsolete `exclude (cloud.google.com/go v0.26.0)` directive

## v0.85.0

- docs(goal-writing): add `## Summary (First Sentence)` section with outcome-vs-mechanism sniff test and 3-example table (parallel to the existing Title section); cross-reference from `## Goal Structure` and `## Scope Check`; new Preflight Checklist item; closing-sentence logic now reads forward ("if title also fails, the goal is activity-shaped — split before rewriting either")
- feat(goal-auditor): expand Section 5 "Summary Quality (First Sentence)" with outcome-vs-mechanism check + mechanism-leak anti-patterns + escalation rule; add 9th Goal Scope Fit smell (mechanism-shaped summary) with explicit escalation when combined with a title that also fails the sniff test; add matching positive-signal bullet; normalize mechanism-leak separator to `/` across all examples
- feat(goal-creator): step 9 body composition now requires outcome-shaped first sentence (rephrase mechanism-phrased input BEFORE writing — applies in both interactive and tool mode, do not rely on step 12 audit which is interactive-only); step 12 audit checks expanded to ban verb-first openings ("Build X" / "Refactor Y" / "Set up Z" / "Migrate Y") in both title and summary
- chore(commands): add `allowed-tools: [Task]` to `audit-goal.md` and `verify-goal.md` frontmatter (pure delegation commands; satisfies agent-cmd MUST rule)

## v0.84.0

- feat(work-on-task-assistant): green Readiness now recommends the next gate — `✅ Readiness: looks execution-ready. Run /vault-cli:execute-task to start.` (was just the bare green checkmark, no breadcrumb). Closes the gap where operators had to remember the next command after a clean readiness pass. Warning branch unchanged — still points to `/vault-cli:plan-task`.

## v0.83.1

- docs: sync `## Integration` section across `/vault-cli:work-on-task`, `/vault-cli:plan-task`, `/vault-cli:execute-task` to one canonical 8-step Task lifecycle. Plugs the missing-commands gap in `plan-task` (was missing `work-on-task` + `execute-task` entries). Adds explicit step 5 "Start work" with the three in-execution helpers (`update-task` / `task-status` / `next-steps`), plus `complete-task` (step 7) and `session-close` (step 8) as the proper end-of-flow bookends. All three command pages now show the same numbered list — only the bolded "this command" marker differs.
- docs: README "Where this fits" pipeline updated to match the canonical 8-step lifecycle — adds the in-execution helper trio and `session-close` to the previously 6-step arrow chain.
- docs(execute-task): drop `name:` frontmatter for sibling-command consistency. Zero sibling commands in `commands/` use a `name:` field — filename is the de-facto command identifier; slash invocation prefix comes from the marketplace context.
- docs: surface `/vault-cli:execute-task` in README command table + spelled out the full phase-gated lifecycle in usage examples.

## v0.83.0

- feat: new `/vault-cli:execute-task` slash command — the **hard gate** between planning and execution. Resolves the task via the 4-priority detection chain (explicit arg → recent `/create-task` or `/plan-task` output → most-recent `[[wikilink]]` task subject → daily-note's first `[/]` → MRU file in `<tasks_dir>/`). Promotes `status: next/backlog/hold → in_progress` as a resume signal *before* running the gate (silent state mutation operators should be aware of). Then re-runs `/vault-cli:plan-task`'s 4 hard non-negotiables (Success Criteria defined, subtasks reach goal, e2e verify subtask [shipping-class tasks only — PR/release/deploy/plugin/agent/library publish; skipped for pure research / decision / doc-only], subtask-goal alignment); on pass, flips `phase: planning → execution` and prints first unchecked `# Tasks` subtask + `# Definition of Done` reminder (or `✅ All subtasks complete — run /vault-cli:complete-task` if zero unchecked). Refuses on `phase: todo` / empty (planning non-skippable), `phase: done`, `status: completed/aborted` (closed tasks need explicit reopen), or any hard check failure (points to `/vault-cli:plan-task`). Idempotent on `phase: execution` / `ai_review` / `human_review` — re-prints work block + DoD without mutation. Closes the lifecycle's last operational gap: every transition (`create → plan → execute → complete`) now has an enforced command. Stronger sibling of `/vault-cli:work-on-task`'s informational readiness nudge.

## v0.82.0

- feat: `work-on-task-assistant` emits a one-line readiness nudge for Obsidian tasks (`✅ looks execution-ready` / `⚠ phase=planning / no Success Criteria / ... — run /vault-cli:plan-task first`). Shallow file-level check only — substance still belongs to `/vault-cli:plan-task`. Preserves work-on-task's content-agnostic core (no questions, no edits, no blocking) while closing the gap where a user starts work on a half-baked task without being nudged toward the planning gate.

## v0.81.0

- feat: Date fields on Task / Goal / Objective / Theme frontmatter now flow as typed `*libtime.DateOrDateTime` end-to-end — setters store the typed value (no pre-stringification), `FrontmatterMap.GetTime` handles `time.Time` / `libtime.DateOrDateTime` / `string` shapes, JSON projection uses the type's own `String()` / `MarshalJSON`. Both `formatDateOrDateTime` helpers removed (`pkg/domain/task_frontmatter.go` + `pkg/ops/frontmatter.go`); the type itself is now the single source of truth for on-disk + on-wire format. Closes the silent-divergence risk between two independently-maintained format helpers.
- feat: **On-disk format change** for `completed_date` / `last_completed_date` (any field set via `time.Now()`). Previously emitted as RFC3339 (second precision); now emitted as RFC3339Nano (nanosecond precision) because `DateOrDateTime.String()` preserves the sub-second component. Date-only fields (`defer_date`, `planned_date`, `due_date`, `start_date`, `target_date`) are unchanged — still `YYYY-MM-DD`. Existing vault files re-write with longer precision on next mutation; expect one-time format-only diffs across vault repos. All parsers (vault-cli `ParseTime`, Obsidian YAML, `bborbe/time`) accept both formats — no functional break.
- v0.80.0 byte-identical regression baseline checked in at `pkg/ops/testdata/v0.80.0-baseline/` (scenarios 002/003/004 + task list/show JSON) — future date-format drift gets caught immediately.

## v0.80.0

- feat: Add `## Title & Filename` section to `docs/task-writing.md` codifying the **problem-vs-solution** title principle. Problem-framed titles (e.g. "Concurrent writes to legacy tasks cause merge conflicts") persist across plan-execute-review; solution-framed titles ("Make X deterministic") lock in a chosen approach and silently drift when the design pivots. Includes a 5-row before/after table, explicit carve-outs for routine ops / mandated solutions / action-IS-deliverable cases, and a "rename-on-pivot" sniff test. Scope Check and Preflight Checklist updated to match.
- feat: Add `## Title & Filename` section to `docs/goal-writing.md` codifying the **outcome-vs-mechanism** title principle (the goal-level form of the same idea — mechanism describes what you build; outcome describes what you get when done). Includes the 4-row sniff-test table and a "big collection goal" anti-pattern callout. Scope Check updated to match.
- feat: Add `docs/theme-writing.md`, `docs/objective-writing.md`, `docs/vision-writing.md` — the previously-missing three of the five Vision→Theme→Objective→Goal→Task writing guides. Each is the generic contract for the page type, including a Title & Filename section appropriate to its scope (themes: present-tense direction, "5-year sniff test"; objectives: outcome at horizon-end with explicit time horizon, "verifiable yes/no on end-date sniff test"; visions: `Be …` / `Help …` identity statement, "still describes who you want to become after life changes" sniff test). Each guide ends with a `Vault-Specific Examples` pointer to the per-vault extension page (matching the convention already used in task-writing.md and goal-writing.md).
- fix: `agents/task-auditor.md` title-rule alignment. Replaces blanket "action-verb-led title" smell with the new problem-vs-solution rule: problem-framed titles AND action-verb titles for true deliverables both pass; only vague-noun and abstract-capability titles fail. Prevents the agent from flagging the new problem-framed titles as regressions immediately after this release.

## v0.79.0

- feat: Add `INVALID_TASK_IDENTIFIER` lint check in `pkg/ops/lint.go` — surfaces when `task_identifier` is present but does not parse as a UUID (catches the literal `<uuid>` placeholder from `90 Templates/Task Template.md`, typos, and truncated values). Closes the gap that let template placeholders ship as real values — `MISSING_TASK_IDENTIFIER` only fires on empty/absent values, so a forgotten `<uuid>` placeholder would otherwise pass lint and then get backfilled to a random UUID by the `WriteTask` fallback on the next write, reintroducing the concurrent-write merge-conflict race on legacy tasks. Non-fixable on purpose: operator must replace with a fresh UUIDv4 (auto-fix would itself become a hidden UUID creation site, defeating the rule's purpose).

## v0.78.1

- fix: `vault-cli task work-on` no longer silently overrides a teammate's `assignee` on the task. New blank/equal/different matrix: blank → set to current user; already equals current user → no-op (file not dirtied); different non-blank user → preserved, warning emitted in `MutationResult.Warnings`. CLI surfaces the warning with a `⚠️` line; JSON output exposes it via the existing `Warnings` field — no struct change. Status mutation still proceeds independently. Documented in `README.md` and `docs/task-writing.md`. Implementation: `pkg/ops/workon.go` Execute matrix + 3 new Ginkgo contexts in `pkg/ops/workon_test.go`. Closes the root cause of the assignee-drift gap (was: `task.SetAssignee` called unconditionally).

## v0.78.0

- feat: Add `STATUS_DATE_MISMATCH` lint check in `pkg/ops/lint.go` — surfaces when `status: next` or `status: backlog` coexists with any of `planned_date`, `defer_date`, or `due_date` (calendar dates are commitments; only `in_progress` and terminal statuses are compatible with a date on an unstarted task). Detector powers both `vault-cli task lint` and `vault-cli task validate` through shared `collectLintIssues`. `lint --fix` auto-promotes `next`/`backlog` to `in_progress` and leaves the date field byte-identical.
- feat: `vault-cli task defer` on a `next` or `backlog` task now also writes `status: in_progress` in the same file write — closing the create-side leak at write-time. Auto-promote is gated to `next` and `backlog` only; `in_progress`, `completed`, `aborted`, and `hold` are left untouched. `defer` on an already-`in_progress` task is idempotent (status line is not re-written — only `defer_date` is set). Existing defer semantics (past-date validation, planned_date clearing when before target, daily-note updates) continue to work unchanged.
- feat: Enforce calendar-as-commitment rule on task status — tasks with any of `planned_date`, `defer_date`, or `due_date` must have `status: in_progress` (or terminal). Enforced at file creation (`task-creator` agent emits `in_progress` when a date field is set), at date assignment (`task defer` auto-promotes `next`/`backlog` to `in_progress` in the same write), and at audit (`task lint` reports `STATUS_DATE_MISMATCH`; `task lint --fix` promotes status, never strips the date). Lint and validate share a single detector.

## v0.77.0

- feat: `/vault-cli:sync-progress` (new Phase 6) and `/vault-cli:complete-task` (MODE=interactive step 2e) now emit a `⚪ DONE` state-closer panel recommending `/vault-cli:session-close` after a task is completed in the session. Prevents the prior drift where Claude invented a closer pointing at `/vault-cli:next-task` — wrong for the one-task-per-session orchestrator workflow (queued daily-note items get fresh Claude sessions via the orchestrator, never appended to the current one). `complete-task` MODE=tool path is explicitly guarded — JSON output stays clean. PR-only / progress-only sync paths skip the closer.
- feat: `/vault-cli:session-close` (new Phase 4.5) now scans the session's touched vault tasks; any task still `status: in_progress` surfaces as outstanding before close with concrete next-actions (`/vault-cli:complete-task`, `/vault-cli:defer-task`, or status hold/aborted). Scoped to TOUCHED tasks only — untouched `[/]` items on the daily note belong to other sessions / the orchestrator and are intentionally NOT flagged. Closes the loop opposite to the closer change: complete-task / sync-progress tell you to close the session; session-close refuses to call it clean if the anchor task isn't actually done.
- refactor: `/vault-cli:complete-task` MODE=interactive no longer uses AskUserQuestion when task has incomplete items — replaced with abort-with-`--force`-hint message. Reduces friction on the common path (just complete) while keeping the safety gate for partial completions explicit.
- feat: `/vault-cli:complete-task` adds `--force` flag — bypasses the incomplete-items gate. MODE=tool is unchanged (always sets `phase: human_review` on incomplete, never completes).
- fix: `/vault-cli:session-close` Phase 4.5 now surfaces `vault-cli task get` failures as outstanding instead of silently skipping. Each unverified task gets its own outstanding line citing exit code + stderr first line. A failed status lookup means the anchor-task safety gate is unverified — exactly the failure mode this phase guards against. Bot PR-reviewer finding (MAJOR) from PR #18.

## v0.76.0

- fix(task-auditor): relax over-strict gates that gave shipping-class tasks 5/10 verdicts while they shipped clean. Four targeted relaxations: (1) `goals:` field is RECOMMENDED, not REQUIRED — `themes:` link is acceptable for operational/infra/follow-up tasks with no clean parent goal; only flag MAJOR when both absent. (2) Success Criteria count is GUIDANCE not a cap — 2-4 typical for focused tasks, 5-8 normal for shipping checklists (PR / merge / release / deploy / verify per env); `(optional)` markers allowed for conditional items. (3) Definition of Done is required only when SC items are aspirational ("Code is clean"); when each SC already encodes its own verification command + expected result, a blanket DoD sentence is acceptable — not MAJOR. (4) Shipping-class "release fired" subtask has an auto-release carve-out: when the repo auto-releases on merge (CI workflow, dark-factory `autoRelease: true`, conventional-commits action) and the tag is cited as evidence in `# Results` / `# Pull Requests` / merge subtask body, a separate "verify tag exists" subtask is bookkeeping and missing it is MINOR not MAJOR. Mirrored in `docs/task-writing.md` (canonical contract).

## v0.75.0

- feat: Add `/vault-cli:session-close` slash command — end-of-session safety check ported from `~/.claude/commands/session-close.md`. Verifies progress is synced, git state is clean, no orphan worktrees, no in-flight dark-factory work, and surfaces reflect/runbook/link-hygiene signals. Inline command (analyzes parent conversation; sub-agent cannot see it). All vault-specific paths driven by `vault-cli config` — `tasks_dir`, `goals_dir`, `daily_dir`, `knowledge_dir`. Runbook folders auto-discovered via `^[0-9]+ [Rr]unbooks$` regex (no config field). Cross-surface checks (git, dark-factory, `gh`, TaskList) degrade silently when absent — coworker-installable across any vault registered with `vault-cli config`. Completes the per-session lifecycle bookend alongside the existing per-task (`work-on-task` → `sync-progress` → `complete-task`) and per-day (`start-day` → `complete-day`) trinities.

## v0.74.0

- feat: `/vault-cli:plan-task` Step 5's E2E verify subtask check now also rejects *vague* verify subtasks. The body must describe both *what to do* and *what to expect* — at least one concrete shape (procedure to execute, observable to check, or artifact to inspect) plus a result a reader could independently confirm. Bare promises like *"Verify the endpoint"* fail; procedure-only steps like *"run a check on the endpoint"* also fail (no expected result); concrete steps like *"curl /widgets, confirm 200 + body matches schema"* pass. LLM quality call (no verb list or regex). Closes the *vague-verify* hole that PR #15's *missing-verify* fix left open.

## v0.73.0

- feat: `/vault-cli:plan-task` Step 5 now enforces five planning-gate checks instead of two. Adds three new non-negotiables: an e2e verify subtask for shipping-class tasks (rejects all 9 dishonest-tick phrases from `task-writing.md:122-134`); subtask-goal alignment (every `# Tasks` checkbox must map to a `# Success Criteria` outcome or be the verify subtask, else flagged as scope-creep); and a soft KISS warning when `# Tasks` has > 8 checkboxes (owner can still proceed). Step 7's phase-transition gate now requires all four hard non-negotiables to pass, not just the original two. Closes a gap where plan-task let tasks pass while missing verification subtasks (e.g. BRO-20548 closed without an e2e check).
- feat: `/vault-cli:task-status` adds an `Outcome:` line to the header — the task body's first paragraph after the frontmatter `---` separator (the canonical Summary per `task-writing.md`), truncated to ~140 chars. Sits above the volatile Status line as a contract reminder ("what's true when this is done") so the owner sees outcome + state in one glance. Omitted entirely for legacy tasks without a Summary paragraph; flat output mode is unaffected.

## v0.72.0

- feat: `/vault-cli:task-status` runs `/vault-cli:sync-progress` inline first (file is always disk-fresh before the report) and emits a grouped-checkbox status report split by `# Success Criteria` / `# Tasks` / `# Definition of Done` with verbatim `[x] / [ ] / [/]` state per item. Aggregate progress in the header, one-line `Next:` action at the bottom. Legacy flat output kept under `OUTPUT=flat` for orchestration callers. Frontmatter description now explicitly notes the sync-progress side-effect so owners aren't surprised by the file mutation.

## v0.71.0

- feat: `task-auditor` adds **Shipping Checklist** rule (criterion #11): when a task is shipping-class (signals: PR, release, deploy, plugin, slash command, etc.), require three explicit subtasks — merge, release fired (tag exists), and end-to-end verification in real environment. Flags `[x]` ticks with defer notes ("deferred to first use", "trust CI") as dishonest. Aligns with new `Shipping Checklist` section in `docs/task-writing.md`.
- feat: Add `/vault-cli:audit-graph` slash command + `graph-auditor` agent — audits Obsidian vault link-graph topology (broken wikilinks, orphan / loose cluster members, top hubs by in-degree). Two modes: full-vault (no arg) and topic-scoped via `mcp__semantic-search__search_related`. Lean v1: 3 topology checks only, no `--json`. Deferred to v2: connected components, reachability from `[[Index]]`, external bridges, semantic-vs-graph delta, bidirectional reciprocity, alias / case-insensitive link resolution.

## v0.70.1

- bump version

## v0.70.0

- feat: Rename `/vault-cli:refine-task` → `/vault-cli:plan-task`. Plan-task is phase-aware: validates Success Criteria and subtask coverage via `task-auditor`, drives a conversational fix loop, and on `phase: planning` flips the task to `phase: execution` after the auditor passes (score ≥ 8). Entry contract: on `status: next, phase: todo`, plan-task flips to `in_progress, planning` itself — no `/work-on-task` prerequisite. Hard rename; the legacy `refine-task` command is removed (low-callsite, owner-confirmed migration cost was zero).

## v0.69.0

- feat: Move task-creation consent gate from `vault-cli:work-on-task-assistant` agent to the `work-on-task` slash command — agent loses the `Skill` tool (architectural block on `Skill: vault-cli:create-task`); `Task` is retained for legitimate subagent dispatch in Phase 5 (`coding:pre-implementation-assistant`) and Phase 7 (`vault-cli:task-manager-agent`). On miss the agent emits a structured `not_found:` verdict; the slash command parses it, asks the user via `AskUserQuestion`, and on `Yes` routes to `Skill: vault-cli:create-task` before re-invoking the agent against the new task.
- feat: Add `not_found` form to `vault-cli:work-on-task-assistant` `<output_format>` so the slash command can parse the absence case (searched-source evidence + suggested task name)

## v0.68.1

- bump Go 1.26.3 → 1.26.4
- bump bborbe/* deps (collection, time, validation, run)
- bump golang.org/x deps (net, sys, text)
- bump ginkgo/v2 v2.29.0 and gomega v1.41.0
- exclude cloud.google.com/go v0.26.0

## v0.68.0

- feat: add `/vault-cli:refine-task` slash command — conversationally refines task substance (DoD, scope, subtasks, goal alignment) by invoking `task-auditor`, surfacing findings as numbered questions, applying edits, and re-auditing until score ≥ 8
- doc: cross-ref `/vault-cli:refine-task` from `work-on-task` and `create-task` so the refinement step is discoverable in the task lifecycle

## v0.67.7

- doc: sync-progress always posts Jira progress comment when ticket exists (was optional); adds 404 fallback and 1-hour dedup rule

## v0.67.6

- fix: Clear claude_session_id when completing a recurring task so the next occurrence starts with a fresh session ID

## v0.67.5

- fix: Add symlink escape protection to storage implementations (task, goal, theme, objective, vision, daily_note) - isSymlinkOutsideVault now correctly returns false for non-symlink files and true for broken symlinks

## v0.67.4

- fix: Replace all fmt.Errorf with errors.Wrapf/errors.Errorf in pkg/ops/ files to enable context-enriched error tracing

## v0.67.3

- fix: Replace all fmt.Errorf with errors.Wrapf/errors.Errorf in pkg/config/config.go to enable context-enriched error tracing

## v0.67.2

- fix: Propagate caller's context to `libtime.ParseTime` in `readDecisionFromPath` so storage operations respect context cancellation

## v0.67.1

- fix: Wrap bare `return err` with `errors.Wrapf` in walk callbacks in `pkg/storage/decision.go`, `pkg/storage/task.go`, `pkg/storage/base.go`, and `pkg/ops/lint.go` to provide context about which directory was being walked when errors occurred

## v0.67.0

- add `defer-goal` slash command wrapping `vault-cli goal defer`, mirror of `defer-task` (interactive + `--tool` JSON modes)
- restrict `defer-goal` and `defer-task` slash commands to their specific `vault-cli` subcommand via `allowed-tools`

## v0.66.13

- fix(workon): `task work-on` now exits non-zero when claude's headless session returns an actual failure (zero turns, is_error). The "claude binary missing" case still exits 0 with a warning, preserving v0.66.9 behavior. Closes spec 014 AC8 — the verifier confirmed exit 0 on the forced unknown-command repro before this fix.

## v0.66.12

- feat(workon): Use configurable `work_on_command` from vault config instead of hardcoded `/work-on-task` in `handleClaudeSession`

## v0.66.11

- fix(claude_session): Return error when `num_turns: 0` (slash command unknown, no conversation created) or `is_error: true` (claude reported an error) instead of silently returning the session_id. Error messages include the `result` field text for debugging.

## v0.66.10

- feat(config): Add configurable `work_on_command` field to vault configuration with default `/vault-cli:work-on-task`. Follows existing optional vault field pattern (e.g., `GetClaudeScript`). Allows per-vault customization of the Claude slash command used to start work-on sessions.

## v0.66.9

- fix(workon): Return error instead of silent empty session when `ClaudeSessionStarter` is nil (claude script not found in PATH). Previously `handleClaudeSession` returned `("", nil)` when starter was nil and task had no cached session ID, causing callers like task-orchestrator to receive `{"success": true, "session_id": ""}` with no diagnostic. Now returns an error that `Execute` wraps as a warning in `MutationResult.Warnings`.

## v0.66.8

- docs(sync-progress): clickable `obsidian://` links in Phase 5 report — every updated file is now grouped by category (Daily / Task / Goal / Runbook / Doc) and rendered as a clickable URL, replacing wikilinks that aren't actionable from chat. New Phase 3.5 schema captures `{path, vault, relpath, link, title, category, section}` per write so Phase 5 doesn't re-derive anything. Fixes from `/coding:audit-slash-command`: (1) `allowed-tools` scoped to `Bash(vault-cli:*)`, `Bash(grep:*)`, `Bash(command -v:*)` instead of bare `Bash`, (2) URL-encoding rule now enumerates the full unreserved-set rule plus explicit examples for em-dash, `+`, `%`, `&`, `?`, `#` (previously only listed `%20` / `%2F` while worked examples used `%E2%80%94` / `%2B` / `%25` — would have produced broken links for common task names), (3) removed misleading "UPDATED_FILES for Phase 4" claim (Phase 4 never uses it), (4) worked example `Completed:` line now has a real encoded URL instead of `obsidian://...` placeholder that violated the "never invent links" rule.

## v0.66.7

- docs(sync-progress): replace blanket "never auto-complete without confirmation" rule with a strict 4-criteria objective gate. Auto-complete fires only when ALL hold: (1) `# Success Criteria` section exists and is fully ticked, (2) zero `[ ]`/`[/]` checkboxes remain in the task file, (3) verification evidence is documented (`# Results` or `# Pull Requests` section, OR conversation cites a shipped artifact like `vX.Y.Z` / merged PR / scenario replay), (4) no unresolved blockers in conversation. Any criterion failing → AskUserQuestion fallback. Explicit "do nothing / don't ask" cases documented for incomplete tasks, blockers, and "sync"-not-"complete" intent.

## v0.66.6

- chore(release): Sync plugin manifest versions — `.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json` (both `metadata.version` and `plugins[0].version`) drifted to `0.66.4` while CHANGELOG + tag advanced to `0.66.5`. Fixed by bumping all four to `0.66.6` in this release. Root cause: `make precommit` does not run `scripts/check-versions.sh` — only `make release-check` does. Follow-up candidate: wire `check-versions` into `precommit` so drift is impossible.

## v0.66.5

- fix(plugin): Add cross-vault wikilink resolution requirement to `work-on-task-assistant` Phase 6 — agent must verify `[[Wikilink]]` references via `mcp__semantic-search__search_related` (which is cross-vault by design, indexing Personal + Trading + Family + OpenClaw + workspace docs) BEFORE claiming a file is missing. Adds forbidden-phrasing list ("file doesn't appear to exist", "runbook not created yet", "only the log exists") to prevent active-vault-scoped Glob from producing false negatives. Root cause: `TRADE-4533 "Review MoneyMoney"` retest reported `[[MoneyMoney Review]]` runbook "doesn't appear to exist" when it actually lives at `~/Documents/Obsidian/Personal/65 Runbooks/MoneyMoney Review.md` — the file was reachable via the existing single semantic-search MCP, but the agent did Glob-scoped existence check in the active (Trading) vault and stopped there.

## v0.66.4

- fix(plugin): Reinforce Jira auto-assign + transition in `work-on-task-assistant` — even after the model bump to sonnet, the agent occasionally skipped the Jira mutation when input was a Jira ID (caught in `TRADE-4531`). Hardening:
  - Added `<critical_writes>` block at top of agent prompt listing the mandatory mutations explicitly.
  - **Reordered phases**: Jira auto-assign + transition is now Phase 2 (runs immediately after fetch), Obsidian work moves to Phase 3. Mutations happen before guide discovery so they cannot be forgotten mid-workflow.
  - **Added Phase 8 verification gate**: re-fetches the Jira issue after mutations and asserts `status.name == "In Progress"` and `assignee.accountId == current_user`. Retries once on failure, then reports ⚠️. Agent NEVER emits "Ready to work on this task." while Jira state is stale.
  - **Output format**: Jira mutation + verification lines are now REQUIRED (not optional) when `JIRA_MCP_AVAILABLE` and input is a Jira ID. Verification line added.
  - Success criteria updated: criterion #2 now requires post-mutation re-fetch verification; #7 mandates the verification line in the report.
- fix(plugin): Make Phase 6 (guide/runbook discovery) MANDATORY in `work-on-task-assistant` — agent must run at least one `search_related` call per task and use the verbatim task title as the primary seed. Adds three required queries (title, title+runbook, title+guide), score threshold ≥ 0.5, and explicit examples to prevent paraphrasing. Success criterion #6 now flags Phase 6 skip as FAIL. Root cause of recent miss where `TRADE-4533 "Review MoneyMoney"` returned generic Trading guides instead of the existing `MoneyMoney Review` runbook.
- fix(plugin): Bump `work-on-task-assistant` model from `haiku` to `sonnet` — haiku was short-circuiting the 8-phase workflow after Phase 1, skipping Jira auto-assign/transition (Phase 3) and guide discovery (Phase 6). Sonnet reliably executes all phases.
- chore(build): Improve `make vulncheck` — add `VULNCHECK_IGNORE` env var for whitelisting known vulnerabilities, switch output to a compact `id / module@version → fixed / summary` table instead of full govulncheck dump on failure.

## v0.66.3

- feat(plugin): Add `/vault-cli:update-task` and `/vault-cli:update-goal` slash commands — thin wrappers that delegate to the existing `vault-cli:task-manager-agent` and `vault-cli:goal-manager-agent` for in-progress checkbox updates, summary refresh, and noteworthy-progress detection. Migrated from Personal + Brogrammers vault local copies (both archived). Vault-agnostic — folders resolved from `vault-cli config list`.

## v0.66.2

- feat(plugin): Add `/vault-cli:reflect` slash command — extracts high-significance learnings from the parent Claude Code conversation and documents them in the active vault's Knowledge Base. Migrated from Personal + Brogrammers vault local copies (both archived). Inline (cannot delegate to a sub-agent because it needs the parent conversation). Graceful detection of `mcp__semantic-search__*` MCPs; falls back to `Glob` / `Grep` when absent.
- feat(config): Add `knowledge_dir` field to per-vault `Vault` config, alongside `tasks_dir` / `goals_dir` / `themes_dir` / `objectives_dir` / `vision_dir` / `daily_dir`. New `GetKnowledgeDir()` accessor with default `"50 Knowledge Base"`. Surfaced in `vault-cli config list --output json` (omitted when unset). Unblocks vault-agnostic KB-writing commands like `/vault-cli:reflect`.

## v0.66.1

- fix(plugin): Declare `mcp__atlassian__*` and `mcp__semantic-search__search_related` tools in `work-on-task-assistant` frontmatter so the agent can actually call the MCPs. Without these the agent was unable to invoke `mcp__atlassian__getJiraIssue` and fell back to direct `curl https://<host>/rest/api/3/issue/...`, which fails (no auth) and bypasses MCP credential management.
- fix(plugin): Add explicit constraint — no direct HTTP / `curl` / `gh api` fallback for Jira. If `mcp__atlassian__*` is unavailable, skip every Jira block silently.
- fix(plugin): Declare `mcp__semantic-search__search_related` on `work-on-goal-assistant` so semantic search isn't silently degraded.
- refactor(plugin): Unify Atlassian MCP namespace to the single canonical `atlassian` name across `work-on-task-assistant`, `work-on-goal-assistant`, `task-creator`, and the `next-task` / `work-on-task` / `sync-progress` slash commands. Previously the migrated agents referenced vault-specific suffixes (`atlassian-personal`, `atlassian-seibert`); now both vaults expose their Atlassian MCP under the same canonical key, so the plugin works with a single tool whitelist regardless of which Jira instance is active. Operator-side companion change (not part of this release): per-vault `~/.claude/mcp-*.json` configs each register their instance under the key `atlassian`.

## v0.66.0

- feat(plugin): Add five new slash commands — `next-steps`, `next-task`, `sync-progress`, `work-on-goal`, `work-on-task` — migrated from Personal + Brogrammers vaults to a single source of truth. Replaces per-vault divergent copies (Personal `next-task` was 562 lines, Brogrammers 170 lines, 714 diff lines).
- feat(plugin): Add two supporting sub-agents — `work-on-goal-assistant`, `work-on-task-assistant`. Both use graceful runtime detection: any `mcp__atlassian-*` namespace is supported (personal, seibert, future), Jira cloudId auto-detected via `getAccessibleAtlassianResources`, `mcp__semantic-search` optional, `gh` optional. No hardcoded hostnames, project keys, or vault paths.
- feat(plugin): Folder names read from `vault-cli config list --output json` per vault — `tasks_dir`, `goals_dir`, `themes_dir`, `objectives_dir`, `daily_dir`. Cross-vault discovery walks each entry under `~/Documents/Obsidian/`.
- feat(plugin): `work-on-goal` drops Focus-page auto-lookup — goal name is now a required argument. Vault-side wrappers can resolve their own default before invoking.
- feat(plugin): Generic `[A-Z]+-\d+` Jira regex everywhere — works for `TRADE-`, `BRO-`, or any project key.

## v0.65.2

- fix: `vault-cli task set <id> {status|phase}` accepts the legacy aliases `todo` and `in_progress` again — both are normalised to canonical (`next`, `execution`) before validation, and the canonical form is written to disk. Restores the alias acceptance documented in the rename strategy that was missing on the write path.

## v0.65.1

- test: Fix integration tests missed by spec 013 — update assertions for canonical `next` status, replace `status: next` invalid-status fixture with `status: garbage`, rewrite lint `--fix` context to assert alias-silent-acceptance
- chore: Add `-count=1` to `make test` target to prevent Go test cache from hiding integration failures when only `pkg/` source changes
- chore: Align tag with CHANGELOG — autoRelease bumped patch from prior `v0.64.2` tag instead of recognizing existing `## v0.65.0` entry, producing orphan `v0.64.3` tag. This release aligns plugin manifests + tag at `v0.65.1`.

## v0.65.0

- feat: Rename canonical task status `todo` → `next` and phase `in_progress` → `execution` to eliminate status/phase name collision. Old values (`todo`, `in_progress`) remain accepted aliases via `NormalizeTaskStatus` / `NormalizeTaskPhase` — existing vault files are untouched on disk.
- feat: Add `TaskStatusNext`, `TaskPhaseExecution`, `IsValidTaskPhase`, and `NormalizeTaskPhase` to `pkg/domain/`
- refactor: `vault-cli lint` accepts old canonical status/phase aliases silently (no longer flags `status: todo` or `phase: in_progress` as fixable issues)
- refactor: `statusFromProgress` emits `next` instead of `todo` for newly-computed default statuses

## v0.64.2

- fix: `vault-cli task work-on` advances `phase` from `todo`/missing/empty to `planning` when entering the workflow; mid-flight phases (`in_progress`, `ai_review`, `human_review`, `done`, ...) are left unchanged so resuming a task does not reset progress

## v0.64.1

- fix: Map fsnotify `Rename` op to `deleted` event in `vault-cli watch` — removes the `renamed` event type from the public API. Consumers handling `deleted` now automatically receive Obsidian trash-deletes (which use `os.Rename` internally). Breaking: any consumer expecting `event:"renamed"` will no longer receive that string.

## v0.64.0

- feat: Expose `goals` frontmatter array in `task list --output json` — enables consumers to filter tasks by goal without re-parsing the markdown source. Verbatim emission (brackets preserved); consumer strips `[[ ]]` if needed.

## v0.63.0

- feat: Add `vault-cli watch` top-level command with `--types` filter for entity kinds (task, goal, theme, objective); emit deprecation warning from `vault-cli task watch` pointing to the canonical command [spec 011 prompt 2]

## v0.62.0

- feat: Add `WatchDir` struct carrying entity `Kind` alongside directory path; extend `WatchEvent` with `type` field populated from directory→kind map lookup [spec 011 prompt 1]

## v0.61.0

- feat: Add canonical structural docs `docs/goal-writing.md` and `docs/task-writing.md` (modeled after dark-factory's `spec-writing.md` pattern)
- feat: Establish `# Non-goals` (goals) and `# Out of Scope` (tasks) as required sections — forcing function for scope-creep prevention at write-time
- feat: `goal-auditor` adds "Goal Scope Fit" smells block (8 indicators; 3+ → flag) and per-task "Task-Goal Alignment" check
- feat: `task-auditor` adds "Task Scope Fit" smells block (7 indicators) and per-goal-link "Task-Goal Alignment" check
- feat: `goal-creator` and `task-creator` scaffold the new required sections by default
- feat: `read-guides` lists the new canonical docs first, framing vault Obsidian guides as vault-specific examples
- fix: `read-guides` Glob calls used `~` paths which silently returned zero matches; replaced with `Bash(ls:*)` which correctly expands tilde
- fix: `read-guides` `allowed-tools` array literal `[Read, Glob, Bash]` replaced with comma-separated string and scoped Bash patterns
- chore: Add `color: blue` to `goal-auditor` and `color: yellow` to `task-auditor`

## v0.60.0

- feat: Unify all *_date frontmatter fields across Task, Goal, Objective, Theme, Decision to use libtime.DateOrDateTime for RFC3339 round-trip fidelity [spec 010]
- feat: Migrate Decision `reviewed_date` from plain string to *libtime.DateOrDateTime
- chore: Drop check-versions from `make precommit`; add `make release-check` for release-time gating
- docs: Update releasing-vault-cli.md for relaxed version-alignment gate (release-time only, not precommit)

## v0.59.2

- refactor: Migrate Objective and Theme `start_date` and `target_date` from `*time.Time` to `*libtime.DateOrDateTime`; update `GetField`/`SetField` to use `formatDateOrDateTime` and `setDateField`

## v0.59.1

- refactor: Migrate Goal `start_date` and `target_date` from `*time.Time` to `*libtime.DateOrDateTime`; update `GetField`/`SetField` to use `formatDateOrDateTime` and `setDateField`; remove `setDateFromString` helper

## v0.59.0

- feat: Migrate Task `completed_date`, `last_completed`/`last_completed_date` to `*libtime.DateOrDateTime`; add new `created_date` field with typed getter/setter. Dual-write window writes both `last_completed_date` (canonical) and `last_completed` (legacy) for one release cycle.

## v0.58.7

- refactor: replace local domain.DateOrDateTime with libtime.DateOrDateTime from github.com/bborbe/time@v1.27.0

## v0.58.6

- Update github.com/bborbe/time v1.25.11 → v1.27.0
- Update golang.org/x/term v0.42.0 → v0.43.0
- Update golang.org/x/sys v0.43.0 → v0.44.0
- Update github.com/bborbe/parse v1.10.11 → v1.10.12

## v0.58.5

- chore: Lock the four version strings (CHANGELOG top, `plugin.json`, `marketplace.json` metadata + plugins[0]) to a single value. Added `scripts/check-versions.sh`, wired into `make precommit` as `check-versions` target.
- docs: Added `docs/releasing-vault-cli.md` mirroring dark-factory's release-gate procedure (run all scenarios against a freshly built binary before `make install`). Updated `CLAUDE.md` with the locked-model alignment rule, the scenario gate rule, and the Plugin Release Checklist section.
- chore: Added `scenarios/helper/lib.sh` with reusable helpers (`build_binary`, `setup_example_vault`, `days_from_today`, `assert_*`, `scenario_done`) for future scripted scenario runners.
- fix: Fixed portability bugs in scenarios 002, 003, 004 — `cp -r src/ dst/` (BSD vs GNU divergence) replaced with `cp -R src/. dst/`. Fixed YAML date-quoting mismatches in scenarios 003 (`defer_date`) and 004 (`reviewed_date`); assertions now tolerate optional quotes via `grep -E`.
- fix: Corrected scenario 004 to match the binary's intentional immutable-history model — `decision ack` does NOT flip `needs_review`; it adds `reviewed: true` + `reviewed_date`. Description and assertions updated.

## v0.58.4

- fix: `vault-cli {task,goal,theme,objective} list` now returns an empty list (exit 0) when the configured pages directory does not exist, instead of erroring. All other I/O errors (permission denied, broken symlinks, ENOTDIR) still error with the original wrapped message.

## v0.58.3

- bump go 1.26.2 → 1.26.3
- update bborbe/collection, errors, time, validation deps
- update fsnotify v1.9.0 → v1.10.1

## v0.58.2

- chore(domain): move `TaskStatus` and helpers to `pkg/domain/task_status.go` (mirrors `task_phase.go`); pure refactor, no API change

## v0.58.1

- chore: Migrate to tools.env + Makefile @version pattern; remove tools.go and obsolete replace block. go.mod reduced from 452 to 49 lines

## v0.58.0

- feat: Add `/create-task` slash command and `task-creator` agent to the plugin (generic, vault-config-driven; reads `task_template`, no hardcoded paths or assignees)
- chore: Bump plugin and marketplace manifest versions to 0.58.0 (previously stuck at 0.55.3)

## v0.57.1

- Add CLAUDE.md project documentation
- Remove .idea/ IDE config from repository
- Restructure scenarios with NNN prefix and `/tmp/new-vault-cli` fresh-binary build pattern (dark-factory §2a); split task lifecycle into non-recurring + recurring scenarios

## v0.57.0

- feat: Add optional template path fields (task_template, goal_template, theme_template, objective_template, vision_template) to vault config with path resolution

## v0.56.0

- feat: make vault name lookup case-insensitive by normalizing config keys, Vault.Name, and DefaultVault to lowercase on load

## v0.55.3

- feat: add `/vault-cli:read-guides` command to load vault-cli docs + vault hierarchy writing guides (Vision/Theme/Objective/Goal/Task)
- chore: ignore `.dark-factory.log`
- chore: bump plugin manifest (`.claude-plugin/{plugin,marketplace}.json`) from 0.40.0 → 0.55.3 to match package version

## v0.55.2

- fix: add `FrontmatterMap.GetTime` helper that handles both `time.Time` (YAML-parsed) and `string` forms for date fields
- fix: route `TaskFrontmatter.DeferDate`, `PlannedDate`, `DueDate`, `LastCompleted`, `CompletedDate` through `GetTime` so YAML-native date literals no longer produce nil or corrupted `"00:00:00 +0000 UTC"` strings
- fix: route `GoalFrontmatter.DeferDate` through shared `GetTime` helper, replacing ad-hoc type assertion fallback
- refactor: extract `formatTimeAsDate` helper and simplify `formatDateOrDateTime` to delegate to it
- test: add `GetTime` unit tests covering time.Time, string, nil, empty string, wrong-type, missing-key, and unparseable-string paths
- test: add unit tests for `TaskFrontmatter` date accessors covering both YAML-native `time.Time` and string input paths
- test: add `GoalFrontmatter.DeferDate` unit tests for both input paths
- test: add integration tests asserting `task show --output json` and `task list --output json` include correct date fields from YAML-native date literals

## v0.55.1

- refactor: delete `pkg/ops/frontmatter_reflect.go` and its test — reflection-based field helpers replaced by map-based `FrontmatterMap` accessors
- refactor: remove dead `parseFrontmatter`/`serializeWithFrontmatter` methods from `pkg/storage/base.go`
- refactor: migrate `decisionStorage` to use `parseToFrontmatterMap`/`serializeMapAsFrontmatter`
- docs: update `docs/development-patterns.md` to describe map-based entity pattern with `XxxFrontmatter`, `FileMetadata`, and typed accessors

## v0.55.0

- refactor: migrate `domain.Goal`, `domain.Theme`, `domain.Objective`, `domain.Vision` from YAML-tagged structs to `XxxFrontmatter`+`FileMetadata`+`Content` embedding with typed getters/setters
- feat: add `GoalFrontmatter`, `ThemeFrontmatter`, `ObjectiveFrontmatter`, `VisionFrontmatter` typed wrappers with `GetField`/`SetField`/`ClearField` generic API preserving unknown frontmatter fields
- feat: add `Validate` method to `GoalStatus`, `ThemeStatus`, `ObjectiveStatus`, `VisionStatus` with `AvailableXxxStatuses` and `XxxStatuses` types
- refactor: update `goal.go`, `theme.go`, `objective.go`, `vision.go` storage to use `parseToFrontmatterMap`/`serializeMapAsFrontmatter`
- refactor: replace reflection-based entity list operations in `frontmatter_entity.go` with per-entity typed operations; `entityGetOperation` and `entityShowOperation` use type switch
- test: add `goal_frontmatter_test.go` covering typed getters, setters, unknown-field round-trips, date round-trips, and priority validation

## v0.54.0

- refactor: migrate `domain.Task` from YAML-tagged struct to `TaskFrontmatter`+`FileMetadata`+`Content` embedding with typed getters/setters
- feat: add `TaskFrontmatter` typed wrapper with `GetField`/`SetField`/`ClearField` generic API preserving unknown frontmatter fields through round-trips
- feat: add `Priority.Validate` method rejecting negative priorities
- refactor: replace hardcoded switch in `FrontmatterGetOperation`/`FrontmatterSetOperation`/`FrontmatterClearOperation` with `task.GetField`/`task.SetField`/`task.ClearField`
- refactor: replace reflection-based task list operations with typed `taskListOperation` using `SetGoals`/`SetTags`
- test: add `task_frontmatter_test.go` covering typed getters, setters, and unknown-field round-trips
- test: enable unknown-field preservation integration test in `cli_test.go`

## v0.53.0

- feat: add `FrontmatterMap`, `FileMetadata`, and `Content` domain types as foundation for flexible frontmatter refactor
- feat: add `parseToFrontmatterMap` and `serializeMapAsFrontmatter` methods to `baseStorage` for map-based YAML round-trips

## v0.52.2

- Update Go to 1.26.2
- Update bborbe/* deps (collection, errors, time, validation, parse)
- Update containerd, docker/cli, moby/buildkit, otel deps
- Update golang.org/x/* deps (sys, term)
- Add 60s timeout to storage test suite

## v0.52.1

- Update go-git/go-git to v5.17.1 (fix security vulnerabilities)

## v0.52.0

- feat: add path-suffix matching to `FindDecisionByName` so users can disambiguate decisions with identical short names by passing a path-containing identifier (e.g. "40 Trading/Weekly/2026-W12 - Review")

## v0.51.2

- Add GoDoc comments to TaskStatus and TaskPhase constants
- Fix go.mod dependencies

## v0.51.1

- Update dependencies (errors, time, validation, golangci-lint, osv-scanner, docker, moby, containerd, opentelemetry, etc.)
- Add .osv-scanner.toml config
- Regenerate mocks

## v0.51.0

- feat: add `task_identifier` field to `domain.Task` with UUIDv4 auto-generation in `WriteTask`, lint check `MISSING_TASK_IDENTIFIER` for tasks without a stable identity, and promote `github.com/google/uuid` to a direct dependency
- feat: add `EnsureAllTaskIdentifiersOperation` in `pkg/ops/` to backfill `task_identifier` on all tasks in a vault that are missing one, collecting modified file paths and skipping write errors non-fatally

## v0.50.0

- feat: add `GoalDeferOperation` and `vault-cli goal defer` command to set `defer_date` on goals using shared date-parsing helpers (relative days, weekday names, ISO dates, RFC3339); extract `parseDeferDate`, `isDeferDateInPast`, and `nextWeekday` as package-level helpers shared between task and goal defer operations

## v0.49.0

- feat: add `defer_date` field to `domain.Goal` struct so generic set/get/clear operations support `goal set/get/clear defer_date`; extend `frontmatter_reflect` to handle `*DateOrDateTime` pointer type

## v0.48.7

- Update bborbe/* dependencies (collection, errors, time, validation, run, math, parse)
- Update security scanner gosec v2.25.0
- Update golang.org/x/* stdlib dependencies
- Update osv-scanner v2.3.4 and related scanning tools
- Update charmbracelet UI and other indirect dependencies

## v0.48.6

- refactor: extract output formatting from LintOperation and WatchOperation so neither writes to stdout; CLI layer formats lint issues and handles exit behavior; watch CLI passes a handler callback for streaming JSON events

## v0.48.5

- refactor: extract output formatting from seven mutation operations (complete, defer, workon, update, decision-ack, goal-complete, objective-complete) so they return structured MutationResult and never write to stdout; CLI layer owns all formatting

## v0.48.4

- refactor: extract output formatting from five query operations (list, show, search, decision-list, entity-show) so they return structured results and never write to stdout; CLI layer owns all formatting

## v0.48.3

- upgrade golangci-lint from v1 to v2
- standardize Makefile: add mocks mkdir, reorder lint, use go mod tidy -e
- update .golangci.yml to v2 format
- setup dark-factory config

## v0.48.2

- fix: set phase to done when completing a non-recurring task so status and phase remain consistent

## v0.48.1

- fix: make --assignee filter case-insensitive using strings.EqualFold so localclaw, LocalClaw, and LOCALCLAW all match the same assignee

## v0.48.0

- feat: add STATUS_PHASE_MISMATCH lint check to detect inconsistent combinations of task status and phase fields (e.g. status=completed with phase=in_progress)

## v0.47.0

- feat: add optional session_project_dir vault config field so work-on can start Claude sessions in a directory different from the vault path

## v0.46.0

- feat: introduce strongly-typed TaskPhase enum with six values (todo, planning, in_progress, ai_review, human_review, done); replace free-form Phase string field with *TaskPhase, validate on set, and clear phase when completing a recurring task

## v0.45.1

- refactor: add String(), Validate(), Ptr() methods and AvailableTaskStatuses collection to TaskStatus, simplify IsValidTaskStatus and parseTaskStatus to use collection lookup

## v0.45.0

- feat: change --status flag on task list (and generic list commands) from single string to string slice, supporting repeated flags and comma-separated values (e.g. --status=in_progress --status=completed)

## v0.44.0

- feat: record completed_date on non-recurring task completion; expose completed_date in task list and task show JSON output

## v0.43.0

- feat: add ModifiedDate field to all domain types (Task, Goal, Objective, Theme, Vision) populated from file mtime; expose modified_date in task list JSON output

## v0.42.0

- feat: make ListTasks, FindTaskByName, and ReadTask discover tasks recursively in subdirectories

## v0.41.1

- fix: preserve time component in list and show JSON output for defer_date, planned_date, due_date — date-only values output as YYYY-MM-DD, datetime values output as RFC3339

## v0.41.0

- feat: extend task date fields (defer_date, planned_date, due_date) to support full RFC3339 datetime-with-timezone values alongside existing YYYY-MM-DD date-only format; defer command now accepts RFC3339 datetime strings; relative +Nd offsets preserve existing time component when present

## v0.40.2

- update go.yaml.in/yaml/v3 from v3.0.2 to v3.0.4
- cleanup go.mod exclude directives

## v0.40.1

- remove k8s.io/kube-openapi replace directive
- clean up k8s exclude blocks from go.mod

## v0.40.0

- feat: add 6 plugin agents — task-manager-agent, task-auditor, goal-manager-agent, goal-auditor, theme-auditor, objective-auditor

## v0.39.0

- feat: add 8 plugin commands — verify-task, task-status, audit-task, verify-goal, audit-goal, verify-theme, audit-theme, audit-objective

## v0.38.1

- docs: add Claude Code Plugin section to README with install instructions and command table

## v0.38.0

- feat: add Claude Code plugin commands/ directory with complete-task and defer-task

## v0.37.2

- fix: strip Obsidian wiki-link brackets `[[...]]` from name in `findFileByName` so goal lookups with bracket-wrapped names resolve correctly

## v0.37.1

- test: add integration test verifying all CLI commands and subcommands are registered via `--help` exit-0 checks

## v0.37.0

- feat: add `goal complete` command with open-task validation and --force flag
- feat: add `objective complete` command

## v0.36.0

- feat: Add GoalCompleteOperation with open-task blocking check and --force bypass, and ObjectiveCompleteOperation, both with JSON output and counterfeiter mocks

## v0.35.0

- feat: Add Completed date field to Goal and Objective domain structs; add ListTasks to TaskStorage interface and regenerate mock

## v0.34.0

- feat: Wire add/remove subcommands into task, goal, theme, objective, and vision CLI command groups using EntityListAddOperation and EntityListRemoveOperation with VaultDispatcher pattern

## v0.33.0

- feat: Add EntityListAddOperation and EntityListRemoveOperation to generic entity frontmatter ops layer, with isListField/appendToList/removeFromList reflection helpers and constructors for all five entity types (task, goal, theme, objective, vision)

## v0.32.0

- feat: Add --goal flag to task list command for filtering tasks by goal name (exact, case-sensitive match against goals frontmatter list)

## v0.31.0

- feat: Wire get/set/clear/show subcommands into goal, theme, objective, and vision CLI command groups using VaultDispatcher pattern

## v0.30.0

- feat: Add reflection-based generic frontmatter get/set/clear/show operations for goal, theme, objective, and vision entities (EntityGetOperation, EntitySetOperation, EntityClearOperation, EntityShowOperation)

## v0.29.0

- feat: Add Objective and Vision domain structs with storage layer (ReadObjective, WriteObjective, FindObjectiveByName, ReadVision, WriteVision, FindVisionByName)
- feat: Add ThemeStorage narrow interface with FindThemeByName; add ObjectiveStorage and VisionStorage narrow interfaces with counterfeiter mocks
- feat: Embed ThemeStorage, ObjectiveStorage, VisionStorage in Storage composite interface with NewThemeStorage, NewObjectiveStorage, NewVisionStorage constructors

## v0.28.0

- feat: Add `excludes` config field to vault to skip directories during vault-wide operations (e.g. `decision list`)

## v0.27.4

- fix: ReadTheme uses configured ThemesDir instead of hardcoded "Themes" path
- fix: Remove blank line between counterfeiter directives and interface declarations in show.go and watch.go

## v0.27.3

- refactor: Extract duplicated multi-vault try-each-until-success loop into VaultDispatcher in pkg/ops and replace all 9 vault loops in CLI commands with dispatcher calls

## v0.27.2

- refactor: Add ctx parameter to storage base helpers (parseFrontmatter, serializeWithFrontmatter, findFileByName) and replace fmt.Errorf with errors.Wrap/errors.Errorf throughout storage and CLI layers

## v0.27.1

- refactor: Replace fmt.Fprintf(os.Stderr) calls with log/slog structured logging; add --verbose flag to control log level (default: warn, verbose: debug)

## v0.27.0

- feat: Add due_date field to Task struct and frontmatter get/set/clear operations, list JSON output, and show JSON output

## v0.26.0

- feat: Add planned_date, recurring, last_completed, page_type, goals, and tags fields to frontmatter get/set/clear operations

## v0.25.6

- refactor: Update cli.go to construct per-domain storage instances (NewTaskStorage, NewGoalStorage, NewDailyNoteStorage, NewPageStorage, NewDecisionStorage) instead of monolithic NewStorage in all command wiring functions

## v0.25.5

- refactor: Regenerate per-domain counterfeiter mocks (TaskStorage, GoalStorage, DailyNoteStorage, PageStorage, DecisionStorage) and update all ops tests to use narrow mock types instead of monolithic Storage mock

## v0.25.4

- refactor: Update ops constructors to accept narrow per-domain storage interfaces (TaskStorage, GoalStorage, DailyNoteStorage, PageStorage, DecisionStorage) instead of monolithic Storage

## v0.25.3

- refactor: Split monolithic `pkg/storage/markdown.go` into per-domain files (task, goal, theme, daily_note, page, decision) with narrow interfaces and a shared `baseStorage` embedded struct

## v0.25.2

- fix: Resolve vaultPath through symlinks in isSymlinkOutsideVault (macOS /tmp fix)
- add: Dark-factory prompts for splitting monolithic Storage interface into per-domain structs

## v0.25.1

- docs: Rewrite README Usage section to document all commands (task, goal, theme, objective, vision, decision, search, config)

## v0.25.0

- feat: Add `vault-cli decision list` and `vault-cli decision ack` CLI commands wired into the multi-vault pattern

## v0.24.0

- feat: Add `DecisionAckOperation` that marks a decision as reviewed with today's date and optionally overrides its status field

## v0.23.0

- feat: Add `DecisionListOperation` with filter modes (unreviewed/reviewed/all), plain and JSON output, alphabetical sorting, and counterfeiter mock

## v0.22.0

- feat: Add `ListDecisions`, `FindDecisionByName`, and `WriteDecision` to `Storage` interface with recursive vault scanning, symlink path-traversal guard, ambiguous-match detection, and in-place frontmatter update

## v0.21.0

- feat: Add `Decision` domain struct with YAML frontmatter fields (`needs_review`, `reviewed`, `reviewed_date`, `status`, `type`, `page_type`) and `DecisionID` type

## v0.20.1

- fix: Redirect warning messages from stdout to stderr in storage layer to avoid corrupting JSON output

## v0.20.0

- feat: Add `vault-cli task watch` streaming command that emits newline-delimited JSON events on stdout when task, goal, theme, or objective files change

## v0.19.0

- feat: Add `vault-cli task show <name>` command returning full task detail including content, metadata, and file modification time

## v0.18.0

- feat: Enrich task list JSON output with category, recurring, defer_date, planned_date, claude_session_id, and phase fields for external tool integration

## v0.17.1

- fix: Increase claude session timeout from 60s to 5m for longer-running tasks
- fix: Remove hardcoded `--max-turns 1` limit, allow unlimited turns by default
- feat: Add stderr progress message when starting Claude session

## v0.17.0

- feat: Add optional `claude_script` field to `Vault` config so each vault can specify a custom Claude wrapper script for sessions, defaulting to "claude"

## v0.16.0

- feat: Add Claude session management to `vault-cli task work-on` — starts or resumes a Claude coding session, with `--mode` flag (auto/interactive/headless) for TTY detection

## v0.15.0

- feat: Add `vault-cli config current-user` subcommand that prints the current user from the config file

## v0.14.0

- feat: Add `vault-cli config list` command to list configured vaults with plain and JSON output formats

## v0.13.0

- feat: Add `--version` flag to `vault-cli` reporting the installed build version (git tag or "dev")

## v0.12.0

- feat: Add `RecurringInterval` type with `ParseRecurringInterval` supporting named aliases (`quarterly`, `yearly`) and numeric shorthand (`3d`, `2w`, `2m`, `1q`, `2y`) for recurring tasks

## v0.11.1

- fix: Change `DeferDate` and `PlannedDate` in Task domain model from `*time.Time` to `*libtime.Date` so YAML serialization produces date-only values (`2026-03-08`) instead of full timestamps

## v0.11.0

- feat: Make date argument optional in `vault-cli task defer`, defaulting to `+1d` when omitted

## v0.10.8

- go mod update

## v0.10.7

- Add recurring task support to complete command (reset checkboxes, bump defer_date, keep in_progress)

## v0.10.6

- Fix frontmatter serialization: exclude Name, Content, FilePath from YAML output via `yaml:"-"` tags

## v0.10.5

- Remove root-level command aliases (complete, defer, list, lint) — use `task` subcommand instead

## v0.10.4

- Add context-aware error wrapping with github.com/bborbe/errors

## v0.10.3

- Improve test coverage for pkg/storage

## v0.10.2

- Improve test coverage for pkg/ops (complete, update operations)

## v0.10.1

- Improve test coverage for pkg/ops (lint, validate operations)

## v0.10.0

- Add `vault-cli task validate <task-name>` command for single-task linting

## v0.9.0

- Add `vault-cli task get <name> <key>` to read frontmatter field values
- Add `vault-cli task set <name> <key> <value>` to write frontmatter field values
- Add `vault-cli task clear <name> <key>` to remove frontmatter field values
- Add Phase and ClaudeSessionID fields to Task domain type

## v0.8.0

- Add `--output plain|json` flag for all commands
- Add JSON output with vault field and warnings in response body

## v0.7.0

- Add `--status` filter flag for all list commands (task, goal, theme, objective, vision)

## v0.6.1

- Improve test coverage for pkg/ops, pkg/config, pkg/domain, pkg/storage

## v0.6.0

- Add `vault-cli task work-on <task-name>` command (sets in_progress + assigns current user)
- Add `current_user` field in config

## v0.5.0

- Add `--assignee` flag for all list commands

## v0.4.0

- Fix priority parsing to handle invalid string values gracefully (use -1 instead of skipping)

## v0.3.0

- Run all commands across all configured vaults by default
- Add `--vault` flag to restrict output to a single vault

## v0.2.0

- Add lint subcommand for goal, theme, objective, and vision entity types

## v0.1.0

- Add `vault-cli list` command with `--status` and `--all` flags
- Add `vault-cli lint` command with `--fix` flag
- Detect MISSING_FRONTMATTER, INVALID_PRIORITY, DUPLICATE_KEY, INVALID_STATUS
- Auto-fix INVALID_PRIORITY and DUPLICATE_KEY issues
