---
status: verifying
approved: "2026-12-20T13:54:04Z"
generating: "2026-12-20T14:17:45Z"
prompted: "2026-12-20T14:17:45Z"
verifying: "2026-12-20T14:28:22Z"
branch: dark-factory/closure-gate-own-criteria
---

## Summary

- `vault-cli goal complete` and `vault-cli topic complete` refuse to close a page whose own criteria are met while a linked task or member goal is still open.
- `vault-cli task complete` refuses to close a task whose own criteria are met while a `# Tasks` row (or any checkbox outside the gating sections) is still open.
- The closure rule in the vault's model is that only Success Criteria and Definition of Done decide completion: children track work, they are never a gate.
- This change removes the member veto from the closure gate and makes task completion read only its two gating sections, so a parent closes on its own criteria and every running child keeps going.
- The `goal_close_exempt` marker becomes inert and its Go read path is deleted; existing task files are left untouched.

## Problem

The vault's completion model (`50 Knowledge Base/How Topics, Goals and Tasks Finish.md`, rules 1–3) says only Success Criteria and Definition of Done decide completion, and that closing a parent removes only the layer above — every running child keeps going and finishes against its own criteria.

Today `vault-cli` contradicts that model at every level:

- `checkClosureGate` (`pkg/ops/closure_gate.go`) reads the page's own sections and then appends a member veto (`items = append(items, closureMemberItems(kind, members)...)`). `closureMemberOpen` treats a goal's linked tasks (`next`/`todo`/`in_progress`) and a topic's non-terminal member goals as blocking unless the task carries `goal_close_exempt: true`. `goal complete` resolves those members through `linkedTaskMembers`; `topic complete` resolves them through `goalMembers`, and a member goal whose file is missing reads as open.
- `vault-cli task complete` (`pkg/ops/complete.go`) counts every checkbox in the whole file (`countCheckboxStates`), so `# Tasks` rows — work-tracking, not outcome — and boxes in `# Out of Scope` or `# Progress` refuse the task's close.

The workaround the vault has grown is visible in the data: 130 task files in `private-personal/25 Tasks` carry `goal_close_exempt:` in frontmatter, and `goal complete --force` exists to skip the member veto. Both exist only to get past a gate that should not be there.

**Cost of not fixing:** a goal, topic or task whose own criteria are met cannot close while its children or bookkeeping are open, so finishing work waits on task rows and member lists; the exemption marker is per-task and must be re-applied to every newly linked task; and the gate's own answer cannot be trusted as evidence that criteria were read.

## Goal

`vault-cli goal complete`, `vault-cli topic complete` and `vault-cli task complete` decide on the page's own Success Criteria and Definition of Done (a topic: `# Success Criteria` and `# Completion Gate`) alone. An open linked task, an open member goal or an open `# Tasks` row never refuses a close, and closing a parent leaves every child running with its status, phase, session and file bytes unchanged.

## Non-goals

- The vault's `CLAUDE.md` Auto-Complete gate and the `commands/sync-progress.md` whole-file box rule (sibling tasks in the vault).
- Rewriting the 130 task files whose frontmatter carries `goal_close_exempt` — the key stays accepted and inert, no migration.
- Changing the topic Completion Gate section set, the goal absent-Definition-of-Done grandfathering cutoff (`2026-06-26`), recurring-task completion, the `--force` flag's existence or its TTY guard, or the `incomplete subtasks:` refusal message text.
- `objective complete`, `theme complete` and `vision complete`.
- Changing the parent closure cascade (`task complete` → goal → topic) or the `parents` report shape.
- Retrofitting or reopening any already-closed page.

## Assumptions

