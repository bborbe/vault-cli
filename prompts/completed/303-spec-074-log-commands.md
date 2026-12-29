---
status: completed
spec: [074-page-log-commands]
summary: Pinned github.com/bborbe/vault v0.9.0, added the log command group (append, tail, move with --dry-run) with page resolution, tests, integration entries, and changelog; make precommit passes.
execution_id: 4877783d-2d4e-5cfb-871c-82e6752cb9a5-exec-303-spec-074-log-commands
dark-factory-version: dev
created: "2026-12-29T04:20:00Z"
queued: "2026-12-29T03:30:29Z"
started: "2026-12-29T03:30:31Z"
completed: "2026-12-29T03:39:38Z"
branch: dark-factory/page-log-commands
task: 4877783d-2d4e-5cfb-871c-82e6752cb9a5
---

# Add the `log` command group and pin `github.com/bborbe/vault` v0.9.0 (spec 074, prompt 1 of 2)

<summary>
- The vault library is pinned to the release that carries the log operations.
- A new `log` command group offers three verbs: append, tail and move.
- Appending writes one dated entry to the page's own log file and leaves the log link on the page.
- Tailing prints the newest entries of a page's log without reading the whole file.
- Moving shifts dated progress entries off pages into their log files, only for the page types switched on in the vault config.
- A dry run prints every entry it would move and writes nothing.
- A page name resolves across topics, goals and tasks; an unknown name or a name found in two folders is refused with a clear error.
- A page that cannot be parsed is skipped and reported, leaving the file unchanged.
- Every verb honours the vault, output-format and config flags, and has tests covering its acceptance criteria.

<objective>
Add the `log` command group (`append`, `tail`, `move` with `--dry-run`) on top of the log operations shipped in `github.com/bborbe/vault` v0.9.0, so every log entry has a home in a page's own log file and oversized topic, goal and task pages stop absorbing round entries. This prompt covers spec 074 AC1–AC5; the follow-up prompt owns docs, changelog and the final precommit gate.
</objective>

<context>
Read `CLAUDE.md` for project conventions, `docs/development-patterns.md` (§ Adding a New Command, § Multi-Vault Pattern, § Output Format, § Testability), and `docs/dod.md`.

Read these before changing anything:

- `pkg/cli/cli.go` — `NewRootCommand` (where command groups are added), `getVaults`, `runMutation`, `printParents`, `createGenericLintCommand` (its `pageType` parameter is a `string` today), `createArchiveCommands`.
- `pkg/cli/archive.go` — the model for a noun command group with a dry-run flag, plain-text result formatting and JSON output (`createArchiveCommands`, `createArchiveCleanupCommand`, `formatArchiveCleanupPlain`). Note its plain dry-run lines and its `skipped <name>: <reason>` line style.
- `pkg/cli/output.go` — `OutputFormat`, `OutputFormatPlain`, `OutputFormatJSON`, `IsJSON`, `PrintJSON`.
- `pkg/cli/task_check_name_test.go` and `pkg/cli/task_list_archived_test.go` — the real temp-vault + temp-config fixture pattern driving `cli.Run(ctx, args)` and capturing stdout via `os.Pipe`. Use this pattern for the new tests.
- `integration/cli_test.go` — the `command registration` `DescribeTable` (the `// Archive subcommands` block is the insertion point model).
- `specs/in-progress/074-page-log-commands.md` — AC1–AC5 and the Desired Behavior / Failure Modes sections.

The vault v0.9.0 log API (after `go get`, readable at `$(go env GOMODCACHE)/github.com/bborbe/vault@v0.9.0/pkg/ops/` and `.../pkg/config/config.go`). Verified signatures:

```go
// pkg/ops/log_path.go
type PageType string
const (
    PageTypeTopic PageType = "topic"
    PageTypeGoal  PageType = "goal"
    PageTypeTask  PageType = "task"
)
func LogPath(ctx context.Context, vaultPath string, pageType PageType, pageName string) (string, error)
// returns <vaultPath>/logs/<topics|goals|tasks>/<pageName> Log.md
// refuses unknown pageType and a pageName that is "", ".", "..", contains "/" or "\", or contains ".."

// pkg/ops/log_append.go
type LogAppender interface {
    Append(ctx context.Context, vault *config.Vault, pageType PageType, pageName string, text string) error
}
func NewLogAppender(currentDateTimeGetter libtime.CurrentDateTimeGetter) LogAppender

// pkg/ops/log_tail.go
type LogTailOperation interface {
    Tail(ctx context.Context, vault *config.Vault, pageType PageType, pageName string, n int) ([]string, error)
}
func NewLogTailOperation() LogTailOperation
// missing log file -> empty (non-nil) slice, nil error; reads at most the last 256 KiB

// pkg/ops/log_move.go
type LogMoveOperation interface {
    Execute(ctx context.Context, vault *config.Vault, dryRun bool) (LogMoveResult, error)
}
func NewLogMoveOperation() LogMoveOperation
type LogMoveResult struct {
    DryRun  bool             `json:"dry_run"`
    Moved   []LogMoveItem    `json:"moved,omitempty"`
    Skipped []LogMoveSkipped `json:"skipped,omitempty"`
}
type LogMoveItem struct {
    Page  string `json:"page"`
    Entry string `json:"entry"`
}
type LogMoveSkipped struct {
    Name   string `json:"name"`
    Reason string `json:"reason"`
}
```

