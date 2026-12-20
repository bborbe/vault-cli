---
status: completed
summary: Made `vault-cli task complete` a no-op on already-completed or aborted tasks (byte-identical file, success result, parent cascade still runs), added regression tests, and recorded the fix under `## Unreleased` in CHANGELOG.md
execution_id: vault-cli-task-complete-idempotent-exec-302-task-complete-idempotent
dark-factory-version: v0.201.4
created: "2026-12-20T22:17:53Z"
queued: "2026-12-20T22:17:53Z"
started: "2026-12-20T22:45:43Z"
completed: "2026-12-20T22:53:29Z"
task: 600db46d-1d94-4ce4-aae7-d60d2e14bc46
---

# Make `vault-cli task complete` idempotent on an already-completed task

<summary>
- Running `vault-cli task complete` on an already-completed task returns success and leaves the task file byte-identical.
- An already-aborted task is likewise left untouched and stays aborted, not flipped to completed.
- A second completion leaves `completed_date`, `metrics_completed_at`, `metrics_interaction_count`, `phase` and every other frontmatter field unchanged.
- The parent-goal cascade still runs on a terminal task, so a parent goal can still close on a later run.
- The recurring-task path and the incomplete-checkbox guard for open tasks are unchanged.
- Regression tests cover completed and aborted fixtures with a clock that advances between the two runs.
- A changelog entry records the fix for the releaser.
</summary>

<objective>
Make `vault-cli task complete` a no-op on a task already at `status: completed` or `status: aborted`: it reports success and still runs the parent-goal cascade, but leaves the task file byte-identical, so the goal round's closure step can run the verb on every tracked page every tick without rewriting completed history.
</objective>

<context>
Read `CLAUDE.md` for project conventions, `docs/development-patterns.md` for the package/test layout and mocks, `docs/dod.md` for the Definition of Done (CHANGELOG placement), and `docs/task-writing.md` § Lifecycle / § The running field for task completion semantics.

Read `pkg/ops/complete.go` — `completeOperation.Execute`: after `FindTaskByName` it handles recurring tasks (`task.Recurring() != ""` → `handleRecurringTask`), then (when `!force`) `checkSubtaskCompletion`, then `setCompletedStatus` (sets `status: completed` unconditionally — it also flips `aborted` → `completed`), `task.SetPhase(domain.TaskPhaseDone.Ptr())`, `SetCompletedDate`, `applyCompletionMetrics`, `WriteTask`, `updateDailyNote`, and finally `applyParentCascade`. There is no terminal-status early return today.

Read `pkg/ops/goal_complete.go` `Execute` — its `if goal.Status() == domain.GoalStatusCompleted || goal.Status() == domain.GoalStatusAborted` early return returns success, runs `cascadeTopics`, and returns without writing — and `pkg/ops/topic_complete.go` `Execute`, which early-returns success on `completed`/`aborted` without a write (topics have no parent cascade). Mirror that shape for the task.

Read `pkg/ops/complete_test.go` — in particular the `Describe("Closure gate: goal_close_exempt is inert", ...)` block's temp-vault fixture (`os.MkdirTemp`, `storage.NewTaskStorage(&storage.Config{TasksDir: "Tasks"})`, `libtime.NewCurrentDateTime()` + `currentDateTime.SetNow(...)`) and the mocked collaborators (`mocks.DailyNoteStorage`, `mocks.InteractionCounter`, `mocks.GoalCompleteOperation`).

Read `pkg/domain/task_status.go` for `TaskStatusCompleted` / `TaskStatusAborted`. The task's status accessor is `task.Status()` (promoted from `TaskFrontmatter.Status()` in `pkg/domain/task_frontmatter.go`; `Task` embeds `TaskFrontmatter` in `pkg/domain/task.go`).
</context>