- The closure model is already written down and does not need re-deciding: only Success Criteria and Definition of Done decide completion, children only track the work, and closing removes only the layer above (`How Topics, Goals and Tasks Finish` § The model, rules 1–3).
- `goal_close_exempt` has exactly one Go reader — `TaskFrontmatter.GoalCloseExempt()` (`pkg/domain/task_frontmatter.go`), consumed only by `linkedTaskMembers` → `closureMember.Exempt`. With the member veto gone nothing reads it.
- Task frontmatter is schemaless: an unknown key in an existing task file is ignored, so leaving `goal_close_exempt: true` in place changes no behaviour.
- The section walk (`findSection`) and checkbox regex (`closureCheckboxRegex`) in `pkg/ops/closure_gate.go` are the one implementation of section-scoped checkbox reading; task completion reuses them rather than adding a second regex.
- A task with no gating sections, or zero checkboxes in both, completes as before (the existing `total == 0` path). The gating sections are the exact level-1 headings `# Success Criteria` and `# Definition of Done` — the same exact level-1 rule the closure gate's `findSection` applies to goals and topics; a heading at another level or spelled differently (e.g. `## Success Criteria`) is not a gating section and its boxes are not counted.
- Checkbox marker semantics for the task gate follow the closure gate's `closureCheckboxRegex` (any bullet marker `-`/`*`/`+`, any single-character box marker): `[x]` and `[X]` count as Completed, `[/]` as InProgress, and every other marker (including `[ ]`) as Pending (open). `Total = Completed + InProgress + Pending`, and the gate refuses when `Pending + InProgress > 0`.
- Task content preparation mirrors the closure gate: normalise BOM/CRLF, strip the frontmatter block when present (content without one is walked as-is), and remove fenced code blocks so a box inside a fence is not counted. An unterminated fence is not a new task refusal reason — the walk reads the lines before the fence; `incomplete_items` stays the only task refusal reason.
- `docs/goal-writing.md` § "Completing a goal" describes the parent cascade (goal → topic, task → goal → topic) and carries no statement that linked tasks block a close, so no docs file changes; the surfaces that describe the old gate are the two command markdowns, `goalCompleteLong` and the `--force` flag help in `pkg/cli/cli.go`.

## Acceptance Criteria

