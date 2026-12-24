---
status: completed
spec: [074-archive-cleanup]
summary: Implemented archive cleanup eligibility rules, one-pass history fallback, plumbing-built batched commits with fast-forward push/retry, caps, dry-run plan, CLI formatting, changelog entry and full Archive-focused test coverage.
execution_id: 65b2a010-a8fb-5c11-b58c-a6e3a81f94d8-exec-304-spec-074-archive-eligibility-batches
dark-factory-version: dev
created: "2026-12-23T22:45:00Z"
queued: "2026-12-23T21:41:55Z"
started: "2026-12-24T09:39:54Z"
completed: "2026-12-24T10:16:23Z"
---

# Implement archive eligibility, batched guarded commits and retry handling

<summary>
- Finished task pages move into dated archive folders only when every rule holds: terminal status, old enough, no live lock, all declared goals finished, not recurring.
- A page with no completion date falls back to the date of the commit that set its final status, else the newest commit touching it, read in one pass over the fetched history.
- Eligible pages are moved in batches, each batch one commit built without checking out the working tree and pushed as a plain fast-forward.
- A rejected push re-fetches, re-checks the batch, drops pages that no longer qualify and retries with a growing random wait, up to a configured attempt limit.
- A permanently rejecting remote stops at the attempt limit, reports each unplaceable page and makes the run exit non-zero.
- A second runner racing the first drops the pages the first already moved and exits cleanly; no force-push and no merge ever happens.
- Batch size caps are enforced per run and per commit.
- A large fixture with 40,000 pages and 1,000 eligible ones completes in one run within the push, rename and history-read limits.
- The vault's own checkout is never modified; it sees the moves only after its normal pull.
- Dry run prints the plan and writes, commits and pushes nothing.
</summary>

<objective>
Implement the eligibility rules, the one-pass history fallback (status-setting commit, else newest commit touching the page), the plumbing-built batched commits, the fast-forward push with re-check and bounded random-wait retry, the run/commit caps and the dry-run plan on top of the `archive cleanup` skeleton from prompt 1, so finished pages move safely and at scale without touching the operator's checkout.
</objective>

<context>
Read `CLAUDE.md` for project conventions, `docs/development-patterns.md`, and the prompt 1 files created earlier in this branch:

- `pkg/ops/archive_cleanup.go` — `ArchiveCleanupOptions`, `ArchiveMove`, `ArchiveSkipped`, `ArchiveCleanupResult`, `ArchiveGitRunner`, `ArchiveCleanupOperation`, `NewArchiveCleanupOperation`, `NewExecArchiveGitRunner`. Extend this file (helpers may live in additional `pkg/ops/archive_cleanup_*.go` files).
- `pkg/cli/archive.go` — `createArchiveCommands`, `createArchiveCleanupCommand`, the plain formatter and the exit-code handling.
- `pkg/cli/archive_test.go`, `pkg/ops/archive_cleanup_test.go` — fixture helpers and recording git runner from prompt 1.

Read these existing files before implementing:

