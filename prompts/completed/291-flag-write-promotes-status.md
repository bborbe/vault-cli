---
status: completed
summary: Promote flagged next/backlog/todo rows to in_progress in the same flag write for tasks and goals, and stop task update demoting flagged rows; tests and make precommit pass.
execution_id: vault-cli-exec-291-flag-write-promotes-status
dark-factory-version: v0.201.1
created: "2026-12-06T16:30:00Z"
queued: "2026-12-06T19:35:27Z"
started: "2026-12-06T19:37:35Z"
completed: "2026-12-06T19:43:07Z"
---

# Promote a flagged next/backlog row to in_progress at the flag write

<summary>
- A flag write on a task or goal at `next` or `backlog` also sets its status to `in_progress`, in the same single write
- The promotion is one-directional: an already-`in_progress` row stays `in_progress`, and a flagged row at `completed` / `aborted` / `hold` is never touched
- Running `task update` on a flagged task with no ticked checkboxes no longer drops it back to `next`
- An unflagged `next` row is unchanged — `next` keeps its meaning
- The vault UI inherits the change because its flag toggle goes through the same write path
- Tests cover task and goal; `make precommit` passes
</summary>

<objective>
Make a flag write keep a task's or goal's status consistent with the flag — promote `next`/`backlog` to `in_progress` at the flag write — and stop `task update` from demoting a flagged task to `next`, so the flagged-open selector no longer skips an operator-flagged row parked at `next` or `backlog`.
</objective>

<context>
Read CLAUDE.md for project conventions.

This change is audit-driven and has no spec; the two write sites and the selector that consumes them are named below.

Read these files before implementing:
- `pkg/ops/frontmatter.go`:
  - `frontmatterSetOperation.Execute` — the task `set` path. The `if key == "flag" { ... writeFlagProvenance(...) }` block (after the refusal guards, before `previousAssignee`) is where the task promotion belongs: it already runs only for the flag key and already composes extra keys onto `task.FrontmatterMap` before the single `WriteTask`.
  - `writeFlagProvenance` — records `flag_set_by` / `flag_set_at`. Do not change its behaviour; add the promotion beside it.
- `pkg/ops/frontmatter_entity.go`:
  - `goalSetOperation.Execute` — the goal `set` path; its `if key == "flag" { ... writeFlagProvenance(... "goal" ...) }` block is the same shape and needs the same promotion on `goal.FrontmatterMap`.
  - `topicSetOperation.Execute` — the topic `set` path. Topics have only `TopicStatusInProgress` / `TopicStatusCompleted` (`pkg/domain/topic.go`), no `next`/`backlog`; `topicSetOperation` does not call the helper, so a topic keeps its status.
- `pkg/ops/update.go`:
  - `updateOperation.Execute` — reads the task, counts checkboxes, calls `statusFromProgress`, then `task.SetStatus(target)`. It has no status precondition: a flagged row at `hold` / `aborted` / `completed` with unticked checkboxes would otherwise be re-parked.
  - `statusFromProgress(completed, total int) domain.TaskStatus` — returns `TaskStatusNext` when `completed == 0`.
- `pkg/domain/task_frontmatter.go` and `pkg/domain/goal_frontmatter.go`:
  - `(f TaskFrontmatter) Flag() bool`. A goal has no `Flag()` getter — the shared helper reads the raw `status` key, so it needs none.
  - `Status()` and `SetStatus(...)` on each.
  - Status constants: `domain.TaskStatusNext`, `TaskStatusBacklog`, `TaskStatusInProgress`, `TaskStatusCompleted`, `TaskStatusAborted`, `TaskStatusHold`; `domain.GoalStatusNext`, `GoalStatusBacklog`, `GoalStatusInProgress`, `GoalStatusCompleted`, `GoalStatusAborted`, `GoalStatusHold`.
  - `NormalizeTaskStatus("todo")` returns `TaskStatusNext` (legacy alias) — a legacy `status: todo` task must promote too.
- `pkg/ops/frontmatter_test.go` — the `Describe("FrontmatterSetOperation")` block: `mockTaskStorage`, `domain.NewTask(map[string]any{...}, ...)`, `JustBeforeEach` calling `setOp.Execute(...)`.
- `pkg/ops/frontmatter_entity_test.go` — the goal `set` Describe blocks. The generic `NewGoalSetOperation` block (line ~151) passes `""` for the actor, so a truthy flag write there is refused by `writeFlagProvenance`; add the promotion cases to `Describe("NewGoalSetOperation flag provenance")` (line ~1972) instead — it passes `"operator"` and asserts on the serialized file.
- `pkg/ops/update_test.go` — the `Describe("UpdateOperation")` block.

Read `docs/development-patterns.md` for the ops-layer architecture and output conventions.
Read `docs/task-writing.md` § The approval flag (`flag`) and `docs/goal-writing.md` § The flag (`flag`) — both document this write path and must be updated to say the flag write also promotes `next`/`backlog` to `in_progress`.
</context>

