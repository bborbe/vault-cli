---
status: completed
spec: [074-archive-cleanup]
summary: Made task listing and goal task link sync archive-aware by adding ListArchivedPages, a --archived task list flag with archive_path JSON output, and recursive archived task handling in goal sync, with tests and docs.
execution_id: 54b2c11c-1cb5-5ebe-8e7c-ce33000d94d6-exec-305-spec-074-archive-aware-list-links
dark-factory-version: dev
created: "2026-12-23T22:45:00Z"
queued: "2026-12-23T21:41:55Z"
started: "2026-12-24T12:00:05Z"
completed: "2026-12-24T12:18:31Z"
---

# Make task listing and goal task link sync archive-aware

<summary>
- `task list --archived` lists archived task pages with the same fields as live rows; the default `task list` stays byte-identical and excludes archived pages.
- The JSON list output carries the archive path of an archived page.
- Goal task link sync reads archived tasks too: a vault-wide box sync ticks an archived completed task's goal row and counts it as examined.
- The goal-scoped sync finds an archived task that declares the goal.
- Existing live-only listing and sync behaviour is unchanged.
- New tests cover archived listing, archived JSON path, box sync and goal sync.
</summary>

<objective>
Teach the task list and goal task link sync paths about pages under `<tasks_dir>/archive/`, so moving finished pages out of the live folder does not hide them from listings requested with `--archived`, from goal checkbox syncing, or from the goal-scoped sync target search.
</objective>

<context>
Read `CLAUDE.md` for project conventions and `docs/development-patterns.md` for the storage/ops/CLI layering and mock generation rules.

Read these files before implementing:

