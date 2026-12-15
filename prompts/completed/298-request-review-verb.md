---
status: completed
summary: Added vault-cli task request-review (ops operation, CLI command, slash command, complete-task delegation, docs, tests, changelog).
execution_id: vault-cli-request-review-exec-298-request-review-verb
dark-factory-version: v0.201.3
created: "2026-12-15T12:38:47Z"
queued: "2026-12-15T12:38:47Z"
started: "2026-12-15T12:43:38Z"
completed: "2026-12-15T12:59:10Z"
task: 0b16c471-b3a4-40b0-9ec2-f63d643739c7
---

# Add `vault-cli task request-review` — raise `human_review` on purpose

<summary>
- Adds a new `vault-cli task request-review <task-name>` subcommand that moves a task from `phase: execution` to `phase: human_review` deliberately.
- The verb refuses (non-zero exit, phase unchanged) while any `# Tasks` checkbox is still open (`- [ ]` or `- [/]`), so a task with real work left never lands in `human_review`.
- When the only open checkboxes sit in `# Success Criteria` or `# Definition of Done`, the verb succeeds and the task's frontmatter reads `phase: human_review`.
- A task that is not at `phase: execution` is refused with its current phase named and nothing written.
- Adds the matching `/vault-cli:request-review-task` slash command.
- Changes the complete-task command's non-interactive incomplete path to use the new verb instead of setting the phase directly, so `complete-task --non-interactive` no longer forces `human_review` on a task with open `# Tasks` boxes.
- No vault-cli command or agent invokes raw `vault-cli task set … phase human_review` or writes YAML `phase: human_review` directly anymore.
- After this prompt, `make precommit` passes and the release notes carry an `## Unreleased` bullet.
</summary>

<objective>
Add the `task request-review` verb (ops operation + CLI command), its slash command, and the `complete-task` delegation, so `human_review` is raised only on purpose and only when only the operator's verdict is left.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read these files before implementing:

- `pkg/ops/task_approve.go` — the closest template for a task phase-transition operation: interface with a `//counterfeiter:generate` directive, `New…Operation` factory, `Execute(ctx, vaultPath, taskName, vaultName)` reading via `taskStorage.FindTaskByName`, a phase guard whose error names the current and expected phase, `task.SetPhase(...)`, one `taskStorage.WriteTask` call, and `MutationResult{Success: true, Name: task.Name, Vault: vaultName}`.
- `pkg/cli/cli.go` — `createTaskApproveCommand` (around line 3045) is the CLI template: `getVaults`, `ops.NewVaultDispatcher().FirstSuccess`, per-vault `storage.NewConfigFromVault` / `storage.NewTaskStorage`, JSON via `PrintJSON`, and the refusal branch that prints `{"success": false, "error": …}` and returns the error so exit is non-zero in both output modes. `createTaskCommands` (around line 1573) is where subcommands are registered (`cmd.AddCommand(createTaskApproveCommand(...))` near line 1600).
- `pkg/ops/closure_gate.go` — `findSection(body string, heading string) ([]string, bool)` returns the lines of the first level-1 heading with the exact text up to the next level-1 heading; `sectionCheckboxItems(lines []string) ([]string, int)` returns open checkbox items and total count (only `x`/`X` count as done, so `- [ ]` and `- [/]` are open). Reuse these for the `# Tasks` guard — do not write a second checkbox parser.
- `pkg/ops/complete.go` — `checkSubtaskCompletion` (around line 279) and `countCheckboxStates` (around line 433) show the existing incomplete-items result shape and `storage.CheckboxRegex` usage.
- `pkg/domain/task_phase.go` — `TaskPhaseExecution` and `TaskPhaseHumanReview`; `task.Phase()` returns `*domain.TaskPhase` (nil when the key is absent) and `task.SetPhase(ptr)` sets it.
- `commands/complete-task.md` — lines 79 and 102 are the two places that spell `phase human_review` / `phase=human_review`; step 3b is the `--non-interactive` incomplete-items branch.
- `commands/defer-task.md` — a short slash-command template (frontmatter `description`, `argument-hint`, `allowed-tools`; `<objective>`; `<process>` with interactive and non-interactive modes).
- `pkg/ops/task_approve_test.go` and `pkg/cli/task_approve_help_test.go` — the test exemplars (Ginkgo v2 / Gomega; counterfeiter mocks in `mocks/`).
- `~/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — use `github.com/bborbe/errors` `errors.Errorf(ctx, ...)` / `errors.Wrap`, never `fmt.Errorf`.
- `docs/task-writing.md` around line 570 — the phase table row for `ai_review` / `human_review` currently says "Agent-driven (out of vault-cli scope)"; it must name the new verb.
</context>

<requirements>
1. **Add `pkg/ops/task_request_review.go`** — `TaskRequestReviewOperation` interface with `Execute(ctx context.Context, vaultPath string, taskName string, vaultName string) (MutationResult, error)`, a `NewTaskRequestReviewOperation(taskStorage storage.TaskStorage) TaskRequestReviewOperation` factory, and a `//counterfeiter:generate -o ../../mocks/task-request-review-operation.go --fake-name TaskRequestReviewOperation . TaskRequestReviewOperation` directive. Behaviour, in order:
   a. `taskStorage.FindTaskByName(ctx, vaultPath, taskName)`; wrap a find error as `task approve` does.
   b. **Phase guard**: the task's phase must be `domain.TaskPhaseExecution`. If it is absent or any other phase, refuse with `errors.Errorf(ctx, ...)` naming the task, the current phase (or `(none)`) and `execution`; write nothing.
   c. **Open-work guard**: strip the frontmatter block from `task.Content` (the same `normaliseDocument` + `frontmatterBody` helper path as `countsPageBody` in `pkg/ops/counts.go` — `Task.Content` includes frontmatter), then find the `# Tasks` section with `findSection(body, "# Tasks")`. When the section exists, call `sectionCheckboxItems` on its lines; if the open list is non-empty, refuse with `errors.Errorf(ctx, ...)` naming the task and the count of open `# Tasks` boxes (e.g. `refusing to request review of %q: %d open box(es) remain in # Tasks`); write nothing. An absent or empty `# Tasks` section has no open work boxes and passes this guard.
   d. On pass: `task.SetPhase(domain.TaskPhaseHumanReview.Ptr())` and one `taskStorage.WriteTask(ctx, task)` call; return `MutationResult{Success: true, Name: task.Name, Vault: vaultName}`.
   e. A refusal returns `MutationResult{Success: false, Error: err.Error()}, err` — never a written task.

