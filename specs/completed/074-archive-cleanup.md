---
status: completed
approved: "2026-12-23T21:10:32Z"
generating: "2026-12-23T21:32:54Z"
prompted: "2026-12-23T21:32:54Z"
verifying: "2026-12-24T12:41:50Z"
completed: "2026-12-24T12:41:57Z"
branch: dark-factory/archive-cleanup
task: 54b2c11c-1cb5-5ebe-8e7c-ce33000d94d6
---

## Summary

- vault-cli gains a per-vault archive setting on the vault entry: whether archiving is on and after how many days a finished page may move; off by default, an absent block means off.
- A new cleanup command moves finished task pages into a dated subfolder of the tasks folder: completed or aborted for longer than the setting, status already committed, no live lock, every declared goal finished, no recurring key, not named by an open task, goal or topic in `blocked_by` or `goals` (operator, 2026-12-24, card b137b7244bd18a5bd390f7de736d7c19), filename unchanged. Moves are batched into few guarded commits; a dry run prints the plan and writes nothing.
- The command works in its own cache clone, never in the operator's checkout: uncommitted edits and unpushed commits in the vault checkout are never touched, and the checkout gets the moves through its normal pull.
- vault-cli reads archived pages where it counts or lists tasks: a list option for archived pages, goal task link sync, a name or identifier collision check before creating a task, and moving a page back to the live folder before reopening it.
- Precondition for switching any vault on: the vault-api archive-aware index and every tool fix the compatibility check names are released and deployed first. This change ships no vault with archiving enabled.

## Problem

The agent vault holds 40,496 task files in one folder and the personal vault's `25 Tasks` holds 17,010 pages (14,145 finished); about 333 tasks finish per day. Every commit stores a folder list for that whole folder (1,745 KB for the agent vault; 1.5 MB raw for the personal one). The design (`[[Lock Inside the Task File and Archive for Finished Tasks]]` § 8) moves finished pages into dated subfolders so the live folder and the stored tree stay small while the complete history stays in the same repository.

vault-cli has no archive setting and no cleanup command. It also misses archived pages in places that matter once pages move:

- `task list` lists one folder; `gtlKnownStems` in `pkg/ops/goal_task_link_sync.go` reads `os.ReadDir(tasksPath)` of the top folder only, so `sync-task-links --goal` and `--sync-boxes` miss an archived task that declares the goal.
- `agents/task-creator.md` step 10 checks for a filename collision only in the live folder, so creating a task whose archived page has the same name would write a second page.
- `storage.ReadTask` finds an archived page (its walk is recursive) and a write (`task set`, `task update`, …) would write the page in place inside `archive/`, so work would happen on an archived page.

The cleanup scale is large: private-personal has about 14,000 finished pages and the agent vault tens of thousands, while a push takes 5 to 10 seconds and competes with lock commits. One commit and push per page is days of pushes; the move must batch.

## Goal

- A vault whose config has no `archive` block behaves exactly as today: nothing is moved and no command changes output.
- `vault-cli archive cleanup` moves only eligible pages, in batches of one guarded commit each, without ever writing to the vault's own checkout, and a `--dry-run` prints the same plan without writing.
- vault-cli lists archived pages on request, counts them in goal task link sync, refuses to create a task whose name or identifier already exists in the archive, and moves an archived page back to the live folder before reopening it.

## Non-goals

- Switching archiving on for any vault: that is an operator decision per vault, after the vault-api and tool rollout; no config file in this change sets `archive.enabled: true`.
- Seibert vaults.
- The vault-api archive-aware index, the git-rest lock path, and tool fixes in other repositories.
- Making pushes fast (the design measured only a small push-time gain).
- Archiving goals, topics, objectives or decision records.
- A background daemon or schedule inside vault-cli: the runner is an external schedule (launchd job on the Mac, one scheduled job on nuke prod for the agent vault).

## Acceptance Criteria

