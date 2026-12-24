---
status: completed
spec: [074-archive-cleanup]
summary: Added the optional per-vault archive config block with validation, the archive cleanup operation skeleton using its own bare cache clone, the vault-cli archive cleanup command with flags and output formatting, focused config/ops/CLI tests, integration registration, README docs and a CHANGELOG entry.
execution_id: 3a0ca03f-401b-57ed-bd7e-f0601cbd4828-exec-303-spec-074-archive-config-cleanup-skeleton
dark-factory-version: dev
created: "2026-12-23T22:45:00Z"
queued: "2026-12-23T21:41:55Z"
started: "2026-12-24T08:43:59Z"
completed: "2026-12-24T08:56:22Z"
---

# Add the per-vault archive setting and the `archive cleanup` command skeleton

<summary>
- A vault entry can carry an optional archive setting: whether archiving is on and after how many days a finished page may move.
- A vault with no archive block behaves exactly as today: archiving is off and nothing is moved.
- Enabling archiving without a positive day count fails config loading with an error that names the day-count setting.
- `vault-cli archive cleanup` exists with its flags and defaults, and on a vault with archiving off prints `archive: disabled` and exits 0 without touching any repository.
- When archiving is on, the command fetches the remote into its own cache clone, never into the operator's vault checkout, and reads the remote URL and branch from the checkout read-only.
- A dry run prints the plan without writing, committing or pushing.
- All new behaviour is covered by focused tests in the config, operations and CLI suites.
- No config in the repository enables archiving.
</summary>

<objective>
Add the per-vault `archive` configuration block (off by default, validated when enabled) and the `vault-cli archive cleanup` command shell: disabled refusal, its own bare cache clone under the cache directory, the cleanup flags and defaults, and the dry-run/summary output shape — so later prompts can implement the move rules and batching against a stable command and operation contract.
</objective>

<context>
Read `CLAUDE.md` for project conventions, `docs/development-patterns.md` for the package/CLI/test layout and the `pkg/ops` library-layer rule, and `docs/output-formatting.md` for output conventions.

Read these files before implementing:

