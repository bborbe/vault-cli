---
status: completed
approved: "2026-12-29T03:03:58Z"
generating: "2026-12-29T06:23:19Z"
prompted: "2026-12-29T06:29:29Z"
verifying: "2026-12-29T06:39:41Z"
completed: "2026-12-29T08:45:00Z"
branch: dark-factory/page-log-commands
task: 4877783d-2d4e-5cfb-871c-82e6752cb9a5
---

## Summary

- `vault-cli log append <page> --text <text>` adds an entry to the page's log file and leaves the `Log: [[<page name> Log]]` link on the page.
- `vault-cli log tail <page> [-n N]` prints the newest N entries of the page's log, reading only the end of the file.
- `vault-cli log move [--dry-run]` moves dated entries written on pages into their log files, for the page types switched on in the vault config (`log.move.topics`, `log.move.goals`, `log.move.tasks`).
- The log operations live in `github.com/bborbe/vault` (its `page-log-files` spec); this change pins that release and adds the `log` command group.

## Problem

Topic, goal and task pages absorb the log entries written onto them. `23 Topics/Fleet Services Have One Owner Each.md` is 802,694 bytes, 91 % of it 485 round entries; `23 Topics/Development Pipeline Throughput.md` is 727,573 bytes. The operator decided on 2026-12-28: every log entry goes to the page's own log file, and the page holds the plan, a short current status and a link to the log.

`vault-cli` has no `log` command. Every agent that writes a log entry writes it straight onto the page, and nothing moves a stray entry off the page or reads a log file without loading it whole.

## Goal

- `vault-cli log append` writes one entry to the page's log file and leaves the log link on the page.
- `vault-cli log tail` prints the newest entries of a page's log without reading the whole file.
- `vault-cli log move` moves dated entries written in a page's `# Progress` section into its log file, for the page types switched on in the vault config; `--dry-run` prints the plan and writes nothing.

## Non-goals

- The log operations themselves (log path, entry format, append, tail, move): they live in `github.com/bborbe/vault` and ship in its own release.
- Switching the move on for any vault: no config file in this change sets `log.move` true.
- Changing managers, workers or the stuck-session check.

## Assumptions

