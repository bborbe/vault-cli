---
status: completed
spec: [073-closure-gate-own-criteria]
summary: Removed the member veto from the closure gate so goal and topic completion decide only on the page's own criteria, dropping task/goal storage dependencies and updating all call sites and tests.
execution_id: vault-cli-closure-gate-own-criteria-exec-299-spec-073-closure-gate-own-criteria
dark-factory-version: v0.201.4
created: "2026-12-20T15:10:00Z"
queued: "2026-12-20T14:17:54Z"
started: "2026-12-20T14:20:38Z"
completed: "2026-12-20T14:27:18Z"
---

# Remove the member veto from the closure gate

<summary>
- Goal and topic completion decide only on the page's own Success Criteria and Definition of Done / Completion Gate.
- An open linked task or an open member goal no longer refuses a goal or topic close.
- Closing a parent never touches a child: the child's status, phase, session and file bytes stay identical.
- A member goal file that does not exist is no longer an error during topic completion.
- The closure gate no longer looks up linked tasks or member goals.
- The goal and topic complete operations no longer require task or goal storage.
- Existing constructor call sites and tests are updated to the new contract.
- New tests cover a parent closing while its children keep running, with byte-identical child files.
- Open-criteria refusals and the absent Definition of Done grandfathering are unchanged.
- The full precommit check passes.
</summary>

<objective>
Make `goal complete` and `topic complete` decide on the page's own `# Success Criteria` plus `# Definition of Done` (goal) or `# Completion Gate` (topic) alone, removing the member veto so a parent closes on its own criteria while every child keeps running untouched.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read these files before implementing:

- `pkg/ops/closure_gate.go` — `checkClosureGate(ctx, kind, content, members)` is the single closure implementation; `closureMember`, `closureMemberItems`, `closureMemberOpen`, `closureSectionItems`, `presentSectionItems`, `absentSectionItems`, `grandfatherDefinitionOfDone`, `findSection`, `sectionCheckboxItems`, `closureCheckboxRegex`, `normaliseDocument`, `frontmatterBody`, `stripFencedBlocks`, `parseGoalSectionMembers`.
- `pkg/ops/goal_complete.go` — `NewGoalCompleteOperation`, `goalCompleteOperation.Execute`, `linkedTaskMembers`, `taskLinkedToGoal`, `cascadeTopics`, `discoveredTopicNames`, `goalSectionNames`.
- `pkg/ops/topic_complete.go` — `NewTopicCompleteOperation`, `topicCompleteOperation.Execute`, `goalMembers`.
- `pkg/ops/export_test.go` — `CheckClosureGate`, `ClosureMember`, `ClosureVerdict` aliases.
- `pkg/ops/closure_gate_test.go`, `pkg/ops/goal_complete_test.go`, `pkg/ops/topic_complete_test.go`, `pkg/ops/goal_topic_membership_test.go`, `pkg/ops/parent_cascade_single_path_test.go` — Ginkgo v2 / Gomega + counterfeiter mocks; constructor call sites.
- `pkg/ops/counts_test.go` — the `read-only behaviour` test is the real-storage fixture pattern (`os.MkdirTemp`, `storage.Config{TasksDir: "Tasks", GoalsDir: "Goals"}`, `storage.NewGoalStorage`, `storage.NewTaskStorage`, file reads compared byte-for-byte).
- `pkg/cli/cli.go` — three constructor call sites: task complete (`createCompleteCommand`), goal complete (`createGoalCompleteCommand`), topic complete (`createTopicCompleteCommand`).
- `integration/cli_test.go` — `Describe("vault-cli goal and topic closure gate", ...)` and the `createTempVaultWithGoals` / `createTempVaultWithTopicPages` helpers.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — use `github.com/bborbe/errors` (`errors.Wrap`, `errors.Errorf`), never `fmt.Errorf`.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-doc-best-practices.md` — GoDoc on exported types and methods.
</context>

<requirements>
1. **`pkg/ops/closure_gate.go`**:
   a. Change `checkClosureGate` to `func checkClosureGate(ctx context.Context, kind closureKind, content string) (closureVerdict, error)` — drop the `members []closureMember` parameter and delete the `items = append(items, closureMemberItems(kind, members)...)` line.
   b. Delete the `closureMember` type, `closureMemberItems`, and `closureMemberOpen`, plus any now-unused imports.
   c. Update the doc comments that describe members: `closureOutcomeOpen` ("at least one box is open"), `closureOutcomeClose` ("every box is ticked"), and `checkClosureGate` (`OpenItems` holds one string per blocking box in document order, sections only).
   d. Leave the section walk, refusal items, absent-DoD grandfathering (`dodRequiredAsOf = "2026-06-26"`), `findSection`, `sectionCheckboxItems`, `closureCheckboxRegex`, and `parseGoalSectionMembers` (still used by goal→topic cascade discovery) unchanged.

2. **`pkg/ops/goal_complete.go`**:
   a. `NewGoalCompleteOperation` becomes `func NewGoalCompleteOperation(goalStorage storage.GoalStorage, currentDateTime libtime.CurrentDateTime, topicCompleteOperation TopicCompleteOperation, topicStorage storage.TopicStorage) GoalCompleteOperation` — drop the task-storage parameter and struct field.
   b. In `Execute`, delete the `var members []closureMember` / `linkedTaskMembers` block and call `checkClosureGate(ctx, closureKindGoal, string(goal.Content))`.
   c. Delete `linkedTaskMembers`. Keep `taskLinkedToGoal` — `pkg/ops/counts.go` (`goalCountsOperation.Execute`) still calls it to count a goal's child tasks; do not delete it.
   d. Keep the `force` parameter on `GoalCompleteOperation.Execute` and its `goalCompleteOperation.Execute` implementation (the interface is unchanged). It no longer alters the gate; state in the `Execute` doc comment that the gate reads only the page's own `# Success Criteria` and `# Definition of Done` and that an open linked task never refuses a close. If the `unparam` linter flags the now-unused parameter, keep the signature and acknowledge the parameter in the body (e.g. `_ = force`) or add `//nolint:unparam` — do not remove it from the interface.
   e. Update stale comments: `Execute`'s "optionally blocking if open tasks exist" and `cascadeTopics`'s sentence claiming a topic's gate requires its member goals terminal — the topic gate now reads only its own sections, and the cascade still runs once the goal is terminal.
   f. Keep the `topics:` / `## Goals` discovery and `cascadeParents` behaviour unchanged.

