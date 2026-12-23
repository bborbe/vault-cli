---
status: draft
---

## Summary

- vault-cli gains a per-vault archive setting on the vault entry: whether archiving is on and after how many days a finished page may move; off by default, an absent block means off.
- A new cleanup command moves finished task pages into a dated subfolder of the tasks folder: completed or aborted for longer than the setting, status already committed, no live lock, every declared goal finished, filename unchanged. Each move is one guarded commit; a dry run prints the plan and writes nothing.
- vault-cli reads archived pages where it counts or lists tasks: a list option for archived pages, goal task link sync, a name or identifier collision check before creating a task, and moving a page back to the live folder before reopening it.
- Precondition for switching any vault on: the vault-api archive-aware index and every tool fix the compatibility check names are released and deployed first. This change ships no vault with archiving enabled.

## Problem

The agent vault holds 40,496 task files in one folder and the personal vault's `25 Tasks` holds 17,010 pages (14,145 finished); about 333 tasks finish per day. Every commit stores a folder list for that whole folder (1,745 KB for the agent vault; 1.5 MB raw for the personal one). The design (`[[Lock Inside the Task File and Archive for Finished Tasks]]` § 8) moves finished pages into dated subfolders so the live folder and the stored tree stay small while the complete history stays in the same repository.

vault-cli has no archive setting and no cleanup command. It also misses archived pages in places that matter once pages move:

- `task list` lists one folder; `gtlKnownStems` in `pkg/ops/goal_task_link_sync.go` reads `os.ReadDir(tasksPath)` of the top folder only, so `sync-task-links --goal` and `--sync-boxes` miss an archived task that declares the goal.
- `agents/task-creator.md` step 10 checks for a filename collision only in the live folder, so creating a task whose archived page has the same name would write a second page.
- `storage.ReadTask` finds an archived page (its walk is recursive) and a write (`task set`, `task update`, …) would write the page in place inside `archive/`, so work would happen on an archived page.

## Goal

- A vault whose config has no `archive` block behaves exactly as today: nothing is moved and no command changes output.
- `vault-cli archive cleanup` moves only eligible pages, each with one guarded commit that a second runner cannot repeat, and a `--dry-run` that prints the same plan without writing.
- vault-cli lists archived pages on request, counts them in goal task link sync, refuses to create a task whose name or identifier already exists in the archive, and moves an archived page back to the live folder before reopening it.

## Non-goals

- Switching archiving on for any vault: that is an operator decision per vault, after the vault-api and tool rollout; no config file in this change sets `archive.enabled: true`.
- Seibert vaults.
- The vault-api archive-aware index, the git-rest lock path, and tool fixes in other repositories.
- Making pushes fast (the design measured only a small push-time gain).
- Archiving goals, topics, objectives or decision records.
- A background daemon or schedule inside vault-cli: the runner is an external schedule (launchd job on the Mac, one scheduled job on nuke prod for the agent vault).

## Assumptions

- **Precondition:** the vault-api archive-aware index (identifier lookup, get, reopen with move-back, fail-closed 503 while the archive is not scanned) and every tool fix the compatibility check names are released and deployed before any vault is switched on. Until then every vault stays `archive`-absent.
- The vault being cleaned is a git checkout with a remote `origin`; the command runs `git` from the CLI on that checkout. The runner's checkout is clean (no uncommitted changes under `tasks_dir`).
- The finish instant of a page is its `completed_date` frontmatter (date-only `YYYY-MM-DD` or RFC3339) when present and parseable; otherwise the commit date (UTC) of the last commit touching the page.
- The archive date folder is the finish instant's date: `archive/YYYY/MM/DD/`. The page's base filename does not change.
- "Goal finished" means every goal in the task's `goals:` frontmatter has status `completed` or `aborted`. A declared goal file that is missing or unreadable is not finished. A task with no `goals:` moves on its own status.
- A live lock is `lock_id` non-empty and either `lock_valid_until` missing/unparseable or `lock_valid_until` plus the 2-minute clock margin not before now (`lock_valid_until + 2m >= now`); the margin is the design's § 3 rule.
- "More than `after_days`" is strict: a page finished exactly `after_days` days ago is not moved; one second older is.
- `after_days` is a positive integer; `enabled: true` without a positive `after_days` is a config validation error naming the field.
- vault-cli writes ordinary edits in the working tree and leaves committing to the vault's sync; only `archive cleanup` commits, and only its own single move per page.

## Acceptance Criteria

