---
description: Validate that a goal is well-formed — required sections present and every # Tasks wikilink resolves to an existing task file; conversationally fill gaps; leaves the goal at phase=planning and hands off to execute-goal (never flips phase itself).
argument-hint: "<goal-file-path-or-name> [--non-interactive] (or detects from conversation)"
allowed-tools: [Task, Read, Edit, Glob, Bash, AskUserQuestion]
---

Drive a goal to *execution-ready* through conversation. Checks that the goal has the required decision sections (`# Success Criteria`, `# Definition of Done`, `# Non-goals`) and that every task named in `# Tasks` actually exists as a file. Runs `goal-auditor` for findings, asks targeted questions, applies answers, loops until ready. Leaves the goal at `phase: planning` and points to `/vault-cli:execute-goal` to begin draining tasks — **plan-goal never flips the phase itself**; `execute-goal` owns the `planning → execution` transition.

This command **must stay inline** — it analyzes the parent conversation when no argument is given; a sub-agent cannot see the conversation.

## Non-interactive contract

If the arguments contain `--non-interactive`, strip that token and run under **NO-ASK**: never call `AskUserQuestion` — not for the ambiguous-match prompt in step 1, not for the gap questions in step 6, not anywhere. The caller is headless (`claude --print` via `vault-cli work-on`, or the Vault UI Start button) and cannot answer; an ask is a hang, not a question.

Under NO-ASK, every point that would ask instead **reports and stops**:

- **Step 1 ambiguity** (multiple `Glob` matches) → print the candidates and `❌ Ambiguous goal identifier — pass an exact path.` STOP.
- **Step 6 gaps** → do not enter the fix loop, do not `Edit` the goal from assumed answers. Skip to step 7 and exit on the `⚠` branch, listing each unresolved gap as a bullet phrased as the question you would have asked, so the operator can answer it on resume.

Everything else is unchanged: entry-contract flips (step 3), the auditor run (step 4), and the four gate checks (step 5) all behave identically. A goal whose gates pass clean produces the same `✅ Plan ready` in both modes — NO-ASK only changes what happens to a goal that has real gaps.

## When to use

Right after `/vault-cli:create-goal` or `/vault-cli:launch-goal` (capture/framing → plan strict), or any time a goal feels incomplete before you start working its tasks. The goal-side mirror of `/vault-cli:plan-task`.

```bash
/vault-cli:plan-goal                              # detects from conversation (e.g. just after /launch-goal)
/vault-cli:plan-goal "Some Goal Name"
/vault-cli:plan-goal 23\ Goals/Some\ Goal.md
```

## Process

### 1. Resolve goal path

**With argument:** exact path if path-like, else `Glob` `<goals_dir>/*<arg>*.md` (vault-cli config respected). Multiple matches → list and STOP. Zero → STOP.

**Without argument — detect from conversation** (in priority order):

1. **Most recent `/create-goal` or `/launch-goal` output** — scan the parent conversation for `/vault-cli:create-goal "<name>"` / `/vault-cli:launch-goal "<name>"` (with or without slash) or its result line (`✅ Goal: <name>` / file-path output). If found and unambiguous, use that name.
2. **Most recent `[[Goal Name]]` wikilink** referenced in the conversation as a goal subject (not a generic mention in prose). Match against `<goals_dir>/`.
3. **Most recently modified file in `<goals_dir>/`** — final fallback.

Resolve the detected name via `Glob` same as the with-argument path. Multiple matches → list candidates and ask owner via `AskUserQuestion` (single-question, short options). Zero → `❌ No goal detected. Pass a goal identifier or name.` STOP.

When detection succeeds without explicit argument, print the resolved goal name on first line of output (`Detected goal: <name>`) so the owner can interrupt if wrong before any state mutation.

### 2. Read status + phase

```bash
vault-cli goal get "<name>" status --output json
vault-cli goal get "<name>" phase --output json
```

### 3. Entry contract — flip if needed

The goal is to land at `status: in_progress, phase: planning` for fresh goals; respect a deliberate post-planning phase setting.

