---
status: completed
spec: [074-archive-cleanup]
summary: Added the `task check-name` collision check used by the task creator agent and move-back-on-write for archived tasks in `WriteTask`, with tests and CHANGELOG updates
execution_id: 54b2c11c-1cb5-5ebe-8e7c-ce33000d94d6-exec-306-spec-074-archive-check-name-move-back
dark-factory-version: dev
created: "2026-12-23T22:45:00Z"
queued: "2026-12-23T21:41:55Z"
started: "2026-12-24T12:18:32Z"
completed: "2026-12-24T12:34:41Z"
---

# Add task name collision checking and move archived tasks back on write

<summary>
- `vault-cli task check-name` reports whether a task name or identifier already exists live or in the archive, printing the existing path and exiting non-zero on a hit.
- The task creator agent runs the collision check before writing a task file, so an archived page with the same name no longer produces a duplicate.
- Writing to a task whose file lives under the archive folder moves it back to the live tasks folder first, then writes the live file.
- A reopen or field write on an archived task leaves exactly one copy at the live path and none in the archive.
- Existing live-task writes are unchanged.
- New tests cover collision hits and misses, identifier hits, the agent step, and the move-back on reopen.
</summary>

<objective>
Prevent creating a duplicate page for an archived task name and prevent vault-cli writes from landing inside the archive folder: add the `task check-name` collision check used by the task creator agent, and move an archived task file back to the live tasks folder inside the single task-write chokepoint before writing.
</objective>

<context>
Read `CLAUDE.md` for project conventions and `docs/development-patterns.md` for the storage/ops/CLI layering and mock rules.

Read these files before implementing:

