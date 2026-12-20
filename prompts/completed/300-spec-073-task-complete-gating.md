---
status: completed
spec: [073-closure-gate-own-criteria]
summary: 'Scoped task completion''s incomplete-checkbox gate to the task''s own # Success Criteria and # Definition of Done sections via a shared sectionCheckboxStates counter, updated unit fixtures and added unit/integration coverage.'
execution_id: vault-cli-closure-gate-own-criteria-exec-300-spec-073-task-complete-gating
dark-factory-version: v0.201.4
created: "2026-12-20T15:10:00Z"
queued: "2026-12-20T15:00:36Z"
started: "2026-12-20T15:04:07Z"
completed: "2026-12-20T15:10:10Z"
task: 4c6a4ea1-033a-463b-900d-29e3d307f7c5
---

# Task completion reads only Success Criteria and Definition of Done

<summary>
- A task closes when the boxes in its Success Criteria and Definition of Done sections are ticked.
- Open rows in the task's task list no longer block completion.
- Boxes in out-of-scope notes or progress logs no longer block completion.
- A box inside a fenced code block is ignored.
- Only the exact level-1 headings count; a differently shaped heading contributes no boxes.
- The refusal keeps its existing reason, message and counts, and the force flag still bypasses it.
- Recurring tasks are unchanged.
- Tests cover the new section-scoped counting, the marker rules, and the CLI path.
</summary>

<objective>
Scope `vault-cli task complete`'s incomplete-checkbox gate to the task's own `# Success Criteria` and `# Definition of Done` sections so work-tracking rows and bookkeeping boxes never refuse a task close.
</objective>

<context>
Read `CLAUDE.md` for project conventions, `docs/development-patterns.md` for the package/test layout, and `docs/task-writing.md` § Task Structure for the gating-section semantics.

Read these files before implementing:

- `pkg/ops/complete.go` — `completeOperation.Execute`, `checkSubtaskCompletion`, `countCheckboxStates`, `handleRecurringTask`, `resetCheckboxes`, `updateDailyNote`, `MutationResult`.
- `pkg/ops/closure_gate.go` — the one implementation of section-scoped checkbox reading: `findSection(body string, heading string) ([]string, bool)`, `closureCheckboxRegex` (capture 1 = single-character marker, capture 2 = item text), `sectionCheckboxItems`, `normaliseDocument`, `frontmatterBody`, `stripFencedBlocks`, `headingLevel`.
- `pkg/ops/complete_test.go` — existing `Describe("CompleteOperation", ...)` fixtures; several rely on the old whole-file checkbox count and must be updated.
- `pkg/ops/task_request_review.go` — shows `sectionCheckboxItems` + `findSection` used for a section-scoped guard (the `# Tasks` guard there is a different rule and stays unchanged).
- `integration/cli_test.go` — `createTempVault` helper and the `vault-cli task complete gating` Describe; `integration/integration_suite_test.go` exposes `binPath` and the suite setup.
- `pkg/storage/base.go` — `CheckboxRegex` is still used by `updateDailyNote`; do not delete it.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — use `github.com/bborbe/errors` (`errors.Errorf`), never `fmt.Errorf`.
</context>

<requirements>
1. **Add a section marker counter in `pkg/ops/closure_gate.go`**:
   ```go
   // sectionCheckboxStates counts checkbox markers in a section's lines:
   // `x`/`X` completed, `/` in-progress, every other marker pending.
   func sectionCheckboxStates(lines []string) (completed, inProgress, pending int)
   ```
   It must match lines with `closureCheckboxRegex` only — no second checkbox regex. Capture 1 is the marker: `x` and `X` increment `completed`, `/` increments `inProgress`, every other single-character marker (including a space and `-`) increments `pending`.

2. **Change `checkSubtaskCompletion` in `pkg/ops/complete.go`**:
   a. Add an unexported helper (e.g. `func countGatingCheckboxStates(content string) (completed, inProgress, pending int)`) that counts gating-section boxes from a task document:
      - Normalise with `normaliseDocument(string(task.Content))`.
      - Strip the frontmatter block with `frontmatterBody`; when no frontmatter block is present, walk the normalised document as-is (do not use `stripFrontmatter`, which errors on absent frontmatter).
      - Remove fenced code blocks with `stripFencedBlocks`; ignore its `ok` return — an unterminated fence is not a new task refusal reason, and the walk reads the lines before the fence.
      - For each of the two exact headings `"# Success Criteria"` and `"# Definition of Done"`, call `findSection(body, heading)`; when found, accumulate `sectionCheckboxStates(lines)` over its lines. A missing section or a heading at another level (e.g. `## Success Criteria`) contributes zero boxes.
   b. `checkSubtaskCompletion` uses this helper; `total := completed + inProgress + pending`. The proceed condition is unchanged (`total == 0 || (pending == 0 && inProgress == 0)`).
   c. The refusal result and message are unchanged: `MutationResult{Success: false, Reason: "incomplete_items", Pending: pending, InProgress: inProgress, Completed: completed, Total: total}` and `errors.Errorf(ctx, "incomplete subtasks: %d pending, %d in-progress", pending, inProgress)`.
   d. Delete `countCheckboxStates` once unused.
   e. Do NOT touch the recurring path (`handleRecurringTask`, `resetCheckboxes`), `updateDailyNote`, the `force` bypass in `Execute`, or `applyParentCascade`.

