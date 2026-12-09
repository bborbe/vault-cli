---
status: completed
summary: Added LEVEL_TASK_MISSING_FUN_GATE lint rule for level_shipping tasks missing the DoD5 measured-fun gate line, with tests, docs, and changelog
execution_id: vault-cli-level-gate-exec-296-level-task-fun-gate-lint
dark-factory-version: v0.201.1
created: "2026-12-09T21:10:00Z"
queued: "2026-12-09T20:24:45Z"
started: "2026-12-09T20:33:45Z"
completed: "2026-12-09T20:44:42Z"
---

# Add a task lint rule that refuses a level task closing without the measured-fun gate line

<summary>
- `vault-cli task lint` gains one rule: a **level-shipping task** whose `# Definition of Done` lacks the `DoD5` measured-fun gate line is reported.
- A level-shipping task is a task page carrying `level_shipping: true` in frontmatter. `category: gaming` is NOT the population key: the personal vault carries 340 gaming tasks and nearly all lack the line, so a category-keyed rule would flag racing, sudoku and art work.
- Completed and aborted rows are out of the population: a finished level is history, and reporting it is noise.
- The rule is a static scan, so it fires on any lint run, not only at close time.
- A page whose `# Definition of Done` section is absent is reported too — it cannot carry the line.
- The finding is not auto-fixable: the gate line names per-section fun targets a writer must pre-register, so an automatic insert would fabricate the evidence the line exists to require.
- `level_shipping` joins the known boolean fields, so a quoted `"true"` is reported and repaired by the existing `QUOTED_BOOLEAN` rule.
</summary>

<objective>
Make the P0–P4 measured-fun gate line on level tasks mechanically enforced rather than conventional. The line already exists byte-identically in both open level-shipping tasks; nothing refuses a level task that closes without it. This prompt adds the lint rule, its tests, and the changelog bullet. It does not add the gate lines (they are written) and does not change the fun rubric.
</objective>

<context>
Read `CLAUDE.md` first for project conventions, then read fully — in this order — before changing anything:

- `pkg/ops/lint.go` — the whole file. Note `IssueType` constants, the `booleanFields` map, `collectLintIssues` (the single call site for every rule), `Execute`/`ExecuteFile`, and the comment convention: every rule carries a paragraph explaining why it exists and why its fixability is what it is.
- `pkg/ops/closure_gate.go` — reuse its helpers, do not duplicate them: `normaliseDocument`, `frontmatterBody`, `stripFencedBlocks`, `findSection`, `closureCheckboxRegex`, `stringField`. They are already in package `ops`.
- `pkg/ops/blocked_by_lint_test.go` — the test shape to mirror: `package ops_test`, `ops.NewLintOperation(libtime.NewCurrentDateTime())`, a temp vault via `os.MkdirTemp`, a fixture writer, and assertions over `ExecuteFile` results filtered by `IssueType`.
- `pkg/ops/lint_test.go` — the package's existing `Describe` blocks, for naming and assertion style.
- `docs/dod.md` — the Definition of Done checklist this change must satisfy.
- `docs/task-writing.md` — the canonical doc for task frontmatter fields and `task lint` rules. `### The running field (`running`)` and the `### Calendar-as-commitment rule` paragraphs (`STATUS_DATE_MISMATCH`, `HOLD_WITH_DEFER_DATE`, `EXPIRED_DEFER_DATE`) are the pattern this change must follow: the new field and rule each need a paragraph there.
- `CHANGELOG.md` — the `## Unreleased` placement rule (below the preamble, above the newest `## vX.Y.Z`).

Coding-plugin docs (in-container paths):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega, one `TestSuite` per package.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — `github.com/bborbe/errors`, never `fmt.Errorf`.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-precommit.md` — linter limits and license headers.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-doc-best-practices.md` — doc comments on exported symbols.
- `/home/node/.claude/plugins/marketplaces/coding/docs/changelog-guide.md` — `## Unreleased` format and `feat:` prefix.

**Pre-flight state.** `pkg/ops/lint.go` has no level/fun-gate rule today. The two real level tasks in the vault already carry the line and will be marked `level_shipping: true` by the operator after this change lands — the rule must be correct for a vault that carries no marker yet (it reports nothing).
</context>

<requirements>
1. **Issue type.** In `pkg/ops/lint.go`, add to the `IssueType` const block:

   ```go
   IssueTypeLevelTaskMissingFunGate IssueType = "LEVEL_TASK_MISSING_FUN_GATE"
   ```