- `pkg/config/config.go` — `Vault`, the `Load` method (`configLoader.Load`) and its normalization loop, `GetVault`, `FindConfigDir`; the `Notification` struct is the precedent for an optional block on `Config`/`Vault`.
- `pkg/config/config_test.go` — how temp config files are written and loaded with `config.NewLoader(path).Load(ctx)`.
- `pkg/ops/rollup_weekly.go`, `pkg/ops/goal_task_link_sync.go` — operation interface/constructor/struct pattern, `libtime.CurrentDateTime` injection, `github.com/bborbe/errors` wrapping.
- `pkg/ops/goal_task_link_sync.go` — `NewGoalTaskLinkSyncOperation(libtime.CurrentDateTime)` and option/result struct shapes.
- `pkg/cli/goal_task_link_sync.go` — `createSyncTaskLinksCommand`, `exitCodeError` (`code`, `err`, `ExitCode()`), `PrintJSON` usage, plain formatter.
- `pkg/cli/cli.go` — `NewRootCommand` (where the new command is wired), `createRollupCommands` / `createSyncTaskLinksCommand` wiring, `createConfigListCommand` and `configListEntry` (embeds `*config.Vault` so a new JSON-tagged field is emitted automatically).
- `pkg/cli/config_test.go` — `captureStdout` helper and `cli.Run(ctx, []string{"--config", configPath, ...})` test shape.
- `pkg/ops/ops_suite_test.go`, `pkg/config/config_suite_test.go`, `pkg/cli/cli_suite_test.go` — Ginkgo v2 / Gomega suites (`-run TestSuite -ginkgo.focus=...`).
- `pkg/storage/base.go` — `ParseFrontmatterMap` (exported, used by later prompts).
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — use `github.com/bborbe/errors` (`errors.Wrap`, `errors.Errorf`), never `fmt.Errorf`.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-doc-best-practices.md` — GoDoc on every exported type, function and method.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega conventions.

Note on paths: the repo runs with `workflow: worktree`, so `.git` is masked in the container and `ROOTDIR` is empty for `make`. Every `make` call in `<verification>` must pass `ROOTDIR=/workspace`; never run `git` in `<verification>`.
</context>

<requirements>
1. **`pkg/config/config.go` — archive setting**:
   a. Add an exported struct:
      ```go
      // ArchiveConfig is the optional per-vault archive setting. An absent
      // Archive field (nil) means archiving is off.
      type ArchiveConfig struct {
          Enabled   bool `yaml:"enabled"      json:"enabled"`
          AfterDays int  `yaml:"after_days,omitempty" json:"after_days,omitempty"`
      }
      ```
   b. Add to `Vault`:
      ```go
      Archive *ArchiveConfig `yaml:"archive,omitempty" json:"archive,omitempty"`
      ```
      Keep every existing field unchanged; this change is additive.
   c. In `configLoader.Load`, after the vault-key normalization loop and before returning `&config, nil`, validate every vault entry: when `vault.Archive != nil && vault.Archive.Enabled && vault.Archive.AfterDays < 1`, return an error that names both the vault key and `after_days` (e.g. `errors.Errorf(ctx, "vault %s: archive.after_days must be at least 1 when archive is enabled", key)`). `enabled: false` (or an absent block) never fails, whatever `after_days` holds. Because `GetVault` and `GetAllVaults` call `Load`, every load path fails this way.
   d. Do not change `config list` plain output. `config list --output json` must carry the `archive` block when present (the embedded `*config.Vault` in `configListEntry` does this automatically with the JSON tags).

2. **Config tests — `pkg/config/archive_config_test.go`** (every `Describe`/`Context`/`It` name contains `Archive` so `-ginkgo.focus=Archive` selects it):
   - no `archive` block → `Load` succeeds and `vault.Archive` is nil (off).
   - `archive: {enabled: false}` with no `after_days` → loads off, no error.
   - `archive: {enabled: true, after_days: 7}` → loads with `Enabled == true` and `AfterDays == 7`.
   - `archive: {enabled: true}` (missing `after_days`) → `Load` fails, error message contains `after_days`.
   - `archive: {enabled: true, after_days: 0}` → `Load` fails, error message contains `after_days`.
   - `archive: {enabled: true, after_days: -1}` → `Load` fails, error message contains `after_days`.
   Use temp config files with `os.WriteFile` and `config.NewLoader(path).Load(ctx)`, following `pkg/config/config_test.go`.

3. **Archive cleanup operation skeleton — `pkg/ops/archive_cleanup.go`**:
   Define these exported contracts exactly (later prompts extend the same types):
   ```go
   // ArchiveGitRunner runs git with a literal argv (never through a shell).
   // dir is the working directory; env is appended to os.Environ(); stdin is
   // passed to the command. stdout and stderr are returned separately even on
   // error. The command must use exec.CommandContext so ctx cancellation kills it.
   type ArchiveGitRunner interface {
       Run(ctx context.Context, dir string, env []string, stdin []byte, args ...string) (stdout []byte, stderr []byte, err error)
   }

   // NewExecArchiveGitRunner returns the real git runner.
   func NewExecArchiveGitRunner() ArchiveGitRunner

   // ArchiveCleanupOptions configures one archive cleanup run.
   type ArchiveCleanupOptions struct {
       VaultPath         string
       VaultName         string
       TasksDir          string
       GoalsDir          string
       Enabled           bool
       AfterDays         int
       DryRun            bool
       MaxPagesPerCommit int
       MaxPagesPerRun    int
       MaxAttempts       int
       // CacheRoot is the base archive cache directory; the cache clone lives at
       // <CacheRoot>/<VaultName>. Empty means the default base:
       // $XDG_CACHE_HOME/vault-cli/archive when XDG_CACHE_HOME is non-empty,
       // otherwise $HOME/.cache/vault-cli/archive.
       CacheRoot string
   }

   // ArchiveMove is one page move. From and To are relative to tasks_dir.
   type ArchiveMove struct {
       Name       string `json:"name"`
       From       string `json:"from"`
       To         string `json:"to"`
       FinishDate string `json:"finish_date"`
   }

   // ArchiveSkipped reports a page the run could not place.
   type ArchiveSkipped struct {
       Name   string `json:"name"`
       Reason string `json:"reason"`
   }

   // ArchiveCleanupResult is the structured outcome of one run.
   type ArchiveCleanupResult struct {
       Enabled        bool             `json:"enabled"`
       DryRun         bool             `json:"dry_run"`
       Moved          int              `json:"moved"`
       Pushes         int              `json:"pushes"`
       Attempts       int              `json:"attempts"`
       ElapsedSeconds float64          `json:"elapsed_seconds"`
       Moves          []ArchiveMove    `json:"moves,omitempty"`
       Skipped        []ArchiveSkipped `json:"skipped,omitempty"`
   }

   // ArchiveCleanupOperation moves eligible finished task pages into dated archive folders.
   type ArchiveCleanupOperation interface {
       Execute(ctx context.Context, options ArchiveCleanupOptions) (ArchiveCleanupResult, error)
   }

   // NewArchiveCleanupOperation creates the operation. currentDateTime supplies
   // "now" for eligibility; git runs through the injected runner.
   func NewArchiveCleanupOperation(
       currentDateTime libtime.CurrentDateTime,
       git ArchiveGitRunner,
   ) ArchiveCleanupOperation
   ```
   Implement `Execute` for the skeleton:
   a. If `!options.Enabled`, return `ArchiveCleanupResult{Enabled: false}`, `nil` immediately. Do not create directories and do not invoke the git runner.
   b. Validate: `AfterDays >= 1` (error names `after_days`), `MaxPagesPerCommit >= 1` (error names `max-pages-per-commit`), `MaxPagesPerRun >= 1` (error names `max-pages-per-run`), `MaxAttempts >= 1` (error names `max-attempts`). Return the validation error before any git call.
   c. Resolve the cache clone directory: base = `options.CacheRoot` when non-empty; else `$XDG_CACHE_HOME/vault-cli/archive` when `XDG_CACHE_HOME` is non-empty; else `$HOME/.cache/vault-cli/archive`. Clone dir = `filepath.Join(base, options.VaultName)`. Create it (`os.MkdirAll(..., 0700)`). If no bare repo exists there, initialize a bare repo (`git init --bare` with `dir` set to the clone dir) and add origin = remote URL; if it exists, ensure origin points at the remote URL (`git remote get-url origin`, then `git remote add origin <url>` or `git remote set-url origin <url>`).
   d. Read the remote URL from the vault checkout read-only: `git config --get remote.origin.url` with `dir = options.VaultPath`. Read the branch read-only: `git rev-parse --abbrev-ref HEAD` with `dir = options.VaultPath`; error if the result is empty or `HEAD` (detached). Wrap git failures with `errors.Wrapf` naming the git error.
   e. Fetch the branch into the cache clone: `git fetch origin <branch>` with `dir = cloneDir`; resolve the fetched head commit SHA (`git rev-parse FETCH_HEAD`). On fetch failure return an error naming the git error; leave the cache clone at its fetched head and make no remote change.
   f. Never run a mutating git command in `options.VaultPath`. The only commands allowed with `dir == options.VaultPath` are `config --get ...` and `rev-parse --abbrev-ref HEAD`. Never run `reset`, `checkout` or `clean` anywhere in this operation.
   g. Set `ElapsedSeconds` from wall-clock elapsed time (`time.Since`), set `Enabled: true`, `DryRun: options.DryRun`; in this prompt leave `Moves`, `Moved`, `Pushes`, `Attempts` zero. Prompt 2 fills eligibility and batching.
   h. `NewExecArchiveGitRunner` must use `exec.CommandContext(ctx, "git", args...)`, set `cmd.Dir = dir`, append `env` to `os.Environ()`, pass `stdin` as `cmd.Stdin` (a `bytes.NewReader` only when non-nil), capture stdout and stderr in separate buffers, and return both buffers with the command error. Never invoke a shell (`sh -c`, `bash -c`).

4. **CLI — `pkg/cli/archive.go` and wiring in `pkg/cli/cli.go`**:
   a. Add `createArchiveCommands(ctx context.Context, configLoader *config.Loader, vaultName *string, outputFormat *string) *cobra.Command` returning the `archive` parent command with the `cleanup` leaf. Wire it into `NewRootCommand` with `rootCmd.AddCommand(createArchiveCommands(ctx, &configLoader, &vaultName, &outputFormat))`.
   b. `cleanup` flags and defaults: `--dry-run` (bool, default false), `--max-pages-per-commit` (int, default 200), `--max-pages-per-run` (int, default 1000), `--max-attempts` (int, default 5). `--vault` and `--output` are the existing persistent root flags. Validate the three positive integers in the command (or rely on the operation's error) and return an error naming the flag when a value is < 1.
   c. Resolve one vault with `(*configLoader).GetVault(ctx, *vaultName)` (empty name falls back to the config's default vault). Build `ops.ArchiveCleanupOptions` from the vault: `VaultPath: vault.Path`, `VaultName: vault.Name`, `TasksDir: vault.GetTasksDir()`, `GoalsDir: vault.GetGoalsDir()`, `Enabled: vault.Archive != nil && vault.Archive.Enabled`, `AfterDays` from `vault.Archive` when non-nil, plus the flags. Leave `CacheRoot` empty in the CLI so the operation resolves the default cache base.
   d. Construct the operation with `ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), ops.NewExecArchiveGitRunner())`.
   e. Output:
      - `--output json`: `PrintJSON(result)` for every outcome (disabled, dry run, real run).
      - plain, disabled (`!result.Enabled`): print exactly `archive: disabled` followed by a newline.
      - plain, dry run: one line per move `would move <name> -> <to>` (e.g. `would move Task.md -> archive/2026/12/15/Task.md`), then a count line `would move count=<n>` where `<n>` is `len(result.Moves)`.
      - plain, real run: one line per skipped page `skipped <name>: <reason>`, then the summary line `moved=<n> pushes=<n> attempts=<n> elapsed=<s>s` (elapsed with one decimal, e.g. `elapsed=1.2s`).
      Keep formatting in `pkg/cli`; `pkg/ops` must not print to stdout.
   f. Exit codes: disabled and dry run return `nil` (exit 0). A real run with `len(result.Skipped) > 0` returns `exitCodeError{code: 1, err: errors.Errorf(ctx, "archive cleanup skipped %d page(s)", len(result.Skipped))}` (reuse the existing `exitCodeError` type in `pkg/cli/goal_task_link_sync.go`) after printing the result. A real run with no skipped pages returns `nil`.
   g. The `cleanup` command `Long` help must describe the flags, the archive layout `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`, that a disabled vault does nothing, and name `docs/archive.md` as the layout reference (prompt 5 creates that file; do not create it here). Do not write the literal string `enabled: true` in the help text (prompt 5 adds the precondition sentence).

5. **CLI tests — `pkg/cli/archive_test.go`** (every `Describe`/`Context`/`It` name contains `Archive`):
   - Vault with no `archive` block: `cli.Run(ctx, []string{"--config", configPath, "archive", "cleanup", "--vault", "test"})` returns nil (exit 0), captured stdout is exactly `archive: disabled\n`; with `--output json` stdout contains `"enabled": false` and the call returns nil. Use a temp vault that is a real git repository with one commit; assert `git status --porcelain` is empty and the commit count (`git log --oneline`) is unchanged after the command.
   - `config list --output json` for a vault configured with `archive: {enabled: true, after_days: 7}` contains `"archive"` and `"after_days": 7`.
   - Flag validation: `--max-pages-per-commit 0`, `--max-pages-per-run 0`, and `--max-attempts 0` each return an error whose message names the corresponding flag.
   - Enabled vault with a local bare remote (temp dirs): set `GinkgoT().Setenv("XDG_CACHE_HOME", tempCacheDir)`; run `archive cleanup --dry-run --vault test`; assert the cache clone directory `<tempCacheDir>/vault-cli/archive/test` exists, the vault checkout's `git status --porcelain` is empty and its `git log` is unchanged, the remote has no new commit, and the command returns nil. Use a temp config file pointing at the checkout.

6. **Ops tests — `pkg/ops/archive_cleanup_test.go`** (every `Describe`/`Context`/`It` name contains `Archive`):
   Build a fixture helper that creates a temp bare remote, a checkout clone with an initial commit, and a temp cache root, and a recording `ArchiveGitRunner` that wraps `ops.NewExecArchiveGitRunner()` and records `(dir, args)` for every call. Tests:
   - Disabled options: `Execute` returns `Enabled: false`, nil error, and the recording runner records zero invocations.
   - Enabled options with `DryRun: true`: `Execute` fetches into the cache clone, returns `Enabled: true`, `DryRun: true`, zero moves/pushes/attempts; every recorded invocation whose `dir` equals the vault checkout path uses only the read-only subcommands (`config --get ...`, `rev-parse --abbrev-ref HEAD`); no recorded invocation contains `reset`, `checkout` or `clean`; the checkout `git status --porcelain` is empty and its `git log` is unchanged.
   - Option validation: `Enabled: true` with `AfterDays: 0` errors naming `after_days`; `MaxPagesPerCommit: 0` errors naming `max-pages-per-commit`; `MaxPagesPerRun: 0` errors naming `max-pages-per-run`; `MaxAttempts: 0` errors naming `max-attempts`; none of these calls invokes git.
   Tests may use `os/exec` with `git` to create temp repositories; never touch the repo's own `.git` (masked in the container).

7. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–6 against the changed files; confirm `go test -mod=mod ./pkg/config ./pkg/ops ./pkg/cli -run TestSuite -ginkgo.focus=Archive -ginkgo.v` lists every new case.
</requirements>

<constraints>
- `pkg/ops` stays a library layer: structured results only, never stdout. Output formatting stays in `pkg/cli`.
- The config change is additive: `config.Vault` gains an optional `Archive` field; no existing field changes; an absent block means off.
- No config or example in this change enables archiving (`enabled: true` must not appear in `example/config.yaml`, `docs/`, or `README.md`); tests use temp directories and a local bare remote.
- Only `archive cleanup` commits and pushes; every other vault-cli command keeps writing the working tree and leaving the commit to the vault's sync.
- The cleanup command calls the `git` CLI on its own cache clone; it adds no Go git library dependency and no network API client. No mutating git command ever runs in the vault path; never run `reset`, `checkout` or `clean` in the vault path.
- The archive path shape is `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`; the filename never changes; page content is never rewritten by the move.
- Lock fields (`lock_id`, `lock_valid_until`) are read only; vault-cli never writes them.
- Every new exported type and method carries GoDoc. Use `github.com/bborbe/errors` (`errors.Wrap`, `errors.Errorf`), never `fmt.Errorf`.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands in `<verification>` — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/config ./pkg/ops -run TestSuite -ginkgo.focus=Archive -ginkgo.v
go test -mod=mod ./pkg/cli -run TestSuite -ginkgo.focus=Archive -ginkgo.v
```
</verification>