3. **`pkg/ops/topic_complete.go`**:
   a. `NewTopicCompleteOperation` becomes `func NewTopicCompleteOperation(topicStorage storage.TopicStorage) TopicCompleteOperation` — drop the goal-storage parameter and struct field.
   b. In `Execute`, delete the `goalMembers` call and call `checkClosureGate(ctx, closureKindTopic, string(topic.Content))`.
   c. Delete `goalMembers` and any now-unused imports.
   d. Update the constructor and `Execute` doc comments: the gate reads `# Success Criteria` and `# Completion Gate` alone; member goals are never looked up, and a member goal file that is missing is not an error.

4. **`pkg/ops/export_test.go`**: remove `type ClosureMember = closureMember` and update the comment above `ClosureVerdict`. Keep `CheckClosureGate` (its signature follows the function) and the kind/outcome exports.

5. **Update every constructor call site**:
   - `pkg/cli/cli.go`: the three sites — task complete (`createCompleteCommand`), goal complete (`createGoalCompleteCommand`), topic complete (`createTopicCompleteCommand`). Remove storage variables that become unused at each site (`taskStore` at the goal-complete site, `goalStore` at the topic-complete site); keep `taskStore` at the task-complete site for `NewCompleteOperation`.
   - `pkg/ops/goal_complete_test.go`, `pkg/ops/topic_complete_test.go`, `pkg/ops/goal_topic_membership_test.go`, `pkg/ops/parent_cascade_single_path_test.go` — update the calls and remove mocks/variables that become unused.