- `pkg/storage/task.go` — `taskStorage.WriteTask` (the single task-write chokepoint; called by `pkg/ops/frontmatter.go` `frontmatterSetOperation.Execute`, `frontmatterClearOperation.Execute`, `task_approve.go`, `update.go`, `complete.go`, `defer.go`, `task_answer.go`, `task_request_review.go`, `metrics_session_append.go`, `metrics_session_remove.go`, `workon.go`, `ensure_task_identifiers.go`), `FindTaskByName`, `ReadTask`, `findTaskByIdentifier` (raw-byte `bytes.Contains` pre-filter pattern), `isSymlink`.
- `pkg/storage/base.go` — `findFileByName` (walks recursively; exact live path first, then a walk with substring fallback — do NOT reuse its substring fallback for the collision check).
- `pkg/storage/storage.go` — `TaskStorage` interface and `Config.TasksDir`.
- `pkg/ops/frontmatter.go` — `NewFrontmatterSetOperation` and `frontmatterSetOperation.Execute` (the `task set` path; it calls `FindTaskByName` then `WriteTask`).
- `pkg/ops/task_approve.go`, `pkg/ops/update.go` — other task write operations that call `FindTaskByName` then `WriteTask`.
- `pkg/cli/cli.go` — `createTaskCommands` (where the new leaf command is added), `createTaskSetCommand` (pattern for a `task` leaf command and `getVaults` / `GetVault`), `exitCodeError` in `pkg/cli/goal_task_link_sync.go` (exit-code carrying error).
- `pkg/ops/rollup_weekly.go` or `pkg/ops/goal_task_link_sync.go` — operation interface/constructor/struct pattern, `github.com/bborbe/errors` wrapping.
- `agents/task-creator.md` — step 10 "Check for filename collision" and step 2 (vault resolution via `vault-cli config list --output json`); the agent invokes `vault-cli` commands as plain shell commands (see step 5's `vault-cli filename sanitize` example).
- `pkg/cli/config_test.go` — `captureStdout` helper and `cli.Run(ctx, []string{"--config", configPath, ...})` pattern.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — `github.com/bborbe/errors` wrapping.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-doc-best-practices.md` — GoDoc on exported types and methods.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega conventions.

`workflow: worktree` masks `.git` in the container, so every `make` call in `<verification>` needs `ROOTDIR=/workspace`; never run `git` in `<verification>`.
</context>

<requirements>
1. **`pkg/ops/task_check_name.go` — collision check operation**:
   Define:
   ```go
   // TaskCheckNameResult reports whether a task name is already taken.
   type TaskCheckNameResult struct {
       Name         string `json:"name"`
       Found        bool   `json:"found"`
       ExistingPath string `json:"existing_path,omitempty"`
   }

   // TaskCheckNameOperation checks the live tasks folder and the archive for an
   // existing page with the given name or task_identifier.
   //counterfeiter:generate -o ../../mocks/task-check-name-operation.go --fake-name TaskCheckNameOperation . TaskCheckNameOperation
   type TaskCheckNameOperation interface {
       Execute(ctx context.Context, vaultPath string, tasksDir string, name string) (TaskCheckNameResult, error)
   }

   // NewTaskCheckNameOperation creates the check-name operation.
   func NewTaskCheckNameOperation() TaskCheckNameOperation
   ```
   Implement `Execute`:
   a. Accept a name with or without a trailing `.md`: strip one trailing `.md` before checking, so `Foo.md` and `Foo` check the same stem. Then validate the stem: reject an empty name, a name containing `/` or `\`, or a name equal to `.` or `..` (path traversal safety); error naming the invalid name.
   b. Live exact match: `<vaultPath>/<tasksDir>/<name>.md` exists → `Found: true`, `ExistingPath` = that absolute path.
   c. Archive exact match: walk `<vaultPath>/<tasksDir>/archive` recursively (`filepath.WalkDir`); a `*.md` file whose filename stem equals `name` exactly → `Found: true`, `ExistingPath` = that absolute path. Use exact stem comparison only (no substring/case-insensitive fallback). A missing archive directory is not an error.
   d. Identifier match: scan the live top-level `*.md` files under `<vaultPath>/<tasksDir>` and the archived `*.md` files under `<vaultPath>/<tasksDir>/archive/**`; for each, read the bytes and, only when the bytes contain `name` (the `findTaskByIdentifier` pre-filter pattern), parse the frontmatter with `storage.ParseFrontmatterMap` and compare the `task_identifier` frontmatter value exactly with `name`. A match → `Found: true`, `ExistingPath` = that absolute path. Unreadable/unparseable files are skipped, not fatal. Honour context cancellation.
   e. No match → `Found: false`, empty `ExistingPath`, nil error.

2. **CLI `task check-name <name>`**:
   a. Add a leaf command `check-name <name>` under `createTaskCommands` in `pkg/cli/cli.go` (new constructor `createTaskCheckNameCommand`, either in `pkg/cli/cli.go` or a new `pkg/cli/task_check_name.go`). Args: `cobra.ExactArgs(1)`. Uses the persistent `--vault`, `--config`, `--output` flags.
   b. Resolve the vault with `(*configLoader).GetVault(ctx, *vaultName)`; pass `vault.Path` and `vault.GetTasksDir()` to the operation.
   c. Plain output: when `result.Found`, print the existing path on one line (`fmt.Println(result.ExistingPath)`); when not found print nothing.
   d. JSON output (`--output json`): `PrintJSON(result)` for both outcomes.
   e. Exit code: when `result.Found`, return `exitCodeError{code: 1, err: errors.Errorf(ctx, "task name already exists: %s", result.ExistingPath)}` (reuse the existing type in `pkg/cli/goal_task_link_sync.go`) after printing the result; when not found return nil (exit 0).
   f. Help text explains it checks the live tasks folder and the archive for a page with that filename stem or `task_identifier` and exits non-zero when taken.

3. **Move-back on write — `pkg/storage/task.go` `WriteTask`**:
   a. Before serializing/writing, detect whether `task.FilePath` lies under `<vaultPath>/<tasksDir>/archive/` through a small helper `archiveMoveBackPath(filePath, tasksDir string) (livePath string, ok bool, err error)`:
      - Build the archive marker from `t.config.TasksDir` using `filepath.Separator` (e.g. `string(sep) + filepath.Clean(tasksDir) + sep + "archive" + sep`); match only a path containing that marker so a live task is untouched.
      - Derive the vault root as the prefix before the marker; the live destination is `filepath.Join(vaultRoot, tasksDir, filepath.Base(task.FilePath))` (filename unchanged). Reject (error) if the derived destination is not inside `<vaultRoot>/<tasksDir>` or would change the base filename (an empty base, `.` or `..`).
      - If the live destination already exists, return an error (do not overwrite and do not delete the archived file).
      - Keep the existing symlink refusal: if `isSymlink(task.FilePath)` is true, return the existing "refusing to write through symlink" error before moving; also refuse a symlink at the destination.
      - Move the file with `os.Rename(task.FilePath, livePath)`; wrap an error with `errors.Wrapf`. Update `task.FilePath = livePath` so the caller's task carries the live path.
   b. Then perform the existing serialize-and-write to the (now live) `task.FilePath`. After a successful write exactly one copy exists at the live path and the archive path is gone. A task not under `archive/` follows the existing code path unchanged.
   c. Keep `WriteTask`'s signature and the UUID `task_identifier` generation unchanged. This is the single chokepoint for task writes; do not duplicate move-back logic in ops.
   d. Existing callers (`FindTaskByName`/`ReadTask` walk recursively and find archived pages) therefore reopen an archived task by moving it back and writing the live file: `vault-cli task set <archived-name> status in_progress` writes `status: in_progress` at `<tasks_dir>/<name>.md` and removes the archive copy.
   e. The archiver never triggers the move-back: `archive cleanup` (prompt 2) writes only through git plumbing in its own cache clone and never calls `WriteTask`, and no other code path writes an archived file through `WriteTask` without meaning to move it back. A page that is archived stays archived across repeated `archive cleanup` runs (test in requirement 5b).

4. **Agent step — `agents/task-creator.md` step 10**:
   a. Replace the `Glob: {vault.path}/{tasks_dir}/{filename}` collision check in "## 10. Check for filename collision" with a `vault-cli task check-name` invocation before writing:
      ```
      vault-cli task check-name "<filename stem>" --vault "<VAULT>"
      ```
      (Use the resolved vault name from step 2; the filename stem is the final filename without `.md`, including any Jira key prefix.)
   b. State the outcomes: exit 0 means the name is free — proceed to step 11; non-zero means a page with that name or `task_identifier` already exists live or in the archive and the existing path is printed: MODE=non_interactive → return `{"success": false, "error": "task file already exists: <path>"}`; MODE=interactive → AskUserQuestion: 1. Pick a different name 2. Cancel.
   c. Keep the step heading and the surrounding step numbering; step 10 must contain the literal string `vault-cli task check-name` (verified by grep).

5. **Tests — every `Describe`/`Context`/`It` name contains `Archive`** so `-ginkgo.focus=Archive` selects them:
   a. `pkg/ops/task_check_name_test.go`: temp vault fixture with `Tasks/` and `Tasks/archive/2026/12/15/`. Cases: free name → `Found: false`; live exact name → found with live path; archived exact name → found with archive path; `Foo.md` and `Foo` both hit the same page; `task_identifier` matching a live task → found; `task_identifier` matching an archived task → found; a name that is only a substring of an existing filename → `Found: false` (exact match only); a name with `/` or `..` → error; missing archive directory → free name succeeds.
   b. `pkg/storage/archive_moveback_test.go` (in-package `storage` test so the unexported `archiveMoveBackPath` is reachable): temp vault with `Tasks/archive/2026/12/15/Archived.md` (frontmatter `status: completed`, `task_identifier: id-1`, body text). Read via `storage.NewTaskStorage(&storage.Config{TasksDir: "Tasks"})` `FindTaskByName(ctx, vaultPath, "Archived")` (resolves the archived file), mutate its status/content, call `WriteTask`; assert `Tasks/Archived.md` exists with the written content, `Tasks/archive/2026/12/15/Archived.md` does not exist, and walking the vault finds exactly one `Archived.md` (the live path). Also assert writing a live task leaves it at the live path unchanged; a destination collision returns an error while the archived file stays untouched; a symlink at the destination is refused; `archiveMoveBackPath` table test covers live path (ok=false), archived path (live path returned), and a base name that is empty or `..` (error); and running `ops.NewArchiveCleanupOperation(...).Execute(...)` (prompt 2) twice over a page leaves it archived after the second run.
   c. `pkg/cli/task_check_name_test.go`: temp vault/config; `cli.Run` with `task check-name Free --vault test` returns nil and prints nothing; with a live or archived existing name prints the existing path and returns an error whose `ExitCode()` is 1; `--output json` prints an object with `"found": true` and `"existing_path"` for a hit and `"found": false` for a miss.
   d. `pkg/cli/archive_moveback_test.go`: temp vault with `Tasks/archive/2026/12/15/Archived.md` (`status: completed`) and config `tasks_dir: Tasks`; run `cli.Run` with `task set Archived status in_progress --vault test`; assert the live file `Tasks/Archived.md` exists and contains `status: in_progress`, the archived path is gone, and walking the vault finds exactly one `Archived.md` at the live path.
   e. Run `grep -c 'vault-cli task check-name' agents/task-creator.md` and confirm it prints at least `1`; confirm the string appears inside step 10.

6. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–5 against the changed files; confirm `-ginkgo.focus=Archive` lists every new case.
</requirements>

<constraints>
- `pkg/ops` stays a library layer: structured results only, never stdout. Output formatting stays in `pkg/cli`.
- `task check-name` checks the live tasks folder and the archive for an exact filename stem or exact `task_identifier`; a hit prints the existing path and exits non-zero; a miss exits 0. No substring or case-insensitive matching.
- Any vault-cli write to a task whose file is under `<tasks_dir>/archive/` moves the file back to `<tasks_dir>/<name>.md` first and then writes the live file, leaving exactly one copy at the live path and the filename unchanged.
- `agents/task-creator.md` step 10 runs `vault-cli task check-name` before writing; the collision check covers both names and identifiers.
- Only `archive cleanup` commits and pushes; every other vault-cli command keeps writing the working tree and leaving the commit to the vault's sync.
- The lock fields (`lock_id`, `lock_valid_until`) are read only; vault-cli never writes them.
- Every new exported type and method carries GoDoc. Use `github.com/bborbe/errors` (`errors.Wrap`, `errors.Errorf`), never `fmt.Errorf`.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands in `<verification>` — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/ops ./pkg/storage -run TestSuite -ginkgo.focus=Archive -ginkgo.fail-on-empty -ginkgo.v
go test -mod=mod ./pkg/cli -run TestSuite -ginkgo.focus=Archive -ginkgo.fail-on-empty -ginkgo.v
grep -c 'vault-cli task check-name' agents/task-creator.md
```
</verification>
