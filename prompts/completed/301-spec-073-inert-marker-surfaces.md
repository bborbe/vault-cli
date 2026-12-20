---
status: completed
spec: [073-closure-gate-own-criteria]
summary: Deleted the unused GoalCloseExempt reader, added an inert-marker real-storage fixture test, and updated complete-goal/complete-task commands, goal complete help text and CHANGELOG to describe the criteria-only closure gate.
execution_id: vault-cli-closure-gate-own-criteria-exec-301-spec-073-inert-marker-surfaces
dark-factory-version: v0.201.4
created: "2026-12-20T15:10:00Z"
queued: "2026-12-20T15:30:06Z"
started: "2026-12-20T15:35:11Z"
completed: "2026-12-20T15:38:32Z"
task: 4c6a4ea1-033a-463b-900d-29e3d307f7c5
---

# Make goal_close_exempt inert and state the new closure rule

<summary>
- The exemption marker on task pages is accepted but ignored; no Go code reads it.
- Every user-facing description of goal and task completion now says the gate reads only the page's own criteria and that children keep running.
- The goal completion help and its force flag help no longer mention open linked tasks blocking.
- The task completion command's checklist count reads only the two gating sections.
- A release note entry records the closure-gate change.
- No task file is edited and the version numbers are untouched.
</summary>

<objective>
Delete the now-unused `goal_close_exempt` reader and update every surface that described the old member veto, so the documentation, help text and changelog all state that only `# Success Criteria` and `# Definition of Done` decide a close and children keep running.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read these files before implementing:

- `pkg/domain/task_frontmatter.go` — `TaskFrontmatter.GoalCloseExempt()` and its doc comment; the type is backed by `FrontmatterMap`, so unknown keys survive round-trips without a reader.
- `pkg/domain/task_frontmatter_test.go` — the `Describe("GoalCloseExempt", ...)` block.
- `commands/complete-goal.md` — `<objective>` currently mentions "plus its linked tasks" and the `goal_close_exempt` paragraph; `<process>` and `<success_criteria>` are otherwise correct.
- `commands/complete-task.md` — step 2a's whole-file `grep -cE '^\s*-\s+\[[ x/]\]' "<task-file>"` and step 2b; keep step 3 (including the `task request-review` delegation and its `# Tasks` guard), step 4, passive metrics and the closer-panel text unchanged.
- `pkg/cli/cli.go` — `goalCompleteLong` (the `goal complete --help` constant) and the `--force` flag registration in `createGoalCompleteCommand` (`"Complete even if open tasks are linked to this goal"`).
- `pkg/ops/complete_test.go` — the `Closure` Describe block (sibling prompt 2 adds it); add the inert-marker fixture there or in a new `Describe` whose name contains `Closure`.
- `CHANGELOG.md` — the existing `## Unreleased` flat bullet list; append one new bullet, do not restructure.
- `/home/node/.claude/plugins/marketplaces/coding/docs/changelog-guide.md` — conventional prefix (`feat:`) and flat-list format.
</context>

<requirements>
1. **Delete the Go reader**:
   a. In `pkg/domain/task_frontmatter.go`, delete `GoalCloseExempt()` and its doc comment.
   b. In `pkg/domain/task_frontmatter_test.go`, delete the `Describe("GoalCloseExempt", ...)` block.
   c. Do not add any replacement reader or validation: an unknown `goal_close_exempt` key in a task file is ignored by frontmatter parsing as before.

2. **Inert-marker fixture test** in `pkg/ops/complete_test.go` (inside a `Describe` whose name contains `Closure`, e.g. `Describe("Closure gate: goal_close_exempt is inert", ...)`): write a real task markdown file whose YAML frontmatter carries `goal_close_exempt: true` and whose `# Success Criteria` and `# Definition of Done` boxes are all ticked, load it through real task storage (same real-storage fixture pattern as `pkg/ops/counts_test.go`, `os.MkdirTemp` + `storage.NewTaskStorage`), and assert the task completes like any other and the written file reads `status: completed` with the `goal_close_exempt` key still present in frontmatter. Building the task from an in-memory `domain.NewTaskFrontmatter` map alone is not enough — the fixture must traverse the YAML frontmatter parse/serialise boundary so "accepted and inert" is proven, not just typed.

3. **`commands/complete-goal.md`**:
   - Rewrite `<objective>` so it states the gate reads the goal's `# Success Criteria` and `# Definition of Done` boxes alone, refuses on any open item in those sections, and that children keep running; delete the `goal_close_exempt` paragraph.
   - The file must contain the literal phrases `children keep running`, `# Success Criteria`, and `# Definition of Done`.
   - The file must NOT contain `plus its linked tasks`, `goal_close_exempt`, or `linked task`.
   - Keep `<process>` (verb invocation, exit codes, JSON mode, interactive mode, refusal reporting) and `<success_criteria>` unchanged apart from wording that no longer contradicts the new rule.