2. **Population marker.** In `pkg/ops/lint.go`, add `"level_shipping": {},` to the `booleanFields` map. That map exists so a known boolean stored as a quoted string is reported by `QUOTED_BOOLEAN` and repaired by `--fix`; the new rule reads the marker itself and must accept both shapes so a page the fixer has not reached yet is still checked.

3. **Detector — new file `pkg/ops/level_task_fun_gate.go`.** Implement a method on `*lintOperation`:

   ```go
   func (l *lintOperation) levelTaskFunGateIssues(
       pageType string,
       filePath string,
       frontmatterYAML string,
       content string,
   ) []LintIssue
   ```

   Behaviour, in this order:
   - return `nil` unless `pageType == PageTypeTask`;
   - unmarshal `frontmatterYAML` into `map[string]any`; on a YAML error return `nil` (other rules report unparseable frontmatter — this rule fails open);
   - return `nil` unless the marker is set: accept a bare `true` **and** the string `"true"` (case-insensitive, trimmed). Any other value — absent, `false`, a number — is not level shipping;
   - return `nil` when `status` normalizes (via `domain.NormalizeTaskStatus`) to `completed` or `aborted`;
   - take the body with `normaliseDocument` + `frontmatterBody`, then `stripFencedBlocks`; return `nil` if either fails (an unterminated fence is already unmeasurable elsewhere);
   - locate `# Definition of Done` with `findSection`. If absent, return one issue whose description is: `level_shipping task has no # Definition of Done section, so it cannot carry the DoD5 measured-fun gate line`;
   - if present, return `nil` when any checkbox line in that section matches `closureCheckboxRegex` and its text (capture 2, trimmed) starts with `DoD5` **and** contains `Measured-fun gate`. Both clauses are required: the label alone could be a renamed box, the phrase alone could be prose;
   - otherwise return one issue whose description names the missing line, states that a level must not ship on green checks alone, and says to add the gate line before closing the page. Every issue is `Fixable: false`.

   Name the two match constants (`funGateDoD5Prefix`, `funGatePhrase`) rather than inlining the literals, so the detector and its tests cannot drift.

   The receiver is unused by the body. If `unparam` or `revive` rejects it under `make precommit`, convert the method to a free function with the same parameters (`func levelTaskFunGateIssues(pageType, filePath, frontmatterYAML, content string) []LintIssue`) and call it without the receiver — do not silence the linter with a `//nolint`.

4. **Wiring.** In `collectLintIssues` (in `pkg/ops/lint.go`), append the new rule's issues beside the other task-scoped ones:

   ```go
   issues = append(issues, l.levelTaskFunGateIssues(pageType, filePath, frontmatterYAML, string(content))...)
   ```

   Do not add a second entry point; `Execute`, `ExecuteFile` and the CLI all flow through `collectLintIssues`. In the free-function fallback from step 3, call `levelTaskFunGateIssues(...)` without the `l.` receiver.

5. **Doc comment.** The detector carries a comment paragraph stating: why the population is a marker and not `category` (340 gaming tasks, nearly all without the line), why terminal rows are excluded, why the rule is a static scan, and why it is not auto-fixable. Match the existing rule comments' voice and length.

6. **Tests — new file `pkg/ops/level_task_fun_gate_lint_test.go`.** `package ops_test`, exactly one `Describe("LintOperation level task fun gate detector", func() { ... })` — the string must contain `fun gate` so the `-ginkgo.focus` regex in `<verification>` matches it — and no new `TestSuite` (the package suite is `TestSuite` in `ops_suite_test.go`; a second one is a compile error). Use `ops.NewLintOperation(libtime.NewCurrentDateTime())`, a `os.MkdirTemp` vault, and `ExecuteFile` with `pageType = ops.PageTypeTask`. Assert by filtering the returned issues for `ops.IssueTypeLevelTaskMissingFunGate`. Cases:
   - marked task, `# Definition of Done` carrying `- [ ] DoD5 — Measured-fun gate (P0–P4), per level: targets pre-registered` → **no** issue;
   - marked task, DoD present without the line → **one** issue;
   - **negative control**: unmarked task (no `level_shipping`), DoD without the line → no issue;
   - **negative control**: marked task at `status: completed`, DoD without the line → no issue;
   - marked task at `status: aborted` → no issue;
   - marked task with **no** `# Definition of Done` section → one issue naming the absent section;
   - quoted marker `level_shipping: "true"`, DoD without the line → the fun-gate issue **and** a `QUOTED_BOOLEAN` issue both appear;
   - the same fixture run with `fix: true` via `Execute(ctx, ops.PageTypeTask, vaultPath, "Tasks", "Goals", true)` → the file's marker is rewritten to a bare `level_shipping: true`, the `QUOTED_BOOLEAN` issue is `Fixed`, and the fun-gate issue is still returned (it is non-fixable and must survive a `--fix` run);
   - `level_shipping: false` → no fun-gate issue;
   - the gate line present inside a fenced code block only → **one** issue (fenced content is stripped);
   - page type `"goal"` with the marker and no line → no issue (the rule is task-scoped).

   Keep every fixture's other frontmatter minimal (`status`, `page_type`, `priority`, `task_identifier`) so the only issue a run can report is the one under test, exactly as `blocked_by_lint_test.go` does.