- [ ] **Goal closes on its own SC + DoD while its linked tasks keep running.** A `pkg/ops` test drives the goal complete operation on a fixture goal whose every `# Success Criteria` and `# Definition of Done` box is `[x]` with two tasks linked through `goals:` at `in_progress` and `next`: `Execute` succeeds, the written goal reads `status: completed`, and both linked task files are byte-identical before and after (status, phase, `claude_session_id` unchanged). Negative control: the same fixture with one open `# Success Criteria` box refuses and the refusal names that box; the absent-DoD grandfathering tests stay green. — evidence: `go test ./pkg/ops -run TestSuite -ginkgo.focus=Closure -ginkgo.v` reports ≥ 1 spec passed and lists the named case; the test asserts the byte-identical digests.
- [ ] **Topic closes on its own SC + Completion Gate while its member goals keep running.** A `pkg/ops` test drives the topic complete operation on a fixture topic whose every `# Success Criteria` and `# Completion Gate` box is `[x]` with one `in_progress` goal listed under `## Goals`: `Execute` succeeds, the topic reads `status: completed`, and the member goal file is byte-identical before and after. Negative control: an open Completion Gate box, or a non-checkbox list item in `# Completion Gate`, still refuses. A member goal whose file is missing no longer causes a lookup or a refusal. — evidence: the same `go test` invocation reports ≥ 1 spec passed and lists the named case.
- [ ] **Task closes on its SC + DoD boxes alone; `# Tasks` rows never gate.** A `pkg/ops` test drives the task complete operation on (a) a fixture task with ticked `# Success Criteria` and `# Definition of Done` and one open `# Tasks` row — it completes and writes `status: completed`; (b) a fixture task with one open box in `# Success Criteria` or `# Definition of Done` — it refuses with `Reason: incomplete_items`, the message `incomplete subtasks: N pending, M in-progress` and the `Pending`/`InProgress`/`Completed`/`Total` counts, and `--force` still bypasses; (c) a fixture task with open boxes under `# Out of Scope` and `# Progress` — it completes; (d) marker mapping — `[x]` and `[X]` count Completed, `[/]` counts InProgress, `[ ]` and any other marker (e.g. `[-]`) count Pending, `*`/`+` bullets are counted, and a box inside a fenced code block is not counted; (e) a task whose gating heading is written `## Success Criteria` (not level-1) contributes zero boxes and completes as before; recurring-task tests stay green. — evidence: the same `go test` invocation reports ≥ 1 spec passed and lists the named case.
- [ ] **`goal_close_exempt` is inert.** No Go code reads the key: `grep -rn 'GoalCloseExempt' pkg/` returns 0 lines and `grep -rn --exclude='*_test.go' 'goal_close_exempt' commands/ docs/ pkg/` prints nothing. A fixture task in a `*_test.go` file carrying `goal_close_exempt: true` completes like any other once its SC + DoD are ticked. Existing task files are not edited (Constraints: no task file is edited). — evidence: the grep exit codes and the fixture test case name.
- [ ] **Every surface states the new rule and the stale sentences are gone.** `commands/complete-goal.md`, `commands/complete-task.md` and `goalCompleteLong` in `pkg/cli/cli.go` each contain the literal phrase `children keep running` and name both gating sections (`# Success Criteria` and `# Definition of Done`); `commands/complete-goal.md` states the gate reads those two sections alone; `commands/complete-task.md` step 2's box count reads only the two gating sections; the `goal complete --force` flag help no longer claims open linked tasks block. Negative evidence: `! grep -q 'plus its linked tasks' commands/complete-goal.md`; `! grep -q 'goal_close_exempt' commands/complete-goal.md commands/complete-task.md pkg/cli/cli.go`; `! grep -q 'linked task' <goalCompleteLong constant body>`; `! grep -q 'linked task' commands/complete-goal.md`. — evidence: `grep -c 'children keep running' commands/complete-goal.md commands/complete-task.md pkg/cli/cli.go` prints ≥ 1 for each; `grep -c '# Success Criteria' …` and `grep -c '# Definition of Done' …` print ≥ 1 for each; each `! grep -q …` exits 0.
- [ ] **Precommit green and changelog recorded.** `make precommit` exits 0 (lint, format, generate, tests, checks) and `CHANGELOG.md` carries a `## Unreleased` bullet describing the closure-gate change; the four version strings are untouched (the releaser owns the bump). — evidence: exit code 0 plus `awk '/^## /{sec=$0} /closure gate/{print sec}' CHANGELOG.md` printing `## Unreleased`.
- [ ] **Post-Deploy (Rung-2):** on the released binary, a scratch goal G1 whose `# Success Criteria` and `# Definition of Done` boxes are all `[x]` with an `in_progress` linked task T1 closes via `vault-cli goal complete G1 --vault <scratch>` — exit 0, G1 reads `status: completed`, T1's file `shasum` is identical before and after and T1 still reads `in_progress`; a scratch goal G2 with one open `# Success Criteria` box refuses with a non-zero exit naming that box and stays `in_progress`; then, with G1 already closed, tick T1's SC + DoD and `vault-cli task complete T1 --vault <scratch>` exits 0. — evidence: exit codes, state transitions and before/after `shasum` lines.
  - `deploy_check:` `vault-cli --version | awk '{print $NF}'`
  - `deploy_target:` `$(git describe --tags --abbrev=0)`

## Verification

### Container-executable (runs inside the YOLO container at prompt time)

- `make precommit` — lint, format, generate, tests, checks
- `make test` — unit + integration suite
- `go test ./pkg/ops -run TestSuite -ginkgo.focus=Closure -ginkgo.v` — lists the closure-gate case names
- `grep -c 'children keep running' commands/complete-goal.md commands/complete-task.md pkg/cli/cli.go` — ≥ 1 each
- `grep -rn --exclude='*_test.go' 'goal_close_exempt' commands/ docs/ pkg/` — prints nothing
- `grep -rn 'GoalCloseExempt' pkg/` — returns 0 lines
- `grep -rn 'closureMember\|closureMemberItems\|closureMemberOpen\|linkedTaskMembers\|goalMembers' pkg/ops/*.go` — prints nothing