<requirements>
1. In `pkg/ops/complete.go` `completeOperation.Execute`, add a terminal-status early return after the recurring-task branch and before the subtask check and any write:
   - Condition: `task.Status() == domain.TaskStatusCompleted || task.Status() == domain.TaskStatusAborted`.
   - On match: build `result := MutationResult{Success: true, Name: task.Name, Vault: vaultName}`, call `c.applyParentCascade(ctx, vaultPath, task, vaultName, &result)`, and return `result, nil`.
   - Do NOT call `setCompletedStatus`, `SetPhase`, `SetCompletedDate`, `applyCompletionMetrics`, `WriteTask` or `updateDailyNote` on this path. The task file and its `phase`, `completed_date`, `metrics_completed_at`, `metrics_interaction_count` and every other field stay exactly as found.
   - The early return applies whether or not `force` is set. `force` continues to bypass only `checkSubtaskCompletion` for non-terminal tasks, unchanged.
   - The recurring-task branch (`if task.Recurring() != ""`) stays first and unchanged.
   - Keep `applyParentCascade` running so a parent goal that did not close on the first run can still close on a later tick (same as the terminal early return in `goal_complete.go`, which still runs `cascadeTopics`; `topic_complete.go` has no parent cascade).
2. Add a regression test `Describe` block in `pkg/ops/complete_test.go` using the real `storage.NewTaskStorage` temp-vault fixture (follow the existing real-file `Describe` block) and the existing mocks. It must:
   - Write a fixture task file whose frontmatter already reads `status: completed`, `phase: done`, a fixed `completed_date`, `metrics_completed_at` and a fixed `metrics_interaction_count` (values distinct from the injected clock's now).
   - Run `completeOp.Execute(...)` twice; between the two calls advance the injected `libtime.NewCurrentDateTime()` clock to a later time (e.g. `SetNow` 2026-03-03T13:00:00Z for the first call and 2026-03-04T09:00:00Z for the second), so a rewrite would change `completed_date`/`metrics_completed_at`.
   - Assert both calls return `err == nil`, `result.Success == true`, and the same `result.Name`.
   - Read the task file bytes after the first call and after the second call and assert they are byte-identical (e.g. `Expect(after).To(Equal(before))`), and that the frontmatter still carries the original `completed_date`, `metrics_completed_at`, `metrics_interaction_count` and `status: completed`.
   - Cover `status: aborted` with a second fixture: capture the fixture bytes before `Execute`, and assert the file is byte-identical to those pre-run bytes afterwards and `status` still reads `aborted` (not flipped to `completed`).
   - Include one terminal run with `force = true` and assert the same success, byte-identity and no write.
   - Cover the parent cascade on the terminal path: give one terminal fixture a `goals:` frontmatter entry and assert `mockGoalCompleteOperation.ExecuteCallCount()` is 1 (the cascade ran), `result.Parents` has one entry with `Name: "Test Goal"` and `Result: ops.ParentResultCompleted`, while `mockDailyNoteStorage.WriteDailyNoteCallCount()` is 0 and the task file bytes are unchanged.
   - The existing first-completion tests stay green and unchanged.
3. Add a `## Unreleased` section to `CHANGELOG.md` directly below the preamble block (the `All notable changes…` line and the `* MAJOR / MINOR / PATCH` lines) and above `## v0.224.1`, with exactly one `- fix:` bullet in the existing long-form style describing that `vault-cli task complete` on an already-`completed` or `aborted` task is now a no-op that leaves the file byte-identical and still runs the parent cascade. Ensure `grep -c '^## Unreleased$' CHANGELOG.md` prints `1` — do not add a second heading.
4. Do not change `--force` semantics for non-terminal tasks, the recurring-task path, `goal_complete.go`, `topic_complete.go`, or the `task complete` CLI help text.
5. Self-check before finishing: re-run `<verification>` and confirm it passes; walk requirements 1–4 against the changed files.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass unchanged.
- Do not rename `## Unreleased` → `## vX.Y.Z` and do not bump `.claude-plugin/*` versions; `github-releaser-agent` owns the release commit.
- Do not touch `pkg/ops/goal_complete.go`, `pkg/ops/topic_complete.go`, `pkg/ops/closure_gate.go`, or `pkg/ops/objective_complete.go` beyond reading them for the pattern (objective completion idempotency is out of scope).
- If any caller depends on `task complete` refreshing metrics or `completed_date` on a terminal task, report it rather than dropping the behavior silently.
- `pkg/ops/` stays a library layer: structured results only, never stdout.
- Every new exported type and method carries GoDoc.
- Do NOT use `git` commands — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
```
Must pass.
</verification>