- `pkg/storage/storage.go` — `PageStorage` interface (`ListPages`), `NewPageStorage`.
- `pkg/storage/page.go` — `pageStorage.ListPages`, `readPageFromPath`, the unreadable-page warning cap (`maxUnreadablePageWarnings`, `maxCauseBytes`, `truncateCause`).
- `pkg/index/index.go` — `PageIndex` embeds `storage.PageStorage`, and `pageIndex.ListPages`; adding a method to `PageStorage` requires a delegating method on `pageIndex` so `PageIndex` still satisfies the interface.
- `pkg/ops/list.go` — `ListOperation` interface, `NewListOperation`, `listOperation.Execute`, `TaskListItem`, `filterTasks`, `shouldIncludeTask`, `matchesStatusFilter`, `isStopped`.
- `pkg/cli/cli.go` — `createTaskListCommand` (adds `--archived`) and `createGenericListCommand` (calls the same `ListOperation.Execute` for goals/topics/themes/etc.; pass `archived=false`).
- `pkg/ops/goal_task_link_sync.go` — `GoalTaskLinkSyncOperation`, `Execute`, `gtlKnownStems`, `gtlTargets`, `gtlGoalTargets`, `gtlStatusByStem`, `gtlSyncTask`, `gtlSyncTaskGoal`, `gtlSyncAllBoxes`, `gtlGoalMembers`, `gtlResolve`, `gtlTickRows`, `gtlReadFrontmatter`.
- `pkg/ops/list_test.go`, `pkg/ops/list_standdown_test.go`, `pkg/ops/list_stopped_test.go`, `pkg/index/equivalence_test.go` — every `ListOperation.Execute` call site to update.
- `pkg/ops/goal_task_link_sync_test.go` — existing sync test fixtures and `GoalTaskLinkSyncResult` assertions (`TasksExamined`).
- `pkg/cli/config_test.go` — `captureStdout` helper and `cli.Run(ctx, []string{"--config", configPath, ...})` pattern.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — `github.com/bborbe/errors` wrapping.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-doc-best-practices.md` — GoDoc on exported types and methods.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega conventions.

`workflow: worktree` masks `.git` in the container, so every `make` call in this prompt needs `ROOTDIR=/workspace`; never run `git` in `<verification>`.
</context>

<requirements>
1. **Storage — archived page listing**:
   a. Add to the `PageStorage` interface in `pkg/storage/storage.go`:
      ```go
      // ListArchivedPages returns every page under <pagesDir>/archive/** (recursively).
      // A missing archive directory returns an empty list and no error. An
      // unreadable page is skipped with the same warning cap as ListPages.
      ListArchivedPages(ctx context.Context, vaultPath string, pagesDir string) ([]*domain.Page, error)
      ```
   b. Implement `ListArchivedPages` on `pageStorage` in `pkg/storage/page.go`: walk `filepath.Join(vaultPath, pagesDir, "archive")` recursively with `filepath.WalkDir`; for each regular `*.md` file read it with `readPageFromPath(ctx, filePath, strings.TrimSuffix(d.Name(), ".md"), vaultPath)`; skip unreadable/unparseable pages with the same warn/skip cap behaviour as `ListPages` (reuse `truncateCause` and `maxUnreadablePageWarnings`); return an empty slice and nil error when the archive directory does not exist; honour context cancellation. Do NOT change `ListPages` (it remains top-level only, so the default list excludes archived pages).
   c. Implement `ListArchivedPages` on `pageIndex` in `pkg/index/index.go` so `PageIndex` still satisfies `storage.PageStorage`: delegate to a fresh storage reader, e.g. `return storage.NewPageStorage(nil).ListArchivedPages(ctx, vaultPath, pagesDir)`. Do not add archive pages to the in-memory index.
   d. Regenerate counterfeiter mocks (`ROOTDIR=/workspace make generate`, or `go generate -mod=mod ./...`); `mocks/page-storage.go` gains the new method.

2. **List operation — `pkg/ops/list.go`**:
   a. Add to `TaskListItem`:
      ```go
      ArchivePath string `json:"archive_path,omitempty"`
      ```
   b. Extend `ListOperation.Execute` with a final `archived bool` parameter:
      ```go
      Execute(
          ctx context.Context,
          vaultPath string,
          vaultName string,
          pagesDir string,
          statusFilters []string,
          showAll bool,
          assigneeFilter string,
          goalFilter string,
          archived bool,
      ) ([]TaskListItem, error)
      ```
   c. When `archived` is false: behave exactly as today — call `pageStorage.ListPages`, apply the existing filters/sorting and set every existing field; leave `ArchivePath` empty. The default list output must be byte-identical to today for a vault that contains archived pages.
   d. When `archived` is true: call `pageStorage.ListArchivedPages`; bypass the default status filter (pass `showAll = true` when `len(statusFilters) == 0`, while still applying explicit `statusFilters`, `assigneeFilter`, `goalFilter` and the existing `stoppedAfterFlag` skip); sort with the same rules; fill every existing field exactly as a live row; set `ArchivePath` to the vault-relative path of `task.FilePath` using `filepath.Rel(vaultPath, task.FilePath)` converted with `filepath.ToSlash`.
   e. Update every caller of `ListOperation.Execute` to pass the new final argument:
      - `pkg/cli/cli.go` `createTaskListCommand` passes the new `--archived` flag value.
      - `pkg/cli/cli.go` `createGenericListCommand` passes `false`.
      - `pkg/ops/list_test.go`, `pkg/ops/list_standdown_test.go`, `pkg/ops/list_stopped_test.go`, `pkg/index/equivalence_test.go` pass `false` (use `grep -rn 'ListOperation\|listOp.Execute\|NewListOperation' pkg` to find all).
   f. Regenerate `mocks/list-operation.go` (`ROOTDIR=/workspace make generate`).

3. **CLI `task list` — `pkg/cli/cli.go`**:
   a. Add a `--archived` bool flag (default false) to `createTaskListCommand` with help text explaining it lists archived task pages under `<tasks_dir>/archive` instead of live tasks. Pass it to `listOp.Execute`.
   b. Update the command `Long` help to mention `--archived`.
   c. Default `task list` output stays byte-identical; `task list --archived --output json` emits each item with `archive_path`.

4. **Goal task link sync — `pkg/ops/goal_task_link_sync.go`**:
   a. Make the known-task set include pages under `<tasksDir>/archive/**` and resolve each stem to its actual file path:
      - Change `gtlKnownStems` to walk `tasksPath` recursively (`filepath.WalkDir`, skipping directories) and collect every `*.md` file's stem → full path. When the same stem exists both live (directly under `tasksPath`) and archived, prefer the live path. Change the map type to `map[string]string` (stem → path) and update every helper signature/use (`gtlTargets`, `gtlGoalTargets`, `gtlStatusByStem`, `gtlSyncTask`, `gtlSyncTaskGoal`, `gtlSyncAllBoxes`, `gtlGoalMembers`, `gtlResolve`, `gtlTickRows`, and any other `known map[string]struct{}` user) so membership checks still work on key presence and file reads use the mapped path. Keep existing live-only behaviour identical.
      - `gtlGoalTargets` reads each task's frontmatter from its mapped path (live or archived) so `--goal` finds an archived task declaring the goal; targets include the archived file path.
      - `gtlStatusByStem` reads each stem's frontmatter from its mapped path so `--sync-boxes` ticks the goal row of a completed archived task.
      - `--sync-boxes` sets `TasksExamined = len(known)`, now including archived tasks.
      - `--task FILE` with an explicit archived path continues to work unchanged.
   b. Do not write task files in this change; only goal files are written as today.

5. **Tests — every `Describe`/`Context`/`It` name contains `Archive`** so `-ginkgo.focus=Archive` selects them:
   a. `pkg/ops/list_archived_test.go` (or a new `Describe` in `pkg/ops/list_test.go`): with `mocks.PageStorage`, set `ListPagesReturns` to a live page and `ListArchivedPagesReturns` to an archived `completed` page; assert `Execute(..., archived=false)` calls `ListPages` and returns only the live page; `Execute(..., archived=true)` calls `ListArchivedPages`, includes the completed archived page without `--all`, and sets `ArchivePath` to the vault-relative slash path (`Tasks/archive/2026/12/15/Name.md`).
   b. `pkg/ops/goal_task_link_sync_test.go` — add a `Describe` for archive: temp vault with `25 Tasks/archive/2026/12/15/Archived Task.md` (frontmatter `status: completed`, `goals: ['[[G]]']`) and `24 Goals/G.md` containing `# Tasks` with `- [ ] [[Archived Task]]`. Run `--sync-boxes`: assert the goal row becomes `- [x] [[Archived Task]]` and `result.TasksExamined` includes the archived task. Run `--goal G`: assert `result.TasksExamined` counts the archived task as a target (at least 1, and the change names the archived task or its row). Use the existing sync test fixture style (`os.MkdirTemp`, `GoalTaskLinkSyncOptions`).
   c. `pkg/cli/task_list_archived_test.go`: temp vault (config file with `tasks_dir: Tasks`) containing one live page `Tasks/Live.md` (`status: next`) and one archived page `Tasks/archive/2026/12/15/Archived.md` (`status: completed`). Run `cli.Run` with `task list --vault test`: captured stdout lists only `Live` and not `Archived`. Run `task list --archived --vault test`: captured stdout lists `Archived` with the same row format (`[completed] Archived`) and not `Live`. Run `task list --archived --output json --vault test`: parse the JSON array and assert the archived item's `archive_path` equals `Tasks/archive/2026/12/15/Archived.md`. Use the `captureStdout` pattern from `pkg/cli/config_test.go`.
   d. `pkg/storage/page_archived_test.go` (storage level, every name contains `Archive`): `ListArchivedPages` on a vault with no `archive` folder returns an empty slice and nil error; a vault with two archived pages returns both with their stems as names; an unreadable/malformed archived page is skipped with a warning without failing the call; a cancelled context returns the context error; `ListPages` on the same vault still returns only the live top-level pages. Also assert in `pkg/index` that `var _ storage.PageStorage = (*index.PageIndex)(nil)` (compile-time check) and that the `pageIndex` implementation's `ListArchivedPages` returns the archived page.

6. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–5 against the changed files; confirm `-ginkgo.focus=Archive` lists every new case and the existing `pkg/ops` list/sync tests still pass.
</requirements>

<constraints>
- `pkg/ops` stays a library layer: structured results only, never stdout. Output formatting stays in `pkg/cli`.
- The default `task list` output is byte-identical to today for a vault with archived pages; archived pages are listed only with `--archived`.
- Goal task link sync keeps its existing live-folder behaviour and rules (w1–w8); archived tasks are added to the examined set and resolved to their real paths.
- Only `archive cleanup` commits and pushes; every other vault-cli command keeps writing the working tree and leaving the commit to the vault's sync.
- Do NOT change `ListPages` (top-level only) or the archive path shape `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`.
- Every new exported type and method carries GoDoc. Use `github.com/bborbe/errors` (`errors.Wrapf(ctx, err, ...)`, `errors.Errorf(ctx, ...)`), never `fmt.Errorf`.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands in `<verification>` — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/ops ./pkg/storage -run TestSuite -ginkgo.focus=Archive -ginkgo.fail-on-empty -ginkgo.v
go test -mod=mod ./pkg/cli -run TestSuite -ginkgo.focus=Archive -ginkgo.fail-on-empty -ginkgo.v
```
</verification>