- `status` in `next`/`todo`/`backlog` → `vault-cli goal set "<name>" status in_progress`, then the phase entry:
  - `phase: todo` **and operator-flagged** (`flag: true`, `flag_set_by` `operator`/`legacy`) → it is already approved: run `vault-cli goal work-on "<name>" --mode headless`, which moves it to `planning` with no `approved_*` write, then continue. Never ask for an approval here. ⚠️ Only when the goal already carries a `claude_session_id` — `goal work-on` starts a new Claude session when that field is empty; with it empty, stop and say so, and never write the field yourself to clear this. Same guard as `/vault-cli:execute-goal` § 3.
  - `phase: todo` → `vault-cli goal approve "<name>"` — the approval records `approved_by` and `approved_at` and flips to `planning` in one write; `vault-cli goal set "<name>" phase planning` is refused on a `todo` row.
  - `phase` empty → `vault-cli goal set "<name>" phase todo`, then `vault-cli goal approve "<name>"` — a goal with no phase is exempt from the gate and cannot be approved until it is in the inbox.
  - `phase: planning` → no flip.
  - `phase` is `execution` / `done` → skip the flip (treat as deliberate — sharpen but don't move phase backward).
- `status` already `in_progress` and `phase` is `todo` → `vault-cli goal work-on "<name>" --mode headless` when operator-flagged (same `claude_session_id` guard as above), else `vault-cli goal approve "<name>"`; `phase` empty → `vault-cli goal set "<name>" phase todo`, then `vault-cli goal approve "<name>"`.
- `status` already `in_progress` and `phase` is past planning → continue without flip; step 7 will skip the phase transition.

### 4. Run goal-auditor

```
Task tool with:
  subagent_type: 'vault-cli:goal-auditor'
  prompt: 'Audit <resolved-path>. Return: score (1-10), Critical Issues, Goal Scope Fit findings, Task-Goal Alignment, top 5 Recommendations.'
```

### 5. Check the non-negotiables

Four checks beyond the auditor's general scoring — all hard (any failure → mandatory question in step 6, can't exit on auditor score alone).

**Hard:**

- **Required sections present** — each of `# Success Criteria`, `# Definition of Done`, `# Non-goals` exists as a heading. Report each missing section **by name**.
- **Success Criteria binary** — `# Success Criteria` section has ≥ 2 binary checkboxes (`- [ ]` / `- [x]`).
- **Criterion shape** — every `# Success Criteria` item (and every `# Completion Gate` item) carries an intent clause ("so that …") and an acceptance class (hard invariant, or optimization target with an operator-approved stopping rule); a zero/every criterion carries a mechanical inflow stop (scope definition frozen, inventory outside `# Success Criteria`); and no SC or DoD box requires tasks or children to be completed or restates closing itself. Report each failing item by number and rule name — `intent-clause`, `acceptance-class`, `stopping-rule`, `inflow-stop`, `no-inventory`, `child-required`, `self-closing` (canonical list: `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md` § Criterion Shape). The ~7-criteria cap is advisory — a note, never a gap.
- **Every `# Tasks` wikilink resolves** — for each `# Tasks` list item, confirm its task file `<tasks_dir>/<Task Title>.md` exists (vault-cli config `tasks_dir`; use `Glob`). Report each **unresolved task by name**. Three rules on extraction:
    1. **One task per list item — the leading wikilink only.** Each `# Tasks` entry is a list item (`- ` or `N.`); the task is the **first** `[[...]]` on that item. Wikilinks appearing *later* in the same item — in the trailing description after `—`, e.g. a cross-reference to a guide, a Success Criterion, or another goal — are references, NOT tasks; ignore them. (Example: `4. [[Write Goal Lifecycle Guide]] — grid mirroring [[Task Lifecycle Guide]]` names exactly one task, `Write Goal Lifecycle Guide`; `[[Task Lifecycle Guide]]` is a reference, not a phantom missing task.)
    2. **Skip inline-code spans** — a `[[wikilink]]` inside backticks (a literal example in prose) is NOT a task reference; exclude it.
    3. **Strip display aliases** — `[[Real Title|shown]]` resolves against `Real Title`.

    An unresolved wikilink is the goal-side equivalent of a missing subtask: the goal names work that has no home yet. The owner creates it (`/vault-cli:create-task "<title>"` or clicking the wikilink in Obsidian) before the goal is execution-ready.

Any hard check failing → mandatory question in step 6; can't exit on auditor score alone.

**Operator work is planned as its own task — checked here, surfaced in step 6.** Read the Success Criteria and `# Tasks` for work only the operator can do: exporting files from an external tool, reviewing generated output, play-testing a build, a sign-off. For each, apply the size test in claude-supervisor `docs/attention-and-delegation.md` § 4 (installed at `~/.claude/plugins/marketplaces/claude-supervisor/docs/attention-and-delegation.md`) — operator work that fails it is filed up front as its own `role: human` task and listed in the dependent agent task's `blocked_by`; operator work that passes it is an attention card and gets no task. Read the test there; never restate its threshold here. A goal whose plan leaves task-sized operator work inside an agent task, or unlisted, has a gap: the agent task will stall on a step it cannot do, and the operator's board never shows the work.

### 6. Surface gaps + fix loop

**NO-ASK short-circuit:** under `--non-interactive` no question is asked, no fix loop runs, and nothing is `Edit`ed from an assumed answer. Carry the gaps forward to step 7's `⚠` branch as bullets. Everything else in this step applies to ASK mode only.

Translate findings (auditor + non-negotiable checks) into questions. Rules:

- Max 3 questions per turn
- Each question is short (one sentence) + tight options (single yes/no OR 2-4 numbered options)
- Lead with `(Recommended)` per global UX
- Quote the offending line/section so owner sees what triggered the question
- Use `AskUserQuestion` for the actual ask