- [ ] **Config is off unless a vault sets it.** Loading a vault entry with no `archive` block yields archiving off; with `archive: {enabled: true, after_days: 7}` it loads enabled with 7; with `enabled: true` and no `after_days` (or `after_days: 0`) loading fails with an error naming `after_days`. `vault-cli archive cleanup --vault <v>` on a vault with no `archive` block prints `archive: disabled` (JSON: `"enabled": false`) and exits 0, with `git status --porcelain` empty and `git log` unchanged. — evidence: `go test ./pkg/config ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v` lists the named cases and the command output line.
- [ ] **One test per move rule.** A fixture vault (throwaway temp folder, local bare remote) drives `archive cleanup` with `after_days: 7` and asserts, per case: (a) completed 8 days ago with a completed goal — moved to `25 Tasks/archive/<finish-date>/<name>.md`, same filename, content byte-identical; (b) completed 6 days ago — not moved; (c) completed exactly 7 days ago — not moved; (d) aborted 8 days ago with an aborted goal — moved; (e) `in_progress` 30 days old — not moved; (f) `hold` 30 days old — not moved; (g) completed 8 days ago with a goal `in_progress` — not moved; (h) completed 8 days ago whose declared goal file is missing — not moved; (i) completed 8 days ago with `lock_id` set and `lock_valid_until` one hour in the future — not moved; (j) completed 8 days ago with `lock_id` set and `lock_valid_until` unparseable — not moved; (k) completed 8 days ago with `lock_valid_until` two hours in the past — moved; (l) completed 8 days ago with no goals — moved; (m) completed 30 days ago with a non-empty `recurring:` key — not moved; (n) a page with no `completed_date` whose status was set to `completed` by a commit 8 days ago and which was edited again 2 days ago — moved into the folder of the 8-day-old status-setting commit date; (o) a page with no `completed_date` that was added already terminal (no earlier non-terminal version in history) — its finish instant is the newest commit touching it, and it moves when that is older than `after_days`; (p) a fixture with 1,000 finished pages without `completed_date` is read in one `git log` pass (plus one batched `git cat-file --batch`) and completes in a few seconds. `--dry-run` on the (a) fixture prints `would move <name> -> archive/<date>/<name>.md`, exits 0, moves no file and creates no commit. — evidence: the same `go test` invocation lists every named case and asserts file locations and byte equality.
- [ ] **A page named by an open page stays in place (operator, 2026-12-24, card b137b7244bd18a5bd390f7de736d7c19).** A page that is eligible by every other rule stays live, and is reported as kept with its reason (`kept <name>: <reason>`, JSON `kept`, and it does not make the run exit 1), while any open task, goal or topic names it in `blocked_by` or `goals`: (a) a blocker of an open task; (b) a parent goal of an open task; (c) the same link written with a path or alias (`[[25 Tasks/<name>|<alias>]]`) keeps it too; (d) a referrer in another folder (an open goal under `goals_dir` or an open topic under `topics_dir`) keeps it too; (e) the same reference from a finished task (status `completed` or `aborted`) does not keep it and the page moves. The referenced names are computed once for the run from the live pages, not per page. — evidence: `go test ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v` lists the named cases and asserts the kept reason, the untouched live file and the move in (e).
- [ ] **A lock taken after the snapshot blocks the move.** A finished page with no lock is committed to the remote while `archive cleanup` is between its snapshot and its push: the push is rejected, the runner refetches and re-evaluates, the page stays live with its lock and the run reports 0 moved. — evidence: `go test ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v` lists the named case and asserts the page's live path and lock content.
- [ ] **The vault's own checkout is never modified.** A fixture vault checkout holds uncommitted edits inside `tasks_dir`, uncommitted edits outside it (a goal file), and one local commit not yet pushed; the remote has eligible pages. Running `archive cleanup` (including a run whose first push is rejected) leaves the checkout's `git status --porcelain`, `git log`, and every edited file's content identical before and after; the checkout sees the moves only after a pull. No `git reset`, `git checkout` or `git clean` is run in the vault path (asserted by recording the git invocations). — evidence: the same `go test` invocation lists the named case and logs the before/after `git status` and file hashes.
- [ ] **A batch is one guarded commit and a second runner cannot repeat it.** With a local bare remote and two runners working in their own cache clones: runner 1 moves an eligible batch in exactly one new commit on the remote whose diff renames each live path to its archive path with the filename unchanged; runner 2, working from the old head, has its push rejected, re-fetches, re-checks every page of its batch, skips the pages runner 1 moved, and exits 0; the remote ends with one archive copy per page and no live copy, the checkout sees the moved pages after a pull, and the history shows plain fast-forward pushes (no force-push). — evidence: the same `go test` invocation lists the named case and asserts `git log --oneline origin/master` count, the final file list and the post-pull file list in the checkout.
- [ ] **A permanently rejecting remote stops after the attempt limit and reports the page.** With a remote whose push hook rejects every push, a run over one eligible page attempts the push at most 5 times by default (and with `--max-attempts 2` at most 2), leaves the page live and the archive empty, prints a skipped line naming the page and the reason (`push rejected after <n> attempts`), prints `attempts=<n>` in the summary, and exits 1; a run with no failed pushes exits 0. — evidence: the same `go test` invocation lists the named case and logs the attempt counts (`5`, `2`), the live path and the exit code it asserted.
- [ ] **Batch caps are enforced.** A fixture with 30 eligible pages run with `--max-pages-per-run 10` moves exactly 10 pages (20 remain live) and makes one commit; a run with 1,000 eligible pages and the default `--max-pages-per-commit 200` makes commits of at most 200 renames each (asserted from `git show --name-status` per commit: `R` lines ≤ 200) and at least 5 commits. — evidence: the same `go test` invocation lists the named case and logs the per-commit rename counts it asserted.
- [ ] **Scale: 1,000 eligible pages in a 40,000-page fixture.** A fixture with 40,000 task pages of which 1,000 are eligible, with `after_days: 7` and the default flags, is moved by one run: all 1,000 end under `archive/`, the run makes at most 5 pushes and no commit carries more than 200 renames, prints `moved=1000 pushes=<n> attempts=<n> elapsed=<s>`, and invokes `git log` at most 1 time for the last-commit-date fallback. — evidence: `go test ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v` prints the `moved=1000 pushes=` line and the test fails if pushes exceed 5, a commit exceeds 200 renames, or `git log` is invoked more than once for the fallback.
- [ ] **`task list --archived` lists archived pages and the default list does not.** On a fixture with one live and one archived page, `vault-cli task list --vault <v>` lists only the live page; `vault-cli task list --archived --vault <v>` lists the archived page with every field a live row carries, and `--output json` carries its archive path. — evidence: the same `go test` invocation lists the named case and asserts both outputs.
- [ ] **Goal task link sync reads archived pages.** On a fixture where an archived task declares goal G and G's `# Tasks` carries its row unticked, `vault-cli sync-task-links --sync-boxes --vault <v>` ticks the row and reports the archived task in `tasks_examined`; `sync-task-links --goal G --vault <v>` finds the archived task as a target. — evidence: the same `go test` invocation lists the named case and asserts the goal file row and the result count.
- [ ] **Create collision check and move-back on reopen.** `vault-cli task check-name <name> --vault <v>` exits non-zero and prints the existing path when the name exists live or in `archive/`, and exits 0 when free; `agents/task-creator.md` step 10 runs `vault-cli task check-name` before writing. `vault-cli task set <archived-name> status in_progress --vault <v>` moves the file from `archive/YYYY/MM/DD/<name>.md` to `<tasks_dir>/<name>.md` and writes the new status there; afterwards `find <vault> -name '<name>.md'` prints exactly one line, the live path, and the archive path is gone. — evidence: the same `go test` invocation lists the named cases; `grep -c 'vault-cli task check-name' agents/task-creator.md` prints ≥ 1 inside step 10.
- [ ] **Nothing is switched on and the repo gates pass.** No config or example in the repo sets `archive.enabled: true`; `README.md` and the `archive cleanup` help state the precondition in a sentence naming both `vault-api` and `deployed before` switching a vault on; `docs/archive.md` documents the archive layout `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`, the eligibility rules, and that the agent vault is switched on only after a measurement on a copy; `make precommit` exits 0; `CHANGELOG.md` carries a bullet under `## Unreleased`. — evidence: `! grep -rn 'enabled: true' config.yaml.example docs/ README.md`; `grep -c 'vault-api' README.md` ≥ 1 and `grep -c 'deployed before' README.md` ≥ 1; `grep -c 'archive/YYYY/MM/DD' docs/archive.md` ≥ 1 and `grep -c 'measurement on a copy' docs/archive.md` ≥ 1; `make precommit` exit code 0; `awk '/^## /{sec=$0} /archiv/{print sec}' CHANGELOG.md` prints `## Unreleased`.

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
2. **Command and flags.** `vault-cli archive cleanup [--vault NAME] [--dry-run] [--output json] [--max-pages-per-commit N] [--max-pages-per-run N] [--max-attempts N]`; defaults: 200 pages per commit, 1000 pages per run, 5 push attempts per batch. On a vault with archiving off it prints `archive: disabled` (JSON `enabled: false`) and exits 0 without touching any repository.
3. **Own cache clone, never the vault checkout.** The command never runs a mutating git command in the vault's checkout. It reads the remote URL from the checkout (read-only) and works in its own bare clone under a cache directory (`$XDG_CACHE_HOME/vault-cli/archive/<vault-name>`, default `~/.cache/vault-cli/archive/<vault-name>`): fetch the remote head, read the tree and the pages there, build commits with git plumbing against a temporary index (no working-tree checkout of the 40,000-page tree), push. The vault checkout receives the moves through its normal pull; the command never runs `reset`, `checkout`, `clean` or any other write in the vault path, and uncommitted edits and unpushed local commits there are untouched.
4. **Eligibility.** A page at the top of `tasks_dir` on the fetched remote head is eligible when all hold: status is `completed` or `aborted`; the finish instant is more than `after_days` before now; it has no live lock (`lock_id` non-empty and `lock_valid_until` missing/unparseable or `lock_valid_until + 2m >= now`); every goal in its `goals:` frontmatter has status `completed` or `aborted` in the same snapshot (a missing or unreadable goal is not finished; no goals means no wait); its `recurring:` key is absent or empty (recurring tasks reschedule and are never archived); and no open task, goal or topic names it in `blocked_by` or `goals` (operator, 2026-12-24, card b137b7244bd18a5bd390f7de736d7c19). A referrer is open unless its status is `completed` or `aborted`; links are normalised for brackets, alias, heading, path prefix and `.md`; referrers are the live top-level tasks, the goals under `goals_dir` and the topics under `topics_dir`, read once per run from the fetched snapshot. A page kept by this rule stays live and is reported as `kept <name>: <reason>` (JSON `kept`) without making the run exit 1. A live lock is also re-checked immediately before the move commit: a lock taken after the snapshot commits lock fields to the page, so the guarded fast-forward push is rejected, the runner refetches and re-evaluates the page, sees the live lock and leaves the page live (a moved page is no longer listed as locked in vault-api, so the mover is the guard). Pages already under `archive/` are never candidates. The finish instant is, in order: (1) the page's `completed_date` frontmatter when present and parseable (a date-only value uses that calendar date as written, midnight UTC); (2) otherwise the commit that set the page's final terminal status — walking the fetched history newest-first for that path, the first commit whose new blob has the terminal status and whose parent's blob (or absent file) did not; (3) otherwise the newest commit touching the page. Steps (2) and (3) are read in one pass over the fetched history — one `git log --format=commit:%ct --raw --no-renames <head> -- <tasks_dir>` walk plus one batched `git cat-file --batch` over the blob shas it reports, never one `git log` per page — and use commit dates in UTC.
5. **Batched guarded commits.** One run selects up to `--max-pages-per-run` eligible pages and splits them into batches of up to `--max-pages-per-commit`. Each batch is one commit on the fetched head: every page is re-checked at the fetched head before the commit is built, then the tree is built with plumbing (no checkout) moving each live path to `<tasks_dir>/archive/<finish-date YYYY/MM/DD>/<name>.md` (filename unchanged, content byte-identical), committed with a message starting `archive: move` and the page count, and pushed as a plain fast-forward push. A rejected push (non-fast-forward) re-fetches, re-checks every page of the batch, drops pages that are no longer eligible or already moved, rebuilds the commit from the new head and retries after a random wait (100 ms base doubling with jitter, at most `--max-attempts` attempts, default 5); a page still unplaceable after that many attempts is skipped and reported, and the run exits 1 (a run with no failed pushes exits 0). It never merges and never force-pushes. Two runners therefore end with one archive copy per page.
6. **Dry run and output.** `--dry-run` prints one `would move <name> -> archive/YYYY/MM/DD/<name>.md` line per eligible page and a count, writes no file, creates no commit and pushes nothing. A real run prints a summary with pages moved, pushes made, push attempts and elapsed time (`moved=<n> pushes=<n> attempts=<n> elapsed=<s>`) plus one line per skipped page naming the reason. `--output json` returns the same data as a structured object.
7. **Archived listing.** `vault-cli task list --archived` lists pages found under `<tasks_dir>/archive/**` with the same fields as the live list; the default `task list` excludes them. The default list output is byte-identical to today for a vault with archived pages.
8. **Goal task link sync.** `sync-task-links` (`--sync-boxes` and `--goal`) finds tasks under `<tasks_dir>/archive/` too: an archived task declaring the goal is examined and its goal-side `# Tasks` row is kept ticked.
9. **Create collision and move-back on reopen.** `vault-cli task check-name <name>` checks the live folder and the archive for a page of that name or `task_identifier`; a hit prints the existing path and exits non-zero, a miss exits 0; `agents/task-creator.md` step 10 calls it before writing. Any vault-cli write to a task whose file is under `archive/` (`task set` moving the status off terminal, `task approve`, `task update`, field writes) moves the file back to `<tasks_dir>/<name>.md` first and then writes the live file, leaving exactly one copy at the live path.