`config.Vault` in v0.9.0 carries `Log *config.LogConfig` (`Log.Move *config.LogMoveConfig` with `Topics`, `Goals`, `Tasks bool`) and `GetLogMoveTopics()`, `GetLogMoveGoals()`, `GetLogMoveTasks()` — all false when the block is absent. The move operation itself reads those switches; the CLI only passes `*config.Vault` and `dryRun`.

Coding-plugin docs (in-container paths):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-cli-guide.md` — cobra is the only flag parser.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — `errors.Errorf(ctx, ...)` / `errors.Wrapf(ctx, ...)` from `github.com/bborbe/errors`; never `fmt.Errorf`.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega.
</context>

<requirements>
1. **Pin the vault release (AC5).** From the repo root run `go get github.com/bborbe/vault@v0.9.0`. `go.mod` must contain `github.com/bborbe/vault v0.9.0` and `go.sum` must be updated; do not add `replace` or `exclude` directives. v0.9.0 changes `ops.LintOperation.Execute` / `ExecuteFile` to take `ops.PageType` instead of `string`, and types `ops.PageTypeTask` / `ops.PageTypeGoal` as `ops.PageType`. Update `createGenericLintCommand` in `pkg/cli/cli.go` so its `pageType` parameter is `ops.PageType` (the untyped string literals passed at the existing call sites stay valid); do not change any lint behaviour. `go build ./...` must exit 0.

2. **Create `pkg/cli/log.go`** with the `log` command group and a page resolver. Follow the `create<Noun>Commands` / `create<Noun><Verb>Command` naming and the `archive.go` shape. Wire the group into `NewRootCommand` in `pkg/cli/cli.go` with `rootCmd.AddCommand(createLogCommands(ctx, &configLoader, &vaultName, &outputFormat))`.

   a. `func createLogCommands(ctx context.Context, configLoader *config.Loader, vaultName *string, outputFormat *string) *cobra.Command`
      - `Use: "log"`, `Short: "Read and write page log files"`.
      - Adds the `append`, `tail` and `move` leaf commands.

   b. `func resolveLogPage(ctx context.Context, vault *config.Vault, name string) (ops.PageType, error)`
      - Validate the name through the library's path rule first: call `ops.LogPath(ctx, vault.Path, ops.PageTypeTopic, name)`; if it returns an error, return that error (this refuses empty, `.`, `..`, `/`, `\` and names containing `..`). Return the error as-is (not wrapped in `storage.ErrNotFound`).
      - Check existence of the page file directly in each of the three folders: candidate path `filepath.Join(vault.Path, dir, name+".md")` where `dir` is `vault.GetTopicsDir()` (type `ops.PageTypeTopic`), `vault.GetGoalsDir()` (type `ops.PageTypeGoal`), `vault.GetTasksDir()` (type `ops.PageTypeTask`). A path where `os.Stat` succeeds is a match. Do not parse page contents; existence only.
      - Exactly one match: return its `ops.PageType` and nil error.
      - Zero matches: return an error naming the page name that wraps `storage.ErrNotFound` (from `github.com/bborbe/vault/pkg/storage`), e.g. `errors.Wrapf(ctx, storage.ErrNotFound, "page %q not found in vault %s", name, vault.Name)`. The `storage.ErrNotFound` class is what lets `ops.NewVaultDispatcher().FirstSuccess` continue to the next vault.
      - Two or more matches: return a plain error (`errors.Errorf`) naming the page name and every matched file path, e.g. `errors.Errorf(ctx, "page %q is ambiguous: found in %s and %s", name, path1, path2)`. This is a hard error, not an `ErrNotFound`.

   c. `log append <page> --text <text>` (AC1)
      - `Use: "append <page>"`, `Args: cobra.ExactArgs(1)`.
      - Add a string flag `--text`; make it required (`cmd.MarkFlagRequired("text")`, or return an error naming `--text` when it is absent or empty).
      - Resolve vaults with `getVaults(ctx, configLoader, vaultName)`; run through `ops.NewVaultDispatcher().FirstSuccess` with a callback per vault:
        1. `pageType, err := resolveLogPage(ctx, vault, pageName)`; return err on failure.
        2. `if err := ops.NewLogAppender(libtime.NewCurrentDateTime()).Append(ctx, vault, pageType, pageName, text); err != nil { return err }`.
        3. `logPath, err := ops.LogPath(ctx, vault.Path, pageType, pageName)`; return err on failure.
        4. Plain output: `fmt.Println(logPath)` (prints the log path on its own line).
        5. JSON output (`OutputFormat(*outputFormat).IsJSON()`): `return PrintJSON(map[string]any{"path": logPath})` — the JSON object carries exactly the `path` key (AC1: `{"path": "<log path>"}`).
      - Error handling: after `FirstSuccess` returns a non-nil error, if the output format is JSON print `map[string]any{"success": false, "error": err.Error()}` once via `PrintJSON` (ignore the print error) and still return the error so the command exits non-zero; plain mode returns the error unchanged (`Execute` prints it to stderr and exits 1). Print the JSON error object once, outside the per-vault callback, so a multi-vault miss does not print one object per vault. Never swallow an error by returning nil.

   d. `log tail <page> [-n N]` (AC3)
      - `Use: "tail <page>"`, `Args: cobra.ExactArgs(1)`.
      - Add an int flag with shorthand `-n`, default 20: `cmd.Flags().IntVarP(&lines, "lines", "n", 20, "number of newest entries to print")`.
      - `getVaults` + `ops.NewVaultDispatcher().FirstSuccess` callback: resolve the page with `resolveLogPage`; call `entries, err := ops.NewLogTailOperation().Tail(ctx, vault, pageType, pageName, lines)`; return err on failure.
      - Plain output: print each entry with `fmt.Println(entry)` in the order returned (oldest to newest, one entry per line). When the slice is empty, print nothing.
      - JSON output: `PrintJSON(entries)` — a JSON array of the entry texts. If `entries == nil`, use `[]string{}` so the JSON is `[]`, never `null`.
      - A missing log file returns an empty slice and nil error from `Tail`: print nothing and exit 0.
      - Error handling follows the same JSON error convention as `log append`: after the dispatcher returns a non-nil error, print `{"success": false, "error": ...}` once when JSON and return the error.

   e. `log move [--dry-run]` (AC4)
      - `Use: "move"`, `Args: cobra.NoArgs`; bool flag `--dry-run` default false (`"print the entries that would move without writing"`).
      - `getVaults(ctx, configLoader, vaultName)`; iterate every resolved vault (like `createGenericLintCommand` does). Per vault call `result, err := ops.NewLogMoveOperation().Execute(ctx, vault, dryRun)`; on error return it after printing the JSON error object once when the output format is JSON (same convention as `log append`).
      - Plain output per vault:
        - For each `item` in `result.Moved`: when `dryRun` print `would move <item.Page>: <item.Entry>`; otherwise print `moved <item.Page>: <item.Entry>`.
        - For each `skip` in `result.Skipped`: print `skipped <skip.Name>: <skip.Reason>` (both dry-run and real run; the exact `skipped <page name>: <reason>` line is pinned by AC4).
      - JSON output per vault: `PrintJSON(result)` (the library struct already carries `dry_run`, `moved`, `skipped`).
      - With no `log` config block the operation returns an empty result: plain mode prints nothing and exits 0.
      - The CLI must not create directories or files for `log move`, and must never call a write path itself; `--dry-run` is passed straight to the operation, which writes nothing.

3. **Add tests in a new file `pkg/cli/log_test.go`** (`package cli_test`, Ginkgo v2 / Gomega, no mocks: drive `cli.Run(ctx, []string{...})` against real temp vault + temp config files, capturing stdout with the `os.Pipe` pattern from `pkg/cli/task_check_name_test.go`). Name every top-level `Describe` so the string `Log ` appears at its start — e.g. `Describe("Log append", ...)`, `Describe("Log page resolution", ...)`, `Describe("Log tail", ...)`, `Describe("Log move", ...)` — so `-ginkgo.focus="Log "` selects all of them. The suite sets `time.Local = time.UTC` in `pkg/cli/cli_suite_test.go`, so today's date in a test is `time.Now().Format("2006-01-02")`.

   - **Log append (AC1)**:
     - Fixture: a temp vault with `23 Topics/`, `24 Goals/`, `25 Tasks/` and a config naming those `topics_dir`, `goals_dir`, `tasks_dir`; a topic page `23 Topics/Fleet.md` with frontmatter (include a `Tags:` line so the link insertion point is deterministic).
     - Run `log append Fleet --text "did the thing"` (with `--config` and `--vault test`): assert error nil; stdout equals `<vault>/logs/topics/Fleet Log.md\n`; the log file bytes equal `---\npage_type: log\n---\n\n- <today> — did the thing\n`; the page now contains the line `Log: [[Fleet Log]]` and its other bytes are preserved.
     - Run append a second time: assert exactly one `Log: [[Fleet Log]]` line exists in the page and the log file holds both entry lines.
     - Run with `--output json`: decode stdout with `json.Unmarshal` into a map and assert `path` equals the log path.
   - **Log page resolution (AC2)**:
     - A page in `topics_dir`, one in `goals_dir` and one in `tasks_dir` each resolve: append to each succeeds and writes under `<vault>/logs/topics/`, `<vault>/logs/goals/` and `<vault>/logs/tasks/` respectively.
     - A name in no folder returns a non-nil error whose message contains the name; no log file is created and no page is modified.
     - A name present in two folders (same stem in `topics_dir` and `goals_dir`) returns a non-nil error whose message contains both file paths; nothing is written.
     - A name containing `/` or `..` returns a non-nil error and writes nothing.
   - **Log tail (AC3)**:
     - Fixture: a log file holding 25 dated entries (`- 2026-12-01 — entry 01` …) under `<vault>/logs/topics/<page> Log.md`.
     - `log tail "<page>" -n 20` prints the newest 20 entries oldest to newest, one per line (assert the full stdout).
     - With no `-n` flag the default prints the newest 20.
     - `-n 3` prints the newest 3.
     - `--output json` decodes to a JSON array of the newest 20 entry strings.
     - A page with no log file prints nothing (empty stdout) and returns nil error.
   - **Log move (AC4)**:
     - Fixture: one topic page, one goal page and one task page each with parseable frontmatter and a `# Progress` section holding one dated entry (e.g. `- 2026-12-01 — topic entry`), plus a config with configurable `log.move` switches.
     - With no `log` block: `log move` moves nothing — no files under `<vault>/logs/`, and all three page files are byte-identical to before.
     - With `log.move.topics: true` only the topic entry moves: `<vault>/logs/topics/<topic> Log.md` exists with the log frontmatter and the entry; the topic page no longer contains the entry and now contains `Log: [[<topic> Log]]`; the goal and task pages are byte-identical and have no log files.
     - With `log.move.goals: true` only the goal moves; with `log.move.tasks: true` only the task moves.
     - An unparseable page (e.g. a page with no frontmatter block or invalid YAML frontmatter) in a switched-on folder prints a stdout line starting `skipped <page name>: ` and stays byte-identical, with no log file written for it.
     - `log move --dry-run` with `log.move.topics: true` prints every entry it would move (stdout contains `would move <topic page>: <entry>`), creates no log file and leaves every page byte-identical.
     - Each case asserts which log files exist, the page bytes after the run, and the printed skip line where applicable.