- [ ] **Config is off unless a vault sets it.** Loading a vault entry with no `archive` block yields archiving off; with `archive: {enabled: true, after_days: 7}` it loads enabled with 7; with `enabled: true` and no `after_days` (or `after_days: 0`) loading fails with an error naming `after_days`. `vault-cli archive cleanup --vault <v>` on a vault with no `archive` block prints `archive: disabled` (JSON: `"enabled": false`) and exits 0, with `git status --porcelain` empty and `git log` unchanged. — evidence: `go test ./pkg/config ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v` lists the named cases and the command output line.
- [ ] **One test per move rule.** A fixture vault (throwaway temp folder, local bare remote) drives `archive cleanup` with `after_days: 7` and asserts, per case: (a) completed 8 days ago with a completed goal — moved to `25 Tasks/archive/<finish-date>/<name>.md`, same filename, content byte-identical, working tree clean, one new commit; (b) completed 6 days ago — not moved; (c) completed exactly 7 days ago — not moved; (d) aborted 8 days ago with an aborted goal — moved; (e) `in_progress` 30 days old — not moved; (f) `hold` 30 days old — not moved; (g) completed 8 days ago with a goal `in_progress` — not moved; (h) completed 8 days ago whose declared goal file is missing — not moved; (i) completed 8 days ago with `lock_id` set and `lock_valid_until` one hour in the future — not moved; (j) completed 8 days ago with `lock_id` set and `lock_valid_until` unparseable — not moved; (k) completed 8 days ago with `lock_valid_until` two hours in the past — moved; (l) completed 8 days ago with no goals — moved; (m) a dirty tasks directory (uncommitted edit to a task file) — the command refuses with a non-zero exit naming the dirty path and moves nothing. `--dry-run` on the (a) fixture prints `would move <name> -> archive/<date>/<name>.md`, exits 0, moves no file and creates no commit. — evidence: the same `go test` invocation lists every named case and asserts file locations, byte equality and commit counts.
- [ ] **A move is one guarded commit and a second runner cannot repeat it.** With a local bare remote and two checkouts of the vault, runner 1 moves an eligible page: exactly one new commit on the remote, its diff renames the live path to the archive path, the filename is unchanged. Runner 2, still at the old head, runs the same command: its push is rejected, it re-fetches, sees the page is no longer in the live folder, skips it, and exits 0; the remote ends with exactly one archive copy and no live copy, and no force-push appears (`git reflog` / the push is a plain fast-forward). — evidence: the same `go test` invocation lists the named case; the test asserts `git log --oneline origin/master` count and the final file list.
- [ ] **`task list --archived` lists archived pages and the default list does not.** On a fixture with one live and one archived page, `vault-cli task list --vault <v>` lists only the live page; `vault-cli task list --archived --vault <v>` lists the archived page with every field a live row carries, and `--output json` carries its archive path. — evidence: the same `go test` invocation lists the named case and asserts both outputs.
- [ ] **Goal task link sync reads archived pages.** On a fixture where an archived task declares goal G and G's `# Tasks` carries its row unticked, `vault-cli sync-task-links --sync-boxes --vault <v>` ticks the row and reports the archived task in `tasks_examined`; `sync-task-links --goal G --vault <v>` finds the archived task as a target. — evidence: the same `go test` invocation lists the named case and asserts the goal file row and the result count.
- [ ] **Create collision check and move-back on reopen.** `vault-cli task check-name <name> --vault <v>` exits non-zero and prints the existing path when the name exists live or in `archive/`, and exits 0 when free; `agents/task-creator.md` step 10 runs `vault-cli task check-name` before writing. `vault-cli task set <archived-name> status in_progress --vault <v>` moves the file from `archive/YYYY/MM/DD/<name>.md` to `<tasks_dir>/<name>.md` and writes the new status there; afterwards `find <vault> -name '<name>.md'` prints exactly one line, the live path, and the archive path is gone. — evidence: the same `go test` invocation lists the named cases; `grep -c 'vault-cli task check-name' agents/task-creator.md` prints ≥ 1 inside step 10.
- [ ] **Nothing is switched on and the repo gates pass.** No config or example in the repo sets `archive.enabled: true`; `README.md` and the `archive cleanup` help state the precondition in a sentence naming both `vault-api` and `deployed before` switching a vault on; `docs/archive.md` documents the archive layout `<tasks_dir>/archive/YYYY/MM/DD/<name>.md` and the eligibility rules; `make precommit` exits 0; `CHANGELOG.md` carries a bullet under `## Unreleased`. — evidence: `! grep -rn 'enabled: true' config.yaml.example docs/ README.md`; `grep -c 'vault-api' README.md` ≥ 1 and `grep -c 'deployed before' README.md` ≥ 1; `grep -c 'archive/YYYY/MM/DD' docs/archive.md` ≥ 1; `make precommit` exit code 0; `awk '/^## /{sec=$0} /archiv/{print sec}' CHANGELOG.md` prints `## Unreleased`.