- `pkg/storage/base.go` — `ParseFrontmatterMap(ctx, content []byte) (map[string]any, error)` is exported and is the frontmatter parser for page blobs read from git.
- `pkg/domain/frontmatter_map.go` — `NewFrontmatterMap`, `GetString`, `GetTime`, `GetStringSlice` (getters coerce; `GetTime` returns nil on missing/unparseable).
- `pkg/domain/task_status.go` — `NormalizeTaskStatus(raw string) (TaskStatus, bool)`, `TaskStatusCompleted`, `TaskStatusAborted`.
- `pkg/ops/goal_task_link_sync.go` — `gtlNormalise`, `gtlParseGoals` patterns for stripping `[[ ]]` from goal links (do not import test-only helpers; copy the minimal normalisation logic).
- `pkg/ops/complete.go` — `libtime.CurrentDateTime` usage (`Now().Time()`).
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — `github.com/bborbe/errors` wrapping.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-doc-best-practices.md` — GoDoc on exported types and methods.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega conventions and `GinkgoT().Setenv`.

`workflow: worktree` masks `.git` in the container, so every `make` call in `<verification>` needs `ROOTDIR=/workspace`; never run `git` in `<verification>`. Tests create their own temp git repositories with `os/exec` and `git`.
</context>

<requirements>
1. **Read the fetched snapshot without a checkout** (in `pkg/ops/archive_cleanup.go` and helpers):
   a. After fetching the branch (prompt 1 step 3e), resolve the fetched head commit SHA and read the tree once with `git ls-tree -r -z <head>` in the cache clone. Parse the NUL-delimited `mode type blobSha\tpath` entries.
   b. Read page blobs in one batched process (`git cat-file --batch` with the blob SHAs on stdin), not one subprocess per page. Parse each page's frontmatter with `storage.ParseFrontmatterMap(ctx, content)` and wrap it in `domain.NewFrontmatterMap(data)` for getters. Never create a working-tree checkout of the 40,000-page tree.
   c. All file paths are relative to the repository root and slash-separated. The tasks directory prefix is `strings.TrimSuffix(filepath.ToSlash(tasksDir), "/") + "/"`; the goals directory prefix is analogous.
   d. Validate every source and destination path before building a commit: the live path must be `<tasksDir>/<name>.md` (exactly one path segment below `tasksDir`, never under `archive/` or another subdirectory); the archive path must be `<tasksDir>/archive/YYYY/MM/DD/<name>.md` with the same `<name>.md` base filename; reject any path that escapes `<tasksDir>` or changes the base filename with an error. `ArchiveMove.From` and `ArchiveMove.To` are relative to `tasksDir` (`<name>.md`, `archive/YYYY/MM/DD/<name>.md`); prefix `tasksDir` when building git paths. The archive folder is always `YYYY/MM/DD` in UTC. Never pass user-controlled paths to a shell; every git argv element is a literal argument.

2. **Eligibility rules** — a page at the top of `tasksDir` on the fetched head is a candidate only when ALL hold:
   a. Its status (read from frontmatter `status`, lower-cased/trimmed or via `domain.NormalizeTaskStatus`) is `completed` or `aborted`.
   b. Its finish instant is strictly older than `afterDays` days before `now` (`now` = `currentDateTime.Now().Time()`): eligible iff `now.Sub(finish) > time.Duration(options.AfterDays) * 24 * time.Hour`. A page completed exactly `after_days` ago is NOT moved; 6 days ago is NOT moved; 8 days ago IS moved.
      - Finish instant source, in order: (1) frontmatter `completed_date` when present and parseable (`GetTime`); a date-only value uses that calendar date as written (midnight UTC of that date). (2) Otherwise the commit that set the page's final terminal status: walking the fetched history newest-first for that path, the first commit whose new blob has the terminal status and whose parent's blob (or absent file) did not. (3) Otherwise the newest commit touching the page. Steps (2) and (3) use commit dates in UTC.
      - The archive folder date is the finish instant's UTC calendar date, formatted `YYYY/MM/DD` (e.g. `2026/12/15`).
   c. No live lock. Read `lock_id` as a raw string and `lock_valid_until` as a time (parse string/time; unparseable counts as missing). A live lock exists when `lock_id != ""` AND (`lock_valid_until` is missing/unparseable OR `lock_valid_until + 2*time.Minute >= now`). A page with a live lock is NOT moved. A page whose `lock_valid_until` is two hours in the past IS eligible. `lock_id` and `lock_valid_until` are read only; never write them.
   d. Every goal link in the page's `goals:` frontmatter (list or scalar via `GetStringSlice`; strip surrounding `[[`/`]]`, trim whitespace and quotes) resolves to a goal page in the SAME fetched snapshot under `goalsDir`: look for `<goalsDir>/<name>.md` in the tree (strip `.md` from the link if present; if not found there, look for any path under `<goalsDir>/` whose base filename is `<name>.md`). The goal page's frontmatter `status` must be `completed` or `aborted`. A missing goal page or an unparseable goal frontmatter means "not finished" → NOT moved. An empty or absent `goals:` list means no wait → eligible on this rule.
   e. `recurring` key is absent or empty (`GetString("recurring") == ""`) → eligible; a non-empty `recurring` value → NOT moved.
   f. Pages already under `<tasksDir>/archive/` (or any subdirectory of `tasksDir`) are never candidates.

3. **One-pass history fallback (status-setting commit, else newest commit)**:
   a. Only when at least one otherwise-eligible page has no parseable `completed_date`, read the fetched history in exactly ONE `git log` walk over the fetched head in the cache clone — `git log --format=commit:%ct --raw --no-renames <head> -- <tasksDir>` (commit date in epoch seconds plus each commit's changed paths with old and new blob SHAs), newest first. Do not run one `git log` per page. When no page needs the fallback, run zero `git log` invocations.
   b. For each fallback page, walk its commits newest-first from that single output: the commit whose new blob carries the terminal status and whose parent's blob (or absent file) did not is the commit that set the final status; its commit date (UTC) is the finish instant. When no such commit exists in the history (the page was added already terminal), the newest commit touching the page supplies the finish instant.
   c. Read the needed blobs with one batched `git cat-file --batch` over the collected blob SHAs (new and parent blobs of the fallback pages only), not one subprocess per blob. Parse only the `status:` line for this comparison.
   d. Commit timestamps are UTC epoch seconds. A page whose finish instant is older than `after_days` is eligible and moves into that instant's `YYYY/MM/DD` folder.
   e. Tests must assert the fallback uses at most one `git log` invocation and one `git cat-file --batch` invocation (recording runner), and that a 1,000-page fallback history completes in a few seconds.

4. **Batched guarded commits**:
   a. Sort eligible candidates by filename ascending; select at most `MaxPagesPerRun`; split into consecutive batches of at most `MaxPagesPerCommit`.
   b. For each batch, before building a commit, re-check every page in the batch against the current fetched head tree (live path still present, still eligible by every rule in requirement 2 with the same `now`). Drop pages that are no longer eligible or no longer at the live path.
   c. Build one commit per non-empty batch with git plumbing against a temporary index (no working-tree checkout):
      - `GIT_INDEX_FILE=<temp index path inside the cache clone dir>` in the command env; remove the temp index file afterwards.
      - `git read-tree <head>`.
      - Batch the index changes in one `git update-index --index-info` call (stdin) or equivalent batched plumbing call, not one subprocess per page: remove each live path and add the archive path with the SAME mode and blob SHA (content byte-identical, filename unchanged).
      - `git write-tree`; `git commit-tree <tree> -p <head> -m "archive: move <n> page(s)"` — the message MUST start with `archive: move` and include the page count.
      - Supply a commit identity through env when the cache clone has none: `GIT_AUTHOR_NAME`, `GIT_AUTHOR_EMAIL`, `GIT_COMMITTER_NAME`, `GIT_COMMITTER_EMAIL` (e.g. `vault-cli` / `vault-cli@localhost`).
   d. Push the commit as a plain fast-forward push: `git push origin <commit>:refs/heads/<branch>` in the cache clone. Never `--force`, never a merge. On success increment `Pushes`, set the new head to the pushed commit, append the batch's pages to `Moves`, and add the batch size to `Moved`.
   e. Never modify the vault checkout; every git command with `dir == options.VaultPath` stays read-only (`config --get ...`, `rev-parse --abbrev-ref HEAD`). Never run `reset`, `checkout` or `clean` in the vault path. On a fetch failure or git exec failure, return an error naming the git error; the cache clone stays at its fetched head and the remote is unchanged.

5. **Rejected-push re-check and retry**:
   a. Count `Attempts` for every push invocation, including rejected ones (a successful push after a rejection contributes 1 to `Pushes` and 2 to `Attempts`).
   b. Any non-zero push exit is a rejection (a non-fast-forward refusal or a pre-receive hook refusal alike): re-fetch the branch into the cache clone, resolve the new fetched head, re-check every remaining page of the batch against the new head (drop pages no longer eligible, already moved, or no longer at the live path). If no pages remain, the batch is done successfully (no skipped entry, no failure). Otherwise rebuild the commit from the new head and retry after a random wait. A fetch or exec failure that is not a push exit returns an error naming the git error.
   c. Wait between attempts: base `100ms` for the first retry, doubling each attempt (`100ms * 2^(attempt-1)`) plus random jitter bounded by the base (use `math/rand`; honor context cancellation while waiting with a `select` on `ctx.Done()` and a timer). Retry at most `MaxAttempts` attempts per batch.
   d. If attempts are exhausted and pages remain, do not push them; record every remaining page in `Skipped` with `Reason: fmt.Sprintf("push rejected after %d attempts", attempts)` (n = attempts used for that batch), leave those pages live and absent from `archive/`, and continue with the remaining batches. The run exits non-zero (CLI maps non-empty `Skipped` to exit code 1); a run with no failed pushes exits 0.
   e. If a rejection's re-check leaves pages that are eligible but a later attempt succeeds, those pages are moved normally.
   f. Never merge, never force-push.

6. **Dry run**:
   a. With `options.DryRun == true`, compute the eligible candidates (same selection limit `MaxPagesPerRun`, sorted by filename) and return them in `Moves` (`Name`, `From: "<name>.md"`, `To: "archive/YYYY/MM/DD/<name>.md"`, `FinishDate: "YYYY-MM-DD"`), with `Moved: 0`, `Pushes: 0`, `Attempts: 0`. Do not run `update-index`, `write-tree`, `commit-tree` or `push`; do not create a commit or change the remote. Fetching the head is allowed (read-only on the remote) and the cache clone may be created/updated.
   b. A dry run never writes any file in the vault checkout.

7. **CLI output (`pkg/cli/archive.go`)**:
   - Keep the disabled/dry-run/summary shapes from prompt 1, and make the exact lines:
     - disabled plain: `archive: disabled`
     - dry-run plain: one `would move <name> -> <to>` line per move, then `would move count=<n>`
     - real-run plain: one `skipped <name>: <reason>` line per skipped page, then `moved=<n> pushes=<n> attempts=<n> elapsed=<one-decimal seconds>s` (e.g. `elapsed=1.2s`)
     - `--output json`: `PrintJSON(result)` for every outcome; a disabled result has `"enabled": false`.
   - Pass `--max-attempts` (added in prompt 1, default 5) through to `options.MaxAttempts`; the summary's `attempts=<n>` is the total push attempts of the run.
   - Exit 0 for disabled, dry run, and a real run with no `Skipped`; exit 1 (`exitCodeError{code: 1, ...}`) for a real run with non-empty `Skipped`.

8. **Tests — every `Describe`/`Context`/`It` name contains `Archive`** so `-ginkgo.focus=Archive` selects them. Use temp directories only (no real vault), a local bare remote, and separate cache clones per runner.
   a. **Move rules fixture** (`pkg/ops/archive_cleanup_rules_test.go`): a fixture helper that creates a temp bare remote, a checkout clone, a temp cache root, seeds commits with controlled `GIT_AUTHOR_DATE`/`GIT_COMMITTER_DATE`, and injects a fixed clock (e.g. `libtime.NewCurrentDateTime()` with `SetNow(libtimetest.ParseDateTime("2026-12-23T12:00:00Z"))`), `TasksDir: "25 Tasks"`, `GoalsDir: "24 Goals"`, `Enabled: true`, `AfterDays: 7`, default limits. Add one spec per case, asserting the final remote tree path (live present vs archived present, filename unchanged) and byte-identical content (compare the archived blob bytes against the original page bytes; the archive copy is byte-identical):
      (a) completed 8 days ago with a completed goal → moved to `25 Tasks/archive/<YYYY>/<MM>/<DD>/<name>.md`;
      (b) completed 6 days ago → not moved;
      (c) completed exactly 7 days ago → not moved;
      (d) aborted 8 days ago with an aborted goal → moved;
      (e) `in_progress` 30 days old → not moved;
      (f) `hold` 30 days old → not moved;
      (g) completed 8 days ago with a goal `in_progress` → not moved;
      (h) completed 8 days ago whose declared goal file is missing → not moved;
      (i) completed 8 days ago with `lock_id` set and `lock_valid_until` one hour in the future → not moved;
      (j) completed 8 days ago with `lock_id` set and `lock_valid_until` unparseable → not moved;
      (k) completed 8 days ago with `lock_id` set and `lock_valid_until` two hours in the past → moved;
      (l) completed 8 days ago with no goals → moved;
      (m) completed 30 days ago with a non-empty `recurring:` key → not moved;
      (n) no `completed_date`, status set to `completed` by a commit 8 days ago and a later edit 2 days ago → moved into the 8-day-old status-setting commit's `YYYY/MM/DD` folder;
      (o) no `completed_date`, added already `completed` (no earlier non-terminal version) 8 days ago → finish instant is that newest commit, moved into its `YYYY/MM/DD` folder;
      (p) a fallback-history fixture of 1,000 finished pages without `completed_date` (each terminal 8 days ago) moves in one run, with at most one `git log` and one `git cat-file --batch` invocation, in a few seconds (log the elapsed time).
      Add a dry-run spec on the (a) fixture: result `Moves` has one entry with `From: "<name>.md"`, `To: "archive/YYYY/MM/DD/<name>.md"`; the remote head SHA is unchanged; no live file was removed and no archive path created; no recorded git invocation contains `update-index`, `write-tree`, `commit-tree` or `push`.
   b. **Checkout untouched** (`pkg/ops/archive_cleanup_checkout_test.go`): fixture checkout with uncommitted edits inside `tasks_dir`, uncommitted edits outside it (a goal file), and one local commit not yet pushed; the remote has eligible pages. Run `archive cleanup` (including one run whose first push is rejected — e.g. a pre-receive hook that rejects the first push and allows later ones). Assert before/after equality of the checkout's `git status --porcelain`, `git log`, and the content (bytes/hash) of every edited file; assert the checkout sees the moves only after a `git pull`; assert the recording runner never saw a `reset`, `checkout` or `clean` invocation with `dir == checkoutPath` and never a mutating command in the checkout.
   c. **Two runners** (`pkg/ops/archive_cleanup_race_test.go`): local bare remote and two runners with separate cache roots. Runner 1 moves an eligible batch in exactly one new commit on the remote whose `git show --name-status` lists each live path → archive path as a rename (`R`) with the filename unchanged. Runner 2 starts from the old head and has its push rejected (use a wrapper `ArchiveGitRunner` that triggers runner 1's push just before runner 2's first push, deterministically); runner 2 re-fetches, re-checks its batch, drops the pages runner 1 moved, and exits 0 (no `Skipped`). Assert the remote ends with one archive copy per page and no live copy; the checkout sees the moved pages after a `git pull`; `git log --oneline origin/<branch>` shows plain fast-forward history (no merge commits, no force-push — the remote head is a descendant of the previous head and the commit count grows by the expected number).
   d. **Permanently rejecting remote** (`pkg/ops/archive_cleanup_reject_test.go`): bare remote with an executable `hooks/pre-receive` that exits 1. One eligible page. Default options: `Attempts == 5`, `Moved == 0`, `Pushes == 0`, exactly one `Skipped` entry naming the page with reason `push rejected after 5 attempts`; the page is still live and `archive/` is empty. With `MaxAttempts: 2`: `Attempts == 2` and reason `push rejected after 2 attempts`. Also assert a run with no failed pushes returns nil and exits 0. In `pkg/cli/archive_test.go`, add a CLI spec over such a rejecting-remote fixture that asserts the skipped line naming the page and the reason, `attempts=5` (and `attempts=2` with `--max-attempts 2`) in the summary, and that `cli.Run` returns an error whose `ExitCode()` is 1.
   e. **Batch caps** (`pkg/ops/archive_cleanup_caps_test.go`): 30 eligible pages with `MaxPagesPerRun: 10` → exactly 10 moved, 20 remain live, exactly one new commit; 1,000 eligible pages with defaults (`MaxPagesPerCommit: 200`, `MaxPagesPerRun: 1000`) → every new commit has at most 200 `R` lines in `git show --name-status` and there are at least 5 commits; `Pushes <= 5`; `Moved == 1000`.
   f. **Scale** (`pkg/ops/archive_cleanup_scale_test.go`): fixture with 40,000 task pages of which 1,000 are eligible, `AfterDays: 7`, default flags. Seed the fixture efficiently (e.g. one `git fast-import` stream or one commit over generated files — avoid 40,000 separate git invocations). Assert one run moves all 1,000 under `archive/`; `Pushes <= 5`; no commit carries more than 200 renames; `Moved == 1000`; the CLI/formatter line contains `moved=1000 pushes=<n> attempts=<n> elapsed=<s>`; the recording runner shows at most 1 `git log` invocation for the fallback. Use `GinkgoWriter` to log the asserted counts.
   g. **Dry-run CLI** (`pkg/cli/archive_test.go`): on the (a) fixture via `cli.Run`, `--dry-run` prints `would move <name> -> archive/YYYY/MM/DD/<name>.md`, exits 0 (nil error), creates no commit and no archive file in the remote.

9. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–8 against the changed files; confirm `-ginkgo.focus=Archive` lists every named case from requirement 8.
</requirements>

<constraints>
- `pkg/ops` stays a library layer: structured results only, never stdout. Output formatting stays in `pkg/cli`.
- Only `archive cleanup` commits and pushes; every other vault-cli command keeps writing the working tree and leaving the commit to the vault's sync.
- The cleanup command calls the `git` CLI on its own cache clone; it adds no Go git library dependency and no network API client. No mutating git command ever runs in the vault path; never run `reset`, `checkout` or `clean` in the vault path; never create a working-tree checkout of the page tree.
- The archive path shape is `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`; the filename never changes; page content is never rewritten by the move. Every move path stays inside the configured `tasks_dir`; git arguments are literal argv, never through a shell.
- Lock fields (`lock_id`, `lock_valid_until`) are read only; vault-cli never writes them.
- A rejected push is retried at most `--max-attempts` times per batch (default 5) with a random wait; a page still unplaceable is skipped, reported, and the run exits 1. It never merges and never force-pushes.
- `--dry-run` prints the plan, writes nothing, creates no commit and pushes nothing.
- No config or example in this change enables archiving; no real vault is touched by tests; tests use temp directories with a local bare remote and separate cache clones.
- Every new exported type and method carries GoDoc. Use `github.com/bborbe/errors` (`errors.Wrap`, `errors.Errorf`), never `fmt.Errorf`.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands in `<verification>` — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v
go test -mod=mod ./pkg/cli -run TestSuite -ginkgo.focus=Archive -ginkgo.v
```
</verification>