### Operator-executable (runs on the host after PR merge / release)

- `make install` then `vault-cli --version` — shows the new tag
- The scratch-vault probe in the Post-Deploy AC, run against the installed binary

## Desired Behavior

1. `goal complete` reads only the goal's `# Success Criteria` and `# Definition of Done` sections, with the existing absent-DoD grandfathering (goals created before `2026-06-26`) unchanged. Linked tasks never refuse the close and are not resolved for closure. `goal complete --force` stays accepted with its TTY guard unchanged; its only prior effect (skipping the member veto) is now the gate's default.
2. `topic complete` reads only the topic's `# Success Criteria` and `# Completion Gate` sections (checkbox and non-checkbox list-item rule unchanged). Member goals never refuse the close and are not looked up; a member goal whose file is missing is not an error.
3. Closing a parent leaves every child untouched: no child's status, phase, `claude_session_id` or file bytes change. A parent close never writes, aborts or clears a child.
4. `task complete` without `--force` refuses only when a checkbox in the task's `# Success Criteria` or `# Definition of Done` section is open. A box counts as open unless its marker is `x` or `X`: `[x]`/`[X]` are Completed, `[/]` are InProgress, `[ ]` and any other marker are Pending; `Total = Completed + InProgress + Pending`. Boxes in `# Tasks`, `# Out of Scope`, `# Progress` or any other section never block, and boxes inside a fenced code block are not counted. The two gating sections are matched by exact level-1 heading (the same rule the goal/topic gate uses); a missing or differently-shaped heading contributes zero boxes. The refusal keeps `Reason: incomplete_items`, the `Pending`/`InProgress`/`Completed`/`Total` fields, the `incomplete subtasks: N pending, M in-progress` message, and the `--force` bypass. A task with neither gating section, or zero checkboxes in both, completes as before. Recurring tasks are unchanged: `task complete` on a recurring task still resets checkboxes, reschedules and never consults the closure gate.
5. `goal_close_exempt` is accepted and inert: no Go code reads it; `TaskFrontmatter.GoalCloseExempt()` and its test are removed; existing task files keep the key untouched; a task carrying the key completes like any other once its SC + DoD are ticked.
6. Surfaces state the new rule: `commands/complete-goal.md`, `commands/complete-task.md` and `goalCompleteLong` in `pkg/cli/cli.go` say the gate reads `# Success Criteria` + `# Definition of Done` alone and that children keep running; `commands/complete-task.md` step 2's box count reads only the two gating sections; the `goal complete --force` flag help text no longer claims open linked tasks block.

## Constraints

- `checkClosureGate` in `pkg/ops/closure_gate.go` remains the single implementation of the closure rule; `goal complete` and `topic complete` remain its only callers.
- Task completion's two-section check reuses the section walk (`findSection`), checkbox regex (`closureCheckboxRegex`) and document preparation (`normaliseDocument`, `stripFrontmatter`, `stripFencedBlocks`) in `pkg/ops/closure_gate.go` — no second checkbox regex and no new refusal reason.
- `pkg/ops/` stays a library layer: structured results only, never stdout.
- `NewGoalCompleteOperation` drops its task-storage dependency and `NewTopicCompleteOperation` drops its goal-storage dependency; every constructor call site (production and tests, including `pkg/ops/export_test.go`) is updated.
- `MutationResult` field names stay: `Reason`, `Pending`, `InProgress`, `Completed`, `Total`, `OpenItems`.
- `closureMember`, `closureMemberItems`, `closureMemberOpen`, `closureMember.Exempt`, `linkedTaskMembers` and `goalMembers` are deleted, along with any now-unused imports.
- `TaskFrontmatter.GoalCloseExempt()` and its test are deleted; no task file is edited.
- The topic Completion Gate section set, the goal absent-DoD grandfathering cutoff, recurring-task completion, the `--force` flag, and the `incomplete subtasks:` message text do not change.
- `commands/complete-goal.md`, `commands/complete-task.md` and `pkg/cli/cli.go` are plugin files: the `## Unreleased` CHANGELOG bullet covers the plugin change, and the releaser bumps the four version strings post-merge.
- Every new exported type and method carries GoDoc.