## Verification

### Container-executable (runs inside the YOLO container at prompt time)

- `make precommit` — lint, format, generate, tests, checks
- `go test ./pkg/config ./pkg/ops ./pkg/storage -run TestSuite -ginkgo.focus=Archive -ginkgo.v`
- `go test ./pkg/cli -run TestSuite -ginkgo.focus=Archive -ginkgo.v`
- `grep -c 'vault-cli task check-name' agents/task-creator.md` — ≥ 1
- `grep -c 'archive/YYYY/MM/DD' docs/archive.md` — ≥ 1
- `awk '/^## /{sec=$0} /archiv/{print sec}' CHANGELOG.md` — prints `## Unreleased`

### Operator-executable (runs on the host after PR merge / release)

- On a throwaway vault copy with `archive: {enabled: true, after_days: 7}` in a temporary config, run the released binary's `archive cleanup --dry-run`, then `archive cleanup`, then `task list --archived`.

## Desired Behavior

1. **Setting.** A vault entry accepts `archive: {enabled: <bool>, after_days: <int>}`. No `archive` block, or `enabled: false`, means off. `enabled: true` requires `after_days >= 1`; otherwise config loading fails with an error naming `after_days`. Existing configs load unchanged and `config list --output json` carries the block when present.
2. **Command.** `vault-cli archive cleanup [--vault NAME] [--dry-run] [--output json]`. On a vault with archiving off it prints `archive: disabled` (JSON `enabled: false`) and exits 0 without touching the repository. On a vault that is not a git checkout or whose working tree has uncommitted changes under `tasks_dir`, it exits non-zero naming the dirty paths and moves nothing.
3. **Eligibility.** A page in the top folder of `tasks_dir` is eligible when all hold on the snapshot read from the fetched remote head: status is `completed` or `aborted`; the finish instant is more than `after_days` before now; it has no live lock (`lock_id` non-empty and `lock_valid_until` missing/unparseable or `lock_valid_until + 2m >= now`); every goal in its `goals:` frontmatter has status `completed` or `aborted` in the same snapshot (a missing or unreadable goal is not finished; no goals means no wait). Pages already under `archive/` are never candidates.
4. **Move and commit.** For each eligible page the command fetches `origin`, re-reads the page at the fetched head and re-checks eligibility, moves the file to `<tasks_dir>/archive/<finish-date YYYY/MM/DD>/<name>.md` (filename unchanged, content byte-identical), commits that single move with a message starting `archive: move <name>`, and pushes the branch with a plain fast-forward push. A rejected push (non-fast-forward) resets the local commit, re-fetches, re-checks eligibility and skips the page when it has already moved or is no longer eligible; it retries a page at most 2 times, then skips it and reports the reason. It never merges and never force-pushes. Two runners therefore end with one archive copy and one move commit.
5. **Dry run and output.** `--dry-run` prints one `would move <name> -> archive/YYYY/MM/DD/<name>.md` line per eligible page and a count, writes no file and creates no commit. A real run prints one line per moved or skipped page (skips name the reason) and a summary count. `--output json` returns the same list as a structured object.
6. **Archived listing.** `vault-cli task list --archived` lists pages found under `<tasks_dir>/archive/**` with the same fields as the live list; the default `task list` excludes them. The default list output is byte-identical to today for a vault with archived pages.
7. **Goal task link sync.** `sync-task-links` (`--sync-boxes` and `--goal`) finds tasks under `<tasks_dir>/archive/` too: an archived task declaring the goal is examined and its goal-side `# Tasks` row is kept ticked.
8. **Create collision and move-back on reopen.** `vault-cli task check-name <name>` checks the live folder and the archive for a page of that name or `task_identifier`; a hit prints the existing path and exits non-zero, a miss exits 0; `agents/task-creator.md` step 10 calls it before writing. Any vault-cli write to a task whose file is under `archive/` (`task set` moving the status off terminal, `task approve`, `task update`, field writes) moves the file back to `<tasks_dir>/<name>.md` first and then writes the live file, leaving exactly one copy at the live path.

## Constraints