## Constraints

- `pkg/ops` stays a library layer (structured results, no stdout); output formatting stays in `pkg/cli`.
- The config change is additive: `config.Vault` gains an optional `Archive` field; no existing field changes; an absent block means off.
- Only `archive cleanup` commits and pushes; every other vault-cli command keeps writing the working tree and leaving the commit to the vault's sync.
- The cleanup command calls the `git` CLI on its own cache clone; it adds no Go git library dependency and no network API client. No mutating git command ever runs in the vault path.
- The archive path shape is `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`; the filename never changes; page content is never rewritten by the move. The archive layout and the eligibility rules are documented in `docs/archive.md` in the repo and referenced from the command help; `docs/archive.md` also says the agent vault is switched on only after a measurement on a copy (the vault gets a commit every 2 to 3 seconds while a push takes 5 to 10 seconds).
- No config in this change enables archiving; no real vault is touched by tests; tests use temp directories with a local bare remote and separate cache clones.
- The lock fields (`lock_id`, `lock_valid_until`) are read only; vault-cli never writes them.
- `CHANGELOG.md` bullet under `## Unreleased`; README and the command help carry the precondition.

## Failure Modes

| Trigger | Expected behavior | Recovery |
|---|---|---|
| Vault has no `archive` block or `enabled: false` | Prints `archive: disabled`, exit 0, no write | Set the block on the vault entry |
| `enabled: true` with missing/zero `after_days` | Config load fails naming `after_days` | Set a positive `after_days` |
| Vault checkout has uncommitted edits or unpushed commits | Untouched: the command works only in its cache clone | None |
| Page finished ≤ `after_days` ago | Not moved | Wait until older than `after_days` |
| Page has a live lock (future `lock_valid_until` or unparseable) | Not moved | Wait until the lock ends, or the lock is cleared |
| A declared goal is not terminal or its file is missing | Not moved | Finish the goal or fix the link |
| Page carries a non-empty `recurring:` key | Not moved | None |
| An open task, goal or topic names the page in `blocked_by` or `goals` | Kept live and reported as `kept <name>: <reason>` (operator, 2026-12-24, card b137b7244bd18a5bd390f7de736d7c19) | Finish the referrer or remove the link |
| Push rejected because the remote moved | Re-fetch, re-check every page of the batch, drop ineligible pages, rebuild, retry after a random wait, at most `--max-attempts` attempts per batch (default 5); a page still unplaceable is skipped, reported and the run exits 1 | None |
| Second runner after the first moved the pages | Pages no longer in the live folder → dropped from the batch, exit 0 | None |
| git fetch or push unavailable | Command exits non-zero naming the git error; the cache clone is left at the fetched head, no remote change | Re-run when git answers |
| Crash after a local commit, before the push | Commit is local to the cache clone only; the next run fetches the remote head and rebuilds | Re-run the command |
| Finish instant is date-only vs commit date | `completed_date` date-only uses that calendar date as written; the history fallback (status-setting commit, else newest commit touching the page) uses the commit date in UTC | None |
| `--dry-run` | Prints the plan, writes nothing, no commit, no push | None |
| Reopen of an archived task via vault-cli | Page moved back to the live folder, then written; one copy live | None |