6. **Update tests to the new contract**:
   - `pkg/ops/closure_gate_test.go`: drop the `members []ops.ClosureMember` parameter from the `DescribeTable` callback, drop the matching positional `members` argument from every remaining `Entry` (all remaining entries pass `nil` there), and call `ops.CheckClosureGate(ctx, kind, content)`. Delete the entries `member goal not terminal`, `member goal terminal`, `exempt open member does not block`, `exempt open member does not mask a genuine open member`, `exempt member does not mask an open Success Criteria box`, and `unmarked open member still blocks`. Keep every section, box, grandfathering, BOM/CRLF, fence, terminal and frontmatter entry, and keep the `Closure gate Goals section` table.
   - `pkg/ops/goal_complete_test.go`: delete the contexts asserting open linked tasks block — `bracketed goal link blocks completion`, `bare goal link blocks completion`, `aliased goal link blocks completion`, `heading-suffixed goal link blocks completion`, `open todo task blocks completion`, `open in_progress task blocks completion`, `exempt open task does not block completion`, `exempt rows do not mask a genuine open task`, `marker on a task linked to another goal does not affect this goal`, `force bypasses open task check`, `completed tasks do not block`, `tasks linked to other goals do not block`, `zero linked tasks`. Remove `mockTaskStorage` and its `ListTasksReturns` setup. Keep all criteria refusal, close-out, phase, terminal, error and cascade contexts. Add real-storage fixture specs inside a `Describe` whose name contains `Closure` (e.g. `Describe("Closure gate: goal closes on its own criteria", ...)`):
     - A fixture goal whose every `# Success Criteria` and `# Definition of Done` box is `[x]`, with two task files linked through `goals:` at `status: in_progress` and `status: next` (each carrying a `phase` and `claude_session_id`): `Execute` succeeds; the written goal file reads `status: completed`; both task files are byte-identical before and after (read both before `Execute`, compare bytes or `sha256` digests after, and assert status/phase/`claude_session_id` unchanged).
     - Negative control: the same fixture with one open `# Success Criteria` box refuses and the error names that box; the goal file stays `in_progress`; both task files are byte-identical.
   - `pkg/ops/topic_complete_test.go`: remove `mockGoalStorage`. Replace `non-terminal member goal blocks completion` and `member goal missing from the vault blocks completion` with specs asserting an `in_progress` member goal does not block a topic whose own boxes are ticked and that a missing member goal file is not an error. Add real-storage fixture specs inside a `Describe` whose name contains `Closure` (e.g. `Describe("Closure gate: topic closes on its own criteria", ...)`):
     - A fixture topic with all `# Success Criteria` and `# Completion Gate` boxes `[x]` and one `in_progress` goal listed under `## Goals`: `Execute` succeeds; the topic reads `status: completed`; the member goal file is byte-identical before and after.
     - Negative controls: an open `# Completion Gate` box refuses; a non-checkbox list item in `# Completion Gate` refuses; a missing member goal file is not an error and the topic still closes.
   - `integration/cli_test.go` closure-gate `Describe`: update the old-behaviour specs so none asserts member-veto refusal:
     - `goal complete refuses an open task linked as a wikilink` and `goal complete refuses an open task linked as a bare name` → expect exit 0, goal `status: completed`, and the linked task file byte-identical before and after.
     - `topic complete refuses a non-terminal member goal`, `topic complete reads a member under a ### sub-heading inside ## Goals`, `topic complete reads a member under ## inside # Goals` → expect exit 0, topic `status: completed`, and the member goal file byte-identical before and after.
     - Keep the criteria-refusal, grandfathering, terminal no-op, cascade and `open_items` specs unchanged.

7. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–6; confirm the grep absence check prints nothing.
</requirements>

<constraints>
- `checkClosureGate` in `pkg/ops/closure_gate.go` remains the single implementation of the closure rule; `goal complete` and `topic complete` remain its only callers.
- `pkg/ops/` stays a library layer: structured results only, never stdout.
- `NewGoalCompleteOperation` drops its task-storage dependency and `NewTopicCompleteOperation` drops its goal-storage dependency; every constructor call site (production and tests) is updated.
- `MutationResult` field names stay: `Reason`, `Pending`, `InProgress`, `Completed`, `Total`, `OpenItems`.
- `closureMember`, `closureMemberItems`, `closureMemberOpen`, `closureMember.Exempt`, `linkedTaskMembers` and `goalMembers` are deleted, along with any now-unused imports.
- Do NOT change the topic Completion Gate section set, the goal absent-Definition-of-Done grandfathering cutoff (`2026-06-26`), recurring-task completion, the `--force` flag's existence or its TTY guard, or the `incomplete subtasks:` refusal message text.
- Do NOT change the parent closure cascade (`task complete` → goal → topic) or the `parents` report shape.
- Do NOT remove `GoalCloseExempt()` in this prompt and do NOT edit any task file in any vault (a sibling prompt makes the marker inert).
- Every new exported type and method carries GoDoc.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus=Closure -ginkgo.v
! grep -rnE 'closureMember|closureMemberItems|closureMemberOpen|linkedTaskMembers|goalMembers' pkg/ops/*.go
```
</verification>