- `pkg/ops` stays a library layer (structured results, no stdout); output formatting stays in `pkg/cli`.
- The config change is additive: `config.Vault` gains an optional `Archive` field; no existing field changes; an absent block means off.
- Only `archive cleanup` commits; every other vault-cli command keeps writing the working tree and leaving the commit to the vault's sync.
- The cleanup command calls the `git` CLI on the vault checkout; it adds no Go git library dependency and no network API client.
- The archive path shape is `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`; the filename never changes; page content is never rewritten by the move. The archive layout and the eligibility rules are documented in `docs/archive.md` in the repo and referenced from the command help.
- No config in this change enables archiving; no real vault is touched by tests; tests use temp directories with a local bare remote.
- The lock fields (`lock_id`, `lock_valid_until`) are read only; vault-cli never writes them.
- `CHANGELOG.md` bullet under `## Unreleased`; README and the command help carry the precondition.

## Failure Modes

| Trigger | Expected behavior | Recovery |
|---|---|---|
| Vault has no `archive` block or `enabled: false` | Prints `archive: disabled`, exit 0, no write | Set the block on the vault entry |
| `enabled: true` with missing/zero `after_days` | Config load fails naming `after_days` | Set a positive `after_days` |
| Working tree dirty under `tasks_dir` | Command refuses, non-zero, names dirty paths, moves nothing | Commit or discard the change, re-run |
| Page finished ≤ `after_days` ago | Not moved | Wait until older than `after_days` |
| Page has a live lock (future `lock_valid_until` or unparseable) | Not moved | Wait until the lock ends, or the lock is cleared |
| A declared goal is not terminal or its file is missing | Not moved | Finish the goal or fix the link |
| Push rejected because the remote moved | Local commit reset, re-fetch, re-check; skip if already moved or ineligible; at most 2 retries per page | None |
| Second runner after the first moved the page | Page not in the live folder → skip, exit 0 | None |
| git fetch or push unavailable | Command exits non-zero naming the git error; the local move commit is reset to the remote head; no file is left moved locally | Re-run when git answers |
| Crash after the local move commit, before the push | The commit is local only; the next run starts from the remote head (`git reset --hard origin/<branch>` on a clean tree), the remote still has the page live and eligible, and the move is redone | Re-run the command |
| Finish instant is date-only vs commit date | `completed_date` date-only uses that calendar date as written; the commit-date fallback uses the commit date in UTC | None |
| `--dry-run` | Prints the plan, writes nothing, no commit | None |
| Reopen of an archived task via vault-cli | Page moved back to the live folder, then written; one copy live | None |

## Security / Abuse

- **Attacker-controllable input:** task page frontmatter and filenames. The command moves files only inside the vault's configured `tasks_dir`, keeps the base filename unchanged and rejects any path outside it; git arguments are passed as literal argv, never through a shell.
- **Trust boundaries:** the vault checkout and its remote are the only targets; no credentials are read or written by the command (git uses the checkout's own configuration).
- **What can hang or retry forever:** git fetch/push are bounded by the command's context; a rejected push is retried at most 2 times per page, then the page is skipped.
- **What must be validated:** `after_days`, the archive path shape, and the re-check at the fetched head before each commit and push.

## Suggested Decomposition

| # | Prompt focus | Covers DBs | Covers ACs | Depends on |
|---|---|---|---|---|
| 1 | `archive` config field + validation + `archive cleanup` skeleton: disabled refusal, dirty-tree refusal, `--dry-run` | 1, 2 | 1, 7 (config half) | — |
| 2 | Eligibility rules + guarded single-commit move + push-rejection re-check + two-runner test | 3, 4, 5 | 2, 3 | prompt 1 |
| 3 | `task list --archived` and recursive goal task link sync | 6, 7 | 4, 5 | — |
| 4 | `task check-name` collision check, task-creator agent step 10, move-back on reopen in task writes | 8 | 6 | — |
| 5 | README, command help precondition text, `## Unreleased` CHANGELOG bullet | — | 7 | prompts 1-4 |

Rationale: prompt 1 establishes the config and command shell; prompt 2 is the move mechanics that AC 2, AC 3 and the race guard depend on; prompt 3 and prompt 4 are independent read/write fixes; prompt 5 closes the docs and changelog.

## Do-Nothing Option

The agent vault keeps 40,496 pages in one folder and every commit stores the whole folder list; the personal vault keeps 17,010 pages in `25 Tasks`. Moving pages by hand would break goal task link sync, create duplicate pages for archived names, and let writes land inside `archive/`.