2. **Add the CLI command `createTaskRequestReviewCommand`** in `pkg/cli/cli.go` and register it in `createTaskCommands` beside `approve`/`complete`:
   - `Use: "request-review <task-name>"`, `Args: cobra.ExactArgs(1)`, a `Short` that says it moves a task from execution to human_review when only the operator's verdict remains.
   - Runs the operation per vault via `ops.NewVaultDispatcher().FirstSuccess` over `getVaults(...)`; the operation takes only the task storage (no clock needed).
   - Success JSON: `{"success": true, "name": result.Name, "phase": string(domain.TaskPhaseHumanReview)}` (serialises as `"human_review"`); plain: `✅ Requested review of <name>: phase human_review`.
   - Refusal: print `{"success": false, "error": err.Error()}` in JSON mode and return the error so the exit code is non-zero in both output modes (mirror `createTaskApproveCommand`'s refusal branch).

3. **Add `commands/request-review-task.md`** — frontmatter `description`, `argument-hint: "<task-name> [--non-interactive]"`, `allowed-tools: Bash(vault-cli task request-review:*)`; `<objective>`; `<process>` with the interactive mode (`vault-cli task request-review "{task_name}"`, report success or the refusal message) and the `--non-interactive` mode (`--output json`, return the JSON). Keep it under 100 lines, mirroring `commands/defer-task.md`.

4. **Change `commands/complete-task.md`** so the non-interactive incomplete-items branch (step 3b, line 79) runs `vault-cli task request-review "{task_name}"` instead of `vault-cli task set "{task_name}" phase human_review`, still returning `{"success": false, "reason": "incomplete items"}`; state in the step that the verb decides the phase (moves to `human_review` only when no `# Tasks` box is open; refuses and leaves the phase unchanged otherwise). Update the `<success_criteria>` summary line 102 to match — after this change `grep -cE 'phase[= ]human_review' commands/complete-task.md` must return 0.

5. **Docs**: split the `ai_review` / `human_review` row in `docs/task-writing.md` (around line 570) — keep `ai_review` as "Agent-driven (out of vault-cli scope)" and give `human_review` its own row naming `vault-cli task request-review` (e.g. raised by `vault-cli task request-review` once only the operator's verdict boxes remain). Add `/vault-cli:request-review-task` to the README slash-command table.

6. **Tests**:
   - `pkg/ops/task_request_review_test.go` (Ginkgo v2 / Gomega + counterfeiter mocks), covering at least:
     - execution task with all `# Tasks` boxes ticked and open `# Success Criteria` / `# Definition of Done` boxes → success, `phase: human_review` written;
     - execution task with an open `- [ ]` `# Tasks` box → error, phase stays `execution`, `WriteTask` not called;
     - execution task with an in-progress `- [/]` `# Tasks` box → error, phase stays `execution`, `WriteTask` not called;
     - execution task with no `# Tasks` section → success → `human_review`;
     - task at `phase: planning` (not execution) → error, phase unchanged, `WriteTask` not called.
   - A CLI-level test for `task request-review` — add an `Entry("task request-review", "task", "request-review")` to the command-registration DescribeTable at `integration/cli_test.go:468-510`, plus a JSON-shape case and a refusal case (e.g. task at `phase: planning`) asserting exit non-zero and `{"success": false, "error": …}` in JSON mode.
   - Run `make generate` to produce `mocks/task-request-review-operation.go` (or the counterfeiter directive's output).

7. **CHANGELOG.md**: add one `## Unreleased` bullet prefixed `feat:` describing the verb, the refusal rule, the slash command and the `complete-task` change, ending with `Task: 0b16c471-b3a4-40b0-9ec2-f63d643739c7`.

8. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–7 against the change; confirm `grep -rnE 'task set .*phase[= ]human_review' commands/ agents/` returns nothing and `grep -cE 'phase[= ]human_review' commands/complete-task.md` is 0. (Do not use `git grep` — `.git` is masked in the container under `workflow: worktree`.)
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- Do NOT add a `# Tasks` guard that re-implements checkbox parsing — reuse `findSection` + `sectionCheckboxItems` from `pkg/ops/closure_gate.go`.
- Do NOT change any other command's phase semantics; `complete-task`'s interactive path is unchanged.
- Do NOT hand-bump version JSONs or tag.
- Existing tests must still pass.
- Repo-relative paths only; the sole absolute path is the `/workspace` mount in `<verification>`.
</constraints>

<verification>
Run `ROOTDIR=/workspace make precommit` — must pass.
</verification>