<requirements>
1. Add one shared helper beside `writeFlagProvenance`, named `promoteStatusOnFlag(fm *domain.FrontmatterMap, value string)` (no `ctx` — it performs no I/O), that: returns without writing unless the flag value is truthy (`true` / `yes`, case-insensitive, trimmed — mirror `writeFlagProvenance`'s own normalisation); reads the entity's current raw `status`; when it is `next`, `backlog`, or the legacy `todo` alias, sets `status` to `in_progress` on the same `*domain.FrontmatterMap`. It must never demote, and must leave `completed` / `aborted` / `hold` / any other value untouched. Keep the truthy check in this one place so both callers share it.
2. In `pkg/ops/frontmatter.go`, inside `frontmatterSetOperation.Execute`, in the `if key == "flag"` block: after `writeFlagProvenance` succeeds, call the helper on `&task.FrontmatterMap` with `value`, so the existing single `WriteTask` persists the promoted status with the flag and its provenance.
3. In `pkg/ops/frontmatter_entity.go`, inside `goalSetOperation.Execute`, in the `if key == "flag"` block: after `writeFlagProvenance` succeeds, call the same helper on `&goal.FrontmatterMap` with `value`, so the single `WriteGoal` persists it. Do not add code to `topicSetOperation` — it does not call the helper, so a topic keeps its status.
4. In `pkg/ops/update.go`, change `updateOperation.Execute` so a flagged task is never demoted to `next` by checkbox progress, and a closed/held row is never resurrected. After computing `target := u.statusFromProgress(completed, total)`: if `target == domain.TaskStatusNext` and `task.Flag()` is true, set `target` to the task's current status when that status is `domain.TaskStatusCompleted`, `domain.TaskStatusAborted`, or `domain.TaskStatusHold` (keep it), and otherwise to `domain.TaskStatusInProgress` (covers `next`, `backlog` and `in_progress`). When the guard keeps the current status, skip the `task.SetStatus(target)` call entirely (leave the `status` key untouched) — `SetStatus` re-validates close-out fields, so calling it with `TaskStatusAborted` would error on a pre-existing reason-less aborted row; only call `SetStatus` when `target` changed. Do not change the `completed == total` branch (`TaskStatusCompleted`) or the `completed > 0` branch. `grep -rn "statusFromProgress" pkg/` shows one caller, so the inline guard in `Execute` is valid.
5. Add unit tests:
   - `pkg/ops/frontmatter_test.go`, in the `FrontmatterSetOperation` Describe: a `Context("setting flag on a next row")` — seed a task at `status: next`, `key = "flag"`, `value = "true"`, assert the written task's `Status()` is `domain.TaskStatusInProgress`; a `backlog` seed asserts the same; a legacy `status: todo` seed asserts `TaskStatusInProgress`; an `in_progress` seed asserts it stays `in_progress`; a `status: next` seed with `value = "false"` asserts it stays `TaskStatusNext`; and a `DescribeTable` over `completed`, `aborted`, `hold` asserts each seed keeps its original status. Also assert `flag_set_by` is still written (the promotion must not replace provenance), and add one entry for an agent-set actor (e.g. `agent-x`) asserting the promotion still fires (provenance-agnostic — the consumer's operator-only filter is a separate gate).
   - `pkg/ops/frontmatter_entity_test.go`, in the existing `Describe("NewGoalSetOperation flag provenance")` block (line ~1972 — it passes `"operator"` as the actor and asserts on the serialized file): add a `status: next` goal fixture (parameterise the block's `goalFixture` or add a second one), `key = "flag"`, `value = "true"`, and assert the file read back carries `status: in_progress`; a `backlog` fixture asserts the same; a `completed` fixture asserts it stays `completed`. Add a `status: next` topic, `key = "flag"`, `value = "true"`, actor `"operator"`, asserting it stays `next` (the topic set path does not call the helper).
   - `pkg/ops/update_test.go`, in the `UpdateOperation` Describe: a flagged task whose body has zero ticked checkboxes asserts the written `Status()` is `domain.TaskStatusInProgress`, not `TaskStatusNext`; an unflagged equivalent asserts `TaskStatusNext` (the existing behaviour, unchanged); a flagged task at `status: hold`, one at `status: aborted`, and one at `status: completed`, each with zero ticked checkboxes, assert each keeps its own status (the guard never resurrects a closed or held row). For the aborted seed, include `aborted_reason` and `gate_successor` so `SetStatus` accepts it.
6. Update `docs/task-writing.md` § The approval flag (`flag`) and `docs/goal-writing.md` § The flag (`flag`): state that a truthy flag write promotes `next`/`backlog` (and the legacy `todo` alias) to `in_progress` in the same single write, and that `completed` / `aborted` / `hold` are left untouched.
7. Add a `## Unreleased` entry to `CHANGELOG.md` (create the section above the top released section if absent) describing the promotion; `make precommit` runs `check-changelog`.
8. Run `make test` until green, then `make precommit` once at the end.
</requirements>

<constraints>
- One-directional promotion only: `next`/`backlog`/`todo` → `in_progress`. Never demote; never touch `completed` / `aborted` / `hold`.
- Do NOT change `vault-cli task approve`'s status behaviour — it is correct and tested.
- Do NOT widen the flagged-open selector or change any supervisor file — the fix is in `vault-cli` only.
- Topics are out of scope: `topicSetOperation` does not call the helper, so a topic keeps its status.
- Error handling: `github.com/bborbe/errors` wrapping with `ctx`; never `fmt.Errorf`, never `context.Background()` in `pkg/`.
- Preserve the single-write invariant: flag, provenance and the promoted status must land in one `WriteTask` / `WriteGoal`.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
</constraints>

<verification>
Run `make precommit` — must pass.
Run `grep -n "promoteStatusOnFlag" pkg/ops/frontmatter.go pkg/ops/frontmatter_entity.go` — the helper is defined and called from both the task and the goal set path.
Run `grep -n "task.Flag()" pkg/ops/update.go` — the demotion guard is wired.
Run `grep -c '^## Unreleased$' CHANGELOG.md` — must print `1`.
</verification>