- The vault library release `v0.9.0` (tagged 2026-12-29, contains the `page-log-files` merge `3c86b9f2`) carries the log operations (`LogAppender`, `LogTailOperation`, `LogMoveOperation`, `LogPath`, the `log.move` config block); this change pins `github.com/bborbe/vault` v0.9.0 in `go.mod`.
- A page name is unique within one vault across `23 Topics/`, `24 Goals/` and `25 Tasks/` (the vault's wikilink model), so a name resolves to one page; a name found in two folders is refused rather than guessed.
- The vault config's `log.move` block is read through `github.com/bborbe/vault/pkg/config` (`Vault.Log.Move`), off when absent; the rollout switches each page type on separately (topics and goals first, tasks last), which is why the block carries one boolean per page type.

## Acceptance Criteria

- [ ] **AC1 — `log append` writes the entry and the link.** `vault-cli log append "<page>" --text "<text>"` exits 0, appends `- <YYYY-MM-DD> — <text>` to the page's log file, creates the log file with the `page_type: log` frontmatter when missing, adds `Log: [[<page name> Log]]` to the page when missing, and prints the log path; with `--output json` it prints `{"path": "<log path>"}`. — evidence: `go test ./pkg/cli -run TestSuite -ginkgo.focus="Log " -ginkgo.v` exits 0 and lists the named case; the test asserts the log file bytes, the page bytes, the printed path and the JSON object.
- [ ] **AC2 — page resolution.** A page name found in `topics_dir`, `goals_dir` or `tasks_dir` resolves to that page; a name found in no folder exits non-zero with a message naming the name; a name found in two folders exits non-zero naming both paths. — evidence: the same `go test` invocation exits 0 and lists the named cases; the test asserts the exit code and the message text.
- [ ] **AC3 — `log tail` prints the newest entries.** `vault-cli log tail "<page>" -n 20` prints the newest 20 entries oldest to newest, one per line; `--output json` prints a JSON array of the entry texts; a page with no log file prints nothing and exits 0. — evidence: the same `go test` invocation exits 0 and lists the named cases; the test asserts the 20 printed lines and the JSON array.
- [ ] **AC4 — `log move` honours the switches and the dry run.** On a vault fixture with one topic page, one goal page and one task page each holding a dated entry in its `# Progress` section: with no `log` config block `vault-cli log move` moves nothing; with `log.move.topics: true` only the topic page's entry moves; with `log.move.goals: true` only the goal page's; with `log.move.tasks: true` only the task page's; a page that cannot be parsed prints `skipped <page name>: <reason>` and stays unchanged; `vault-cli log move --dry-run` prints every entry it would move and writes no file. — evidence: the same `go test` invocation exits 0 and lists the named cases; the test asserts which log files exist, the page bytes after each run and the printed skip line.
- [ ] **AC5 — the vault pin carries the log operations.** `go.mod` requires `github.com/bborbe/vault` v0.9.0 (the release that carries the log operations), the log operation symbols resolve, and `go build ./...` exits 0. — evidence: `grep -n 'github.com/bborbe/vault v0.9.0' go.mod` prints the line, `go doc github.com/bborbe/vault/pkg/ops LogAppender` exits 0, and `go build ./...` exits 0.
- [ ] **AC6 — docs and changelog.** `README.md` names the `log append`, `log tail` and `log move` commands and `CHANGELOG.md` carries an `## Unreleased` bullet describing them. — evidence: `grep -c 'log append' README.md` ≥ 1, `grep -c 'log tail' README.md` ≥ 1, `grep -c 'log move' README.md` ≥ 1, and `awk '/^## /{sec=$0} /log (append|tail|move)/{print sec}' CHANGELOG.md | sort -u` prints exactly `## Unreleased`.
- [ ] **AC7 — precommit green.** `make precommit` exits 0. — evidence: exit code 0.

## Verification

### Container-executable (runs inside the YOLO container at prompt time)

- `make precommit` — lint, format, tests, checks
- `go test ./pkg/cli -run TestSuite -ginkgo.focus="Log " -ginkgo.v` — lists the named log cases
- `go build ./...` — the pinned vault release builds

### Operator-executable (runs on the host after PR merge / release)

- `vault-cli log append "<page>" --text "<text>"` on a real page, then `vault-cli log tail "<page>" -n 5` shows the entry
- `vault-cli log move --dry-run` on `23 Topics/Development Pipeline Throughput.md` lists its entries and changes nothing

## Desired Behavior

1. **`log append <page> --text <text>`.** Resolves the page, appends one entry to its log file (creating it when missing), leaves the log link on the page, prints the log path (JSON: `{"path": "..."}`).
2. **`log tail <page> [-n N]`.** Resolves the page, prints the newest N entries (default 20) oldest to newest, one per line; `--output json` prints a JSON array; a missing log file prints nothing and exits 0.
3. **`log move [--dry-run]`.** For each page type switched on in the vault config, moves the dated entries of the pages' `# Progress` sections into their log files; `--dry-run` prints each entry it would move (page name and entry text) and writes nothing; a skipped page prints `skipped <page name>: <reason>`.
4. **Page resolution.** A page name resolves across the vault's `topics_dir`, `goals_dir` and `tasks_dir`; zero matches is an error naming the name; two matches is an error naming both paths.

## Constraints

- The `log` command group follows the existing Cobra shape of `vault-cli <noun> <verb>` and honours `--vault`, `--output plain|json` and `--config`.
- The log operations are called from `github.com/bborbe/vault/pkg/ops`; no log file format or path logic is re-implemented in `vault-cli`.
- The existing `pkg/cli` tests stay green and `go test ./...` exits 0.
- No config file in this change sets `log.move` true.

## Failure Modes

| Trigger | Expected behavior | Detection | Recovery |
|---|---|---|---|
| Page name not found | exit non-zero, message names the name | stderr text | pass an existing page name |
| Page name in two folders | exit non-zero, message names both paths | stderr text | rename the page so its name is unique |
| Log file missing on `tail` | prints nothing, exit 0 | empty output | — |
| Move skipped a page | `skipped <page name>: <reason>` printed | stdout line | fix the page, rerun |
| Log file or page write fails | exit non-zero, error names the path | stderr text | fix permissions or free space, rerun |
| Dry run | no file written | `git status` unchanged | — |

## Security / Abuse Cases

- The command writes inside the vault path only; the page name is resolved to an existing page file and a name with `/` or `..` is refused by the library's log path rule.
- No mutating git command runs in the vault; files are written in place and the vault's scheduled sync commits them.

## Suggested Decomposition

Prompts should be generated in this order — each row is a single prompt with a clear scope.

| # | Prompt focus | Covers DBs | Covers ACs | Depends on |
|---|---|---|---|---|
| 1 | Pin the vault release and add the `log` command group: `append`, `tail`, `move` with `--dry-run`, page resolution and tests | 1, 2, 3, 4 | AC1, AC2, AC3, AC4, AC5 | — |
| 2 | Docs, changelog and precommit | — | AC6, AC7 | prompt 1 |

## Do-Nothing Option

Without the `log` commands every agent keeps writing entries onto pages and the pages keep growing; the library operations would exist with no caller.