For a **missing section**, offer to scaffold it (from the goal template / `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/goal-writing.md` shape) or point the owner to fill it. For an **unresolved task wikilink**, offer: create the task now (`/vault-cli:create-task "<title>"`), remove the wikilink, or leave it (blocks execution-ready). For **task-sized operator work with no `role: human` task**, offer: file it now (`/vault-cli:create-task "<what the operator does>"`, shaped per `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md` § Human review task) and add it to the dependent task's `blocked_by` (`vault-cli task add "<agent task>" blocked_by "[[<review task>]]"`), or leave it. Apply each answer via `Edit`. Re-run the auditor after each batch. Print delta `Score: X → Y`. Loop until score ≥ 8 AND all four hard non-negotiables pass OR owner says "good enough."

**Propagate, don't just patch** — see `plan-task.md` § 6 for the rule and why it costs a round per section when skipped. Goal files restate criteria across `# Tasks`, `# Definition of Done`, the Summary and `# Non-goals` — the goal-side counterpart of the task's `# Out of Scope` — so an edit applied to the criterion alone leaves those sections still carrying the claim you just removed. This fix loop mirrors plan-task's; the propagation rule has one home, pointed at from here.

### 7. Exit — hand off to execute-goal (no phase flip)

**plan-goal never flips the phase.** It validates and reports; `/vault-cli:execute-goal` owns the `planning → execution` transition. This keeps each lifecycle command to one job and makes "start draining the tasks" a deliberate operator action.

**Phase is `planning` AND score ≥ 8 AND hard non-negotiables pass:**

Print: `✅ Plan ready. Score: X/10. Phase stays: planning. → Run /vault-cli:execute-goal to begin working the tasks.`

**Phase is already past planning (execution / done):**

Print: `✅ Goal sharpened. Score: X/10. Phase unchanged (was <phase>).`

**Owner abort OR score < 8 after loop OR a hard check still failing:**

Print: `⚠ Goal improved to X/10. Phase unchanged. Remaining: <bullets>. Re-run /vault-cli:plan-goal when ready.`

Under NO-ASK the score is whatever the auditor returned (nothing was fixed, so there is no "improved to"); print `⚠ Plan not ready. Score: X/10. Phase unchanged. Remaining: <bullets>. Answer these on resume, then re-run /vault-cli:plan-goal.` Each bullet is the question that would have been asked, so the operator can answer it directly.

## Notes

- **Scope is focused on what blocks safe execution.** Plan-goal enforces four planning-gate checks (required sections present, SC binary, criterion shape, every task wikilink resolves) because each prevents a specific failure mode: an under-specified goal, unmeasurable success, a malformed criterion (no intent clause, no class, no stopping rule, no inflow stop, or manufactured closure), and phantom tasks the goal names but never created. Other heuristics (SMART criteria, evidence shape, theme linkage, outcome-shaped title) stay in `goal-auditor` and `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/goal-writing.md` as canonical rules — surfaced via the auditor in step 4, not promoted to dedicated gates. Letting the auditor enforce general structure while plan-goal enforces the four named gates keeps the command short and the gates legible.
- **The task-wikilink gate is the signature goal check.** A goal is "planned" when the path from now to its Success Criteria is laid out as real, existing tasks. A `# Tasks` list pointing at files that don't exist is the goal-level equivalent of a task with no subtasks — the plan looks complete but there's nothing to execute.
- **No phase flip.** plan-goal never transitions phase; it validates and hands off to `/vault-cli:execute-goal`, which owns the `planning → execution` flip. Entry-contract flips (`next` → `in_progress` + `planning`) still happen in step 3.
- **Conversational on purpose.** Owner is the judge of substance. Plan-goal never silently rewrites; every change comes from an explicit answer.
- **Mechanical fixes stay in `/audit-goal`.** This command is for substance (sections, measurable SCs, real tasks), not formatting.

## Integration

Goal lifecycle:

1. `/vault-cli:create-goal` / `/vault-cli:launch-goal` — capture / frame
2. `/vault-cli:work-on-goal` — orient (pick a task, get guides)
3. **`/vault-cli:plan-goal`** — sharpen (4 hard gates); never flips `planning → execution` — this command
4. `/vault-cli:execute-goal` — gate planning → execution; flips phase + recommends the next task
5. Work the tasks via the task lifecycle (`/vault-cli:work-on-task` → `plan-task` → `execute-task` → `complete-task`)
6. `/vault-cli:complete-goal` — close the goal when all tasks + success criteria are done

Output ends with one of:
- `✅ Plan ready. Score: X/10. Phase stays: planning. → Run /vault-cli:execute-goal.` (planning success)
- `✅ Goal sharpened. Score: X/10. Phase unchanged (was <phase>).` (non-planning success)
- `⚠ Goal improved to X/10. Phase unchanged. Remaining: <bullets>. Re-run when ready.` (partial)
- `⚠ Plan not ready. Score: X/10. Phase unchanged. Remaining: <bullets>. Answer these on resume, then re-run /vault-cli:plan-goal.` (partial, NO-ASK mode)
- `❌ No goal detected. Pass a goal identifier or name.` (input error)