7. **Docs.** Update `docs/task-writing.md`: add a `### The level-shipping field (`level_shipping`)` subsection beside `### The running field (`running`)` (a bare boolean, set by the operator, read only by `task lint`), and add a paragraph beside the `EXPIRED_DEFER_DATE` / `HOLD_WITH_DEFER_DATE` paragraphs stating that `task lint` / `task validate` report `LEVEL_TASK_MISSING_FUN_GATE` for a `level_shipping` task whose `# Definition of Done` lacks the `DoD5` measured-fun gate line, that the finding is not auto-fixable, and that a quoted `level_shipping: "true"` is repaired by `--fix` via `QUOTED_BOOLEAN`. State the accepted shapes (`true` / `"true"`) — a marker written as `yes` is a string in `gopkg.in/yaml.v3` and does not enable the rule.

8. **Changelog.** Add one bullet under `## Unreleased` in `CHANGELOG.md` (create the section below the preamble and above the newest `## vX.Y.Z` if absent; if master already carries `## Unreleased`, append to it — never create a second heading):

   ```
   - feat: `task lint` reports a `level_shipping` task whose `# Definition of Done` lacks the `DoD5` measured-fun gate line, so a level cannot close on green checks alone
   ```

9. **Self-check.** Re-run `<verification>` and confirm every count.
</requirements>

<constraints>
- One rule, one issue type. Do not add a second lint rule, a fixer, or a CLI verb.
- Reuse the `closure_gate.go` helpers; do not copy their bodies into the new file.
- `pkg/ops/` never writes to stdout — return structured issues only.
- Errors use `github.com/bborbe/errors` where an error is produced; this detector returns no error.
- No new dependency.
- Do not change `closure_gate.go`, `goal complete`, `topic complete`, or any existing rule's behaviour.
- Do not touch the vault. The two real level tasks get their `level_shipping: true` marker from the operator, as a bare YAML edit — do not add a `task set` field case for it, which would be a second feature.
- Do not commit — dark-factory handles git.
- Existing tests must still pass.
</constraints>

<verification>
EVIDENCE GREPS — run each and confirm the count.

```
grep -cE 'IssueTypeLevelTaskMissingFunGate[[:space:]]+IssueType = "LEVEL_TASK_MISSING_FUN_GATE"' pkg/ops/lint.go   # 1
grep -cE '"level_shipping":[[:space:]]+\{\}' pkg/ops/lint.go                                                       # 1
grep -cE 'func (\(l \*lintOperation\) )?levelTaskFunGateIssues' pkg/ops/level_task_fun_gate.go       # 1
grep -c 'levelTaskFunGateIssues(' pkg/ops/lint.go                                                    # 1
grep -c 'funGateDoD5Prefix' pkg/ops/level_task_fun_gate.go                                           # >= 2
grep -c 'funGatePhrase' pkg/ops/level_task_fun_gate.go                                               # >= 2
grep -c 'Describe(' pkg/ops/level_task_fun_gate_lint_test.go                                         # 1
grep -c 'func TestSuite' pkg/ops/level_task_fun_gate_lint_test.go                                    # 0
grep -c 'LEVEL_TASK_MISSING_FUN_GATE\|level_shipping' CHANGELOG.md                                   # >= 1
grep -c 'LEVEL_TASK_MISSING_FUN_GATE' docs/task-writing.md                                           # >= 1
```

ABSENCE / FROZEN GUARDS:

```
! grep -rq 'level_shipping' pkg/ops/closure_gate.go     # closure gate untouched
! grep -rq 'fmt.Errorf' pkg/ops/level_task_fun_gate.go  # repo error style
```

TESTS:

```
go test ./pkg/ops/... -ginkgo.focus='fun gate|FunGate|level_shipping' -ginkgo.v
go test ./pkg/ops/...
make precommit
```

⚠️ `-ginkgo.focus` with zero matching specs exits 0 while running nothing. After the focus run, confirm the new spec names appear in the output; a log without them is a failure, not a pass.

`make precommit` must exit 0.
</verification>