## Failure Modes

| Trigger | Expected behavior | Recovery |
|---|---|---|
| A goal with all SC + DoD ticked has an open linked task | Goal closes; the task keeps its status, phase and session | None needed |
| A topic with all SC + Completion Gate ticked has an `in_progress` or missing member goal | Topic closes; the member goal file is untouched; a missing file is not an error | None needed |
| A task has an open `# Tasks` row but all SC + DoD boxes ticked | Task completes | None needed |
| A task has one open box in `# Success Criteria` or `# Definition of Done` | Refuses with `Reason: incomplete_items`, the `incomplete subtasks:` message and the counts; `--force` from a terminal bypasses | Tick the box, or re-run with `--force` from a terminal |
| A task has no `# Success Criteria` / `# Definition of Done` section (or a heading at another level), or zero boxes in both | Completes as before (total 0) | None needed |
| A task has a box inside a fenced code block under a gating section | Not counted; the task completes if no other box is open | None needed |
| A task carries `goal_close_exempt: true` | Accepted and ignored; closes on its SC + DoD like any other | None needed |
| A recurring task | Reset path unchanged; gate never consulted | None needed |
| A goal with no `# Definition of Done` created before `2026-06-26` | Grandfathered as today | None needed |
| Goal/topic: unterminated code fence or absent section | UNMEASURABLE refusal as today | Repair the page and re-run |

## Security / Abuse

- **Attacker-controllable input:** the vault markdown pages and the page name argument. The gate parses frontmatter and body text only; it executes nothing and interpolates nothing into a shell.
- **Trust boundaries:** the change only narrows what blocks a close (removes a veto, scopes a checkbox count). No new file is written, no path is resolved beyond the existing page lookup.
- **What can hang or retry forever:** nothing — read, decide, single write; no network I/O, no retry loop.
- **What must be validated:** page status is read as today (`completed`/`aborted` remain a no-op); for goals and topics, frontmatter parse failure and an unterminated fence keep refusing as UNMEASURABLE. Tasks have no UNMEASURABLE outcome — `incomplete_items` stays their only refusal reason.

## Suggested Decomposition

| # | Prompt focus | Covers DBs | Covers ACs | Depends on |
|---|---|---|---|---|
| 1 | Remove the member veto: drop the `closureMemberItems` append from `checkClosureGate` and delete the member types/helpers; drop `linkedTaskMembers` + task storage from `goal complete`; drop `goalMembers` + goal storage from `topic complete`; update constructor call sites and existing tests | 1, 2, 3 | 1, 2 | — |
| 2 | Task completion reads only `# Success Criteria` + `# Definition of Done` sections (reuse section walk + checkbox regex); keep refusal fields, message and `--force`; recurring unchanged; update tests | 4 | 3 | — |
| 3 | `goal_close_exempt` inert (delete `GoalCloseExempt()` + its test, fixture with the key closes), surfaces (`commands/complete-goal.md`, `commands/complete-task.md`, `goalCompleteLong` + `--force` flag help in `pkg/cli/cli.go`), `## Unreleased` CHANGELOG bullet | 5, 6 | 4, 5, 6 | prompts 1, 2 |

Rationale: prompt 1 establishes the gate's new contract (sections only); prompt 2 applies the same section-scoped reading to task completion and can run in parallel with prompt 1 (it touches `complete.go` only); prompt 3 removes the now-inert marker and updates every surface that described the old gate, so it must land after both. The Post-Deploy AC is operator-executed after merge and release and is not a prompt.

## Do-Nothing Option

The gate keeps refusing on children and task rows: a goal or topic whose criteria are met waits on bookkeeping, a task whose SC + DoD are ticked waits on its `# Tasks` rows, and every new link re-blocks a close until another `goal_close_exempt` marker is added. The vault keeps two workarounds (`goal_close_exempt`, `--force`) whose only purpose is to get past a rule the model says should not exist.