4. **Register the commands in the integration command table.** In `integration/cli_test.go`, inside the `command registration` `DescribeTable`, add a `// Log subcommands` block with `Entry("log append", "log", "append")`, `Entry("log tail", "log", "tail")`, and `Entry("log move", "log", "move")`. Do not add other integration tests.

5. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk AC1–AC5 against the changed files.
</requirements>

<constraints>
- The `log` command group follows the existing Cobra shape `vault-cli <noun> <verb>` and honours `--vault`, `--output plain|json` and `--config`.
- The log operations are called from `github.com/bborbe/vault/pkg/ops` (`ops.LogAppender`, `ops.LogTailOperation`, `ops.LogMoveOperation`, `ops.LogPath`); no log file format, entry format, log path or log-link insertion logic is re-implemented in `vault-cli`.
- The existing `pkg/cli` tests stay green and `go test ./...` exits 0.
- No config file in this change sets `log.move` true — do not edit any vault config in the repo (test fixtures may set the switches in their temp config files only).
- Do not add a README section, a `docs/` page or a `CHANGELOG.md` entry in this prompt — the follow-up prompt owns docs and changelog.
- `pkg/cli` owns all output formatting; log operations are never given stdout writers, and the CLI never writes vault files directly for log operations.
- Use `github.com/bborbe/errors` (`errors.Errorf`, `errors.Wrapf`), never `fmt.Errorf`; never `context.Background()` inside `pkg/`.
- Every new exported type or function carries GoDoc; command builders stay unexported and follow `create<Noun><Verb>Command`.
- Do not change `ops.LintOperation` behaviour or any lint rule while adapting the `PageType` signature; only the parameter type changes.
- Do NOT commit — dark-factory handles git.
- Do NOT use `git` commands — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/cli -run TestSuite -ginkgo.focus="Log " -ginkgo.v
go build ./...
grep -n 'github.com/bborbe/vault v0.9.0' go.mod
go doc github.com/bborbe/vault/pkg/ops LogAppender
```
All must exit 0, and the focused test run must list the `Log append`, `Log page resolution`, `Log tail` and `Log move` cases.
</verification>