4. **`commands/complete-task.md`**:
   - Step 2a: replace the whole-file grep with a section-scoped box count over the task's `# Success Criteria` and `# Definition of Done` sections (exact level-1 headings, each running to the next level-1 heading; boxes in `# Tasks`, `# Out of Scope`, `# Progress`, other sections, and fenced code blocks are not counted). The command must strip fenced code blocks (`` ``` `` / `~~~`) before walking headings (so a `# ` line inside a fence neither counts nor terminates a section), and must count the same markers as the CLI gate: any bullet (`-`, `*`, `+`), `[x]`/`[X]` complete, `[/]` in-progress, any other marker pending. Use a concrete section-walking command (e.g. `awk` that tracks fence state, starts at `^# Success Criteria$` or `^# Definition of Done$`, and stops at the next `^# ` heading outside a fence).
   - Step 2b: describe incomplete items as open boxes in those two gating sections.
   - State that open `# Tasks` rows never block a close and that children keep running.
   - The file must contain the literal phrases `children keep running`, `# Success Criteria`, and `# Definition of Done`; it must NOT contain `goal_close_exempt`.
   - Keep step 3 (including the `task request-review` delegation and its `# Tasks` guard), step 4, the closer panel and passive metrics unchanged.

5. **`pkg/cli/cli.go`**:
   - Rewrite `goalCompleteLong` to state that the gate reads `# Success Criteria` and `# Definition of Done` alone and that children keep running. It must contain the literal phrases `children keep running`, `# Success Criteria`, and `# Definition of Done`, and must NOT contain `linked task` or `goal_close_exempt`.
   - Change the `--force` flag help in `createGoalCompleteCommand` from `"Complete even if open tasks are linked to this goal"` to text that does not claim open linked tasks block (e.g. `"Accepted for compatibility; the closure gate reads only # Success Criteria and # Definition of Done"`). Keep the flag, its variable and its `requireForceFromTerminal` guard.

6. **`CHANGELOG.md`**:
   - Add one bullet under the existing `## Unreleased` heading, starting `- feat: `, describing the closure-gate change (goal, topic and task completion read only their own criteria; children keep running; `goal_close_exempt` is accepted and inert; surfaces updated) and containing the literal lowercase phrase `closure gate`.
   - Do not move or alter the preamble, do not touch any `## vX.Y.Z` section, and do not touch the four version strings (`.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json` twice, the top `## vX.Y.Z` heading).

7. **Self-check before finishing**: re-run `<verification>` and confirm every check passes; walk requirements 1–6.
</requirements>

<constraints>
- Do NOT edit any task file in any vault — the existing files carrying `goal_close_exempt` stay untouched.
- Do NOT change `goal complete`, `topic complete` or `task complete` runtime behaviour in this prompt; a sibling prompt owns the gate changes. This prompt only deletes the inert reader, updates surfaces, tests and the changelog.
- Do NOT change the topic Completion Gate section set, the goal absent-Definition-of-Done grandfathering cutoff (`2026-06-26`), recurring-task completion, the `--force` flag's existence or its TTY guard, or the `incomplete subtasks:` refusal message text.
- `MutationResult` field names stay: `Reason`, `Pending`, `InProgress`, `Completed`, `Total`, `OpenItems`.
- `pkg/ops/` stays a library layer: structured results only, never stdout.
- Do NOT hand-bump the four version strings or tag.
- Every new exported type and method carries GoDoc.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
test "$(grep -c 'children keep running' commands/complete-goal.md)" -ge 1
test "$(grep -c 'children keep running' commands/complete-task.md)" -ge 1
! grep -qF "grep -cE '^\s*-\s+\[[ x/]\]'" commands/complete-task.md
test "$(grep -c 'children keep running' pkg/cli/cli.go)" -ge 1
for f in commands/complete-goal.md commands/complete-task.md pkg/cli/cli.go; do
  test "$(grep -c '# Success Criteria' "$f")" -ge 1
  test "$(grep -c '# Definition of Done' "$f")" -ge 1
done
! grep -q 'plus its linked tasks' commands/complete-goal.md
! grep -q 'goal_close_exempt' commands/complete-goal.md commands/complete-task.md pkg/cli/cli.go
! grep -q 'linked task' commands/complete-goal.md
! awk '/const goalCompleteLong/,/func createGoalCompleteCommand/' pkg/cli/cli.go | grep -q 'linked task'
! grep -rn --exclude='*_test.go' 'goal_close_exempt' commands/ docs/ pkg/
! grep -rn 'GoalCloseExempt' pkg/
awk '/^## /{sec=$0} /closure gate/{print sec}' CHANGELOG.md | grep -qx '## Unreleased'
```
</verification>