3. **Update `pkg/ops/complete_test.go`**:
   - Rewrite fixtures that relied on the old whole-file count so the refusal assertions still hold: `task blocked only by in-progress checkboxes` and `task with incomplete checkboxes` (currently `# Tasks`) must place their boxes under `# Success Criteria` / `# Definition of Done`; `task with unchecked checkboxes` (`## Subtasks`) must move its boxes under a gating heading; `parent cascade` → `task refuses to complete` (`- [ ] still open` under `# My Task`) must put its open box under `# Success Criteria` so the no-cascade-on-refusal assertion still holds. `task with all checked checkboxes` and `task with no checkboxes` keep passing.
   - Add a `Describe("Closure gate: task completion reads its own criteria", ...)` block (the name must contain `Closure` so `-ginkgo.focus=Closure` picks it) covering:
     a. ticked `# Success Criteria` and `# Definition of Done` plus one open `# Tasks` row → completes and writes `status: completed`.
     b. one open box in `# Success Criteria`, and a separate case with one open box in `# Definition of Done` → refuses with `Reason: "incomplete_items"`, error `incomplete subtasks: N pending, M in-progress`, and the `Pending` / `InProgress` / `Completed` / `Total` counts; `force = true` bypasses.
     c. open boxes under `# Out of Scope` and `# Progress` → completes.
     d. marker mapping: `[x]` and `[X]` → Completed; `[/]` → InProgress; `[ ]` and `[-]` → Pending; `*` and `+` bullets are counted; a box inside a fenced code block (``` or ~~~) under a gating section is not counted. Assert the counts through a refusal result.
     e. a task whose heading is `## Success Criteria` (level 2) contributes zero boxes and completes; a task with neither gating section completes (total 0); a BOM-prefixed CRLF document under a gating section is counted correctly.
   - Recurring-task specs stay green and unchanged.

4. **Add an integration test** in a new file `integration/closure_gate_task_test.go` (`package integration_test`; uses the package-level `binPath` and `createTempVault` helper): drive the built binary on
   - a task with ticked `# Success Criteria` + `# Definition of Done` and an open `# Tasks` row → `task complete` exits 0 and the file reads `status: completed`;
   - a task with an open `# Success Criteria` box → `task complete` exits non-zero with `incomplete subtasks:` on stderr, and with `--output json` the decoded stdout JSON has `reason` equal to `incomplete_items`.
   Keep this file independent of any edits to `integration/cli_test.go`.

5. **Self-check before finishing**: re-run `<verification>` and confirm it passes; walk requirements 1–4.
</requirements>

<constraints>
- Task completion's two-section check reuses the section walk (`findSection`), checkbox regex (`closureCheckboxRegex`) and document preparation (`normaliseDocument`, `frontmatterBody`, `stripFencedBlocks`) in `pkg/ops/closure_gate.go` — no second checkbox regex and no new refusal reason.
- `checkClosureGate` in `pkg/ops/closure_gate.go` remains the single implementation of the closure rule; do NOT change `goal complete` or `topic complete` (a sibling prompt owns the member-veto removal).
- `pkg/ops/` stays a library layer: structured results only, never stdout.
- `MutationResult` field names stay: `Reason`, `Pending`, `InProgress`, `Completed`, `Total`, `OpenItems`.
- Do NOT change the topic Completion Gate section set, the goal absent-Definition-of-Done grandfathering cutoff (`2026-06-26`), recurring-task completion, the `--force` flag's existence or its TTY guard, or the `incomplete subtasks:` refusal message text.
- Do NOT change the parent closure cascade (`task complete` → goal → topic) or the `parents` report shape.
- Do NOT edit `commands/` or `pkg/cli/cli.go` (a later prompt updates the surfaces).
- Do NOT edit any task file in any vault.
- Do NOT change `pkg/ops/update.go` (`parseCheckboxes` / `statusFromProgress` still derive status from whole-file checkbox counts; aligning `task update` with the two gating sections is out of scope for this prompt).
- Every new exported type and method carries GoDoc.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus=Closure -ginkgo.v
! grep -q 'countCheckboxStates' pkg/ops/complete.go
```
</verification>