## Security / Abuse

- **Attacker-controllable input:** task page frontmatter and filenames. The command moves files only inside the vault's configured `tasks_dir` in its cache clone, keeps the base filename unchanged and rejects any path outside it; git arguments are passed as literal argv, never through a shell.
- **Trust boundaries:** the cache clone and the remote are the only targets; the vault checkout is read-only for the remote URL. No credentials are read or written by the command (git uses the checkout's own configuration).
- **What can hang or retry forever:** git fetch/push are bounded by the command's context; a rejected push is retried at most `--max-attempts` times per batch (default 5) with a random wait, then the batch's remaining pages are skipped and reported.
- **What must be validated:** `after_days`, the batch limits, the archive path shape, and the re-check at the fetched head before each commit and push.

## Suggested Decomposition

| # | Prompt focus | Covers DBs | Covers ACs | Depends on |
|---|---|---|---|---|
| 1 | `archive` config field + validation + `archive cleanup` skeleton: disabled refusal, own cache clone, flags (`--max-pages-per-commit`, `--max-pages-per-run`, `--max-attempts`), `--dry-run` | 1, 2, 3 | 1, 11 (config half) | — |
| 2 | Eligibility rules + one-pass history read + batched guarded commits (plumbing tree build, push, rejection re-check, random-wait retry, caps) + two-runner, rejecting-remote, batch-cap and 40,000-page scale tests | 4, 5, 6 | 2, 3, 4, 5, 6, 7 | prompt 1 |
| 3 | `task list --archived` and recursive goal task link sync | 7, 8 | 8, 9 | — |
| 4 | `task check-name` collision check, task-creator agent step 10, move-back on reopen in task writes | 9 | 10 | — |
| 5 | README, `docs/archive.md`, command help precondition text, `## Unreleased` CHANGELOG bullet | — | 11 | prompts 1-4 |

Rationale: prompt 1 establishes the config, command shell and cache clone; prompt 2 is the eligibility and batch mechanics the scale and race ACs depend on; prompt 3 and prompt 4 are independent read/write fixes; prompt 5 closes the docs and changelog.

## Do-Nothing Option

The agent vault keeps 40,496 pages in one folder and every commit stores the whole folder list; the personal vault keeps 17,010 pages in `25 Tasks`. Moving pages by hand would break goal task link sync, create duplicate pages for archived names, and let writes land inside `archive/`.
