---
description: Gate planning → execution. Re-runs plan-task's hard non-negotiables; on pass, flips phase + prints first subtask + DoD reminder; auto-invokes a bare allowlisted slash-command subtask.
argument-hint: "<task-file-path-or-name> [--non-interactive] (or detects from conversation)"
allowed-tools: [Read, Edit, Glob, Bash, AskUserQuestion, Task, Skill, ListAgents, SendMessage]
---

The **hard gate** between planning and execution. Refuses to flip `phase: planning → execution` unless plan-task's 4 hard non-negotiables pass. Idempotent on `phase: execution` — re-prints first subtask + DoD as a session-start reminder. Closes the lifecycle's final operational gap: every phase transition now has an enforced command.

This command **must stay inline** — it analyzes the parent conversation when no argument is given; a sub-agent cannot see the conversation.

## Non-interactive contract

If the arguments contain `--non-interactive`, strip that token and run under **NO-ASK**: never call `AskUserQuestion`. The caller is headless and cannot answer.

- **Step 1 ambiguity** (multiple `Glob` matches) → print the candidates and `❌ Ambiguous task identifier — pass an exact path.` STOP.
- **Steps 3–6** (refusals, entry contract, the 4 hard non-negotiables, the phase flip) are unchanged — none of them ask; they check and decide. A task that passes the gate flips to `execution` headlessly, exactly as it would interactively.
- **Step 7's subtask classification** — the "bare slash-command call → invoke" branch still runs with no approval turn, but it is **not** unchanged: NO-ASK propagates into the invoked command, and a command that cannot satisfy a confirmation gate headlessly is printed rather than invoked. See § Subtask classification → *Under NO-ASK, the mode travels with the call*. Any branch that would otherwise seek approval is downgraded to printing the subtask for the operator instead of acting on it.

The phase flip is deliberately allowed headlessly: it is the whole point of chaining, it is reversible (`vault-cli task set <name> phase planning`), and it is gated by the same hard checks in both modes.

## When to use

After `/vault-cli:plan-task` (or any time the plan is genuinely complete) to formally enter execution. Can also be re-run mid-session as "where was I?" — it re-surfaces the first unchecked subtask + DoD without side effects.

```bash
/vault-cli:execute-task                              # detects from conversation
/vault-cli:execute-task "Some Task Name"
/vault-cli:execute-task 24\ Tasks/Some\ Task.md
```

## Process

### 1. Resolve task path

**With argument:** exact path if path-like, else `Glob` `<tasks_dir>/*<arg>*.md` (vault-cli config respected). Multiple matches → list and STOP. Zero → STOP.

**Without argument — detect from conversation** (same priority order as `/plan-task`):

1. Most recent `/create-task` / `/plan-task` / `/work-on-task` output — scan the parent conversation for resolved task name.
2. Most recent `[[Task Name]]` wikilink referenced as a task subject.
3. Daily note's first `[/]` checkbox.
4. Most recently modified file in `<tasks_dir>/`.

Multiple matches → ask via `AskUserQuestion`. Zero → `❌ No task detected. Pass a task identifier or name.` STOP.

**Worker sessions (ASK mode only) — send the question to your manager as well.** The `AskUserQuestion` call above reaches only whoever is sitting in this tab. If a manager session watches your topic, resolve it with `ListAgents` — an explicit name given at spawn wins; otherwise the row matching your task's topic (`<Topic>` or `<Topic> Manager`; your `goals:` name the goals, and the topic page listing them is your topic). Send the question with `SendMessage` too. The ask is what unblocks you; the send is what makes the question visible without the operator visiting this tab. **Never send a permission prompt** — a peer message cannot release a harness gate. Nothing resolves, or the tools are absent → just ask in this tab.

Print `Detected task: <name>` on first line so owner can interrupt before any state mutation.

### 2. Read status + phase

```bash
vault-cli task get "<name>" status --output json
vault-cli task get "<name>" phase --output json
vault-cli task get "<name>" assignee --output json
```

The `assignee` value is read here and used by step 6's owner check.

### 3. Refusal cases (no mutation, exit non-zero)

Refuse and STOP if any apply:

- `status: completed` OR `status: aborted` → `❌ Task closed (status: <value>). Reopen: vault-cli task set "<name>" status in_progress; vault-cli task set "<name>" phase execution; vault-cli task clear "<name>" completed_date — there is no reopen subcommand.`
- `phase: done` → `❌ Task phase is done. Reopen with the same three commands as above.`
- (`phase: todo`) OR (`phase` empty AND `status: in_progress`) → `❌ Planning gate not run. Run /vault-cli:plan-task first.` (planning is non-skippable per [[Phase-Gated Task Flow]]). Both states refuse and both point at the same funnel, but they are **not the same state** — `/vault-cli:plan-task` resolves them differently, so name which one you found rather than emitting one undifferentiated pointer:
  - `phase: todo` → the operator's approval inbox. It moves `todo → planning` through `vault-cli task approve`, which records `approved_by`/`approved_at` in the same write.
  - `phase` empty → an **unentered** row: filed before the phase field existed, or materialized by `recurring-task-creator`, which writes no `phase` key at all. `vault-cli task approve` cannot accept it (`task is at phase "(none)", not "todo"`), and `vault-cli task set "<name>" phase planning` is barred outright. Only the entry path (`vault-cli task work-on`) advances it — so an empty phase here means the session was spawned outside that path.

### 4. Status entry contract (mutate, then continue)

If `status` is in `next` / `backlog` / `hold` → flip to `in_progress`:
```bash
vault-cli task set "<name>" status in_progress
```
Print: `ℹ️ Status: <old> → in_progress (resume from <old>)`

If `status` is already `in_progress` → continue, no mutation.

### 5. Run the 4 hard non-negotiables (re-check planning)

Copy-paste from `/vault-cli:plan-task` § 5 *Hard* checks — DO NOT factor into a shared helper yet (keeps both commands self-contained; lift to a `vault-cli task verify-plan` CLI verb if a third caller appears). Read `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md` as the canonical rule source.

Check (in order, collect ALL failures — don't short-circuit):

1. **Success Criteria defined** — `# Success Criteria` section exists with ≥ 2 binary checkboxes.
2. **Subtasks reach the goal** — `# Tasks` section lists concrete steps that, if completed, produce the SC outcomes.
3. **E2E verify subtask present** — for shipping-class tasks (PR / release / plugin update / agent / deploy / library publish; subtasks reference git repo / marketplace / registry), `# Tasks` must include a subtask with concrete procedure + observable outcome (no dishonest-tick phrases — see `plan-task.md:71-80` for the rejection list).
4. **Subtask-goal alignment** — every `# Tasks` checkbox maps by topic to ≥ 1 `# Success Criteria` outcome, OR is the e2e verify subtask.

Skip check #3 entirely for non-shipping-class tasks (pure research, decision, doc-only with no published artifact).

### 6. Phase transition or refusal

**If ANY hard check failed AND `phase: planning`:**

Print:
```
❌ Plan not ready. Run /vault-cli:plan-task first.

Failed checks:
- <check name>: <one-line reason>
...
```
STOP. Do NOT flip phase.

**If all hard checks pass AND `phase: planning`:**

**Owner check (warn, never block).** If `assignee` is empty, print one line and continue:
```
⚠️ assignee is empty — "<name>" has no owner; assign one with `vault-cli task set "<name>" assignee "<owner>"`.
```

Then proceed. An empty `assignee` is the escalation channel an agent uses to hand a task back to the operator (see `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md` § `assignee`), so this gate warns and never blocks — refusing here would close that channel. The approval that puts a task into planning fixes an owner (`vault-cli task approve` resolves one and refuses outright when it cannot), so the warning fires only on a task whose assignee was cleared after approval, or on one that entered planning without going through approve. If `assignee` is non-empty, print nothing — the line lives inside this branch, not in the always-printed output.

```bash
vault-cli task set "<name>" phase execution
```
Print: `✅ Phase: planning → execution`

Continue to step 7.

**If `phase: execution` / `ai_review` / `human_review`:** no flip, no check (already past the gate). Continue to step 7 idempotently. Print: `ℹ️ Already in execution (phase: <value>) — re-surfacing context.`

### 7. Surface first subtask + DoD (always — final output)

Parse the task file:
- First unchecked `- [ ]` checkbox under `# Tasks` (or equivalent section) → "Start with"
- All `# Definition of Done` items → "When done, verify"

Apply **Subtask classification** (next section) to the first unchecked subtask. If it classifies as a bare slash-command call, print the DoD block, then `🚀 Running: <command>`, then invoke the command and stop — the invoked command's output is the final output. Otherwise fall through to the print form below.

Print:
```
🎯 Start with: <first unchecked subtask text, truncated to ~120 chars>

📋 When done, verify:
- <DoD bullet 1>
- <DoD bullet 2>
...
```

If `# Tasks` has zero unchecked items: print `✅ All subtasks complete — run /vault-cli:complete-task` instead of the "Start with" line.

If `# Definition of Done` is absent or empty: omit the "When done, verify" block (no warning — some non-shipping-class tasks legitimately have no DoD).

### Subtask classification

Step 7 classifies the first unchecked subtask before it decides what to do with it. Exactly two outcomes, and printing is the default:

- **bare slash-command call → invoke** — run the command in this session, immediately, with no approval turn and no `AskUserQuestion` gate.
- **anything else → print** — emit the `🎯 Start with:` line and stop, exactly as before.

**Normalization.** Before classifying, take the subtask text (everything after the `- [ ] ` marker), then: trim whitespace; strip an optional leading `Run ` or `Invoke ` verb (case-insensitive); strip surrounding backticks. So `` Run `/start-day` `` and `/start-day` normalize to the same token. Nothing else is stripped — this list is exhaustive by design, and matches the spec's Security / Abuse section verbatim.

Residue after normalization means print, not invoke. `` Run `/start-day`. `` keeps a trailing `.`, fails the single-token check, and is printed. That fallback is deliberate: erring toward print is always safe, erring toward invoke is not.

**Bare slash-command call.** The normalized text is a bare slash-command call when *all* of these hold:

1. It starts with `/`.
2. It is a single command token, optionally followed by arguments.
3. The command token matches the allowlist below.
4. Every argument is plain text or a double-quoted string containing no shell metacharacters.

**Allowlist** — first-party Claude Code commands, plus the active vault's own:

- `/vault-cli:*`
- `/dark-factory:*`
- `/coding:*`
- bare-name commands and skills from the plugins above, **or from the active vault's own `.claude/commands/` directory** (for example `/start-day`, `/email-inbox`, `/update-task`)

The vault-local clause is deliberate, not an oversight. `recurring-task-creator` generates task files whose first subtask is routinely a bare vault-local command, and those commands live in `<vault>/.claude/commands/`, not in any plugin. Do not read "first-party" as "plugin-shipped" and reject them — that reading contradicts the examples. (Written out 2026-09-01: the bullet previously said "shipped by those same plugins" while citing `/start-day`, which is vault-local. A reader resolving that contradiction by matching the example lands on the wider blast radius, which is the opposite of what this section is for.)

Everything else is outside the boundary and is **never auto-invoke**d — print it instead. That includes shell commands, `make` targets, `bash …`, file paths, URLs, and commands from any other plugin or marketplace. The allowlist is what bounds blast radius, not the reader's attention: task files are not always operator-authored (`recurring-task-creator` generates them from YAML, and vaults sync across machines).

**Disqualifiers.** Any one of the following disqualifies a subtask from auto-invoke — print it instead:

- prose surrounding the command beyond the stripped `Run `/`Invoke ` verb, e.g. `Run /start-day and check the output` or `Before standup, /start-day`
- shell metacharacters in an argument: `` ` ``, `$`, `|`, `&`, `;`, `>`, `<`, `(`, `)`, newline
- a second command on the same line, e.g. `/plan-task then /execute-task`
- a command token that does not resolve when invoked — an unknown name is printed, never guessed at or approximated

When in doubt, print. A printed subtask costs the operator one keystroke; a wrongly invoked one costs a command execution they did not choose.

**How to invoke.** Print the DoD block first (so the destination stays visible), then print `🚀 Running: <normalized command>` and invoke it with `Skill: <command without the leading slash> "<args, if any>"` — the same form `/vault-cli:work-on-task` Phase 5 uses. The invoked command's own output becomes the tail of this command's output; do NOT re-print `🎯 Start with:` afterwards.

**Under NO-ASK, the mode travels with the call.** Append ` --non-interactive` to the invoked command's arguments, exactly as `/vault-cli:work-on-task` Phase 5 does when it chains into this command. The flag must not stop here: an auto-invoked command that does not know it is headless will reach its own interactive gate and wait on an operator who cannot answer.

**And if the callee cannot satisfy that contract, print instead of invoking.** A command that defines no non-interactive contract, or whose contract requires a confirmation it cannot obtain headlessly, is not eligible for auto-invoke under NO-ASK — treat it exactly like a disqualified subtask and emit the `🎯 Start with:` line. A gate with nobody to answer it is a stall, not a question, and the stall is silent: the callee may do substantial irreversible-looking work (fetching, marking read, staging) before reaching its gate, then stop with the task parked in `execution` and its first subtask unchecked. Printing costs the operator one keystroke on resume; stalling costs a run that looks started and is not. (Observed 2026-09-01: a headless chain auto-invoked `/email-inbox`, whose safety rule forbids disposing of mail without explicit confirmation — it had no way to ask and no way to proceed.)

## Notes

- **Idempotent re-entry.** Safe to re-run on `phase: execution` — no mutation, just re-prints the work block + destination. Useful as a session-start "where was I?" command.
- **Hard checks duplicated, not shared.** The 4 plan-task checks are re-implemented inline rather than factored into a sub-agent or shared CLI verb. Keeps both commands self-contained and fast; revisit if a third caller (e.g. `/vault-cli:complete-task` pre-check) needs the same logic.
- **Planning is non-skippable.** A task at `phase: todo` or with an empty `phase` is refused with a pointer to `/plan-task`. The two are not interchangeable — `todo` is the operator's approval inbox, while an empty phase is an unentered row that `task approve` cannot accept; see § 3. This is the stricter sibling of `/work-on-task`'s informational nudge: nudge informs, execute-task blocks.
- **Status flips happen, phase flips don't (when planning gates fail).** Resume-from-paused is a separate concern from "is planning complete" — flipping `hold → in_progress` is always safe; flipping `planning → execution` requires the gates.
- **No daily-note tracking, no guide search.** Those belong to `/vault-cli:work-on-task`. This command is purely the gate + work-block kickoff.
- **Reads `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md`** as the canonical rule source for the 4 hard checks — same source `/plan-task` and `task-auditor` use.
- **Auto-invoke is allowlist-bounded, not heuristic.** A subtask that is nothing but an allowlisted slash command — plugin-shipped or vault-local — is executed; everything else is printed. The rule converts a string from a markdown file into an executed command, so the boundary is a fixed allowlist plus explicit disqualifiers — see § Subtask classification. Sandboxing what an allowlisted command does once invoked is the existing permission model's job and is unchanged here; what *is* now in scope is the headless case, where a callee that cannot answer its own confirmation gate is printed rather than invoked.

## Integration

Task lifecycle:

1. `/vault-cli:create-task` — capture (lenient)
2. `/vault-cli:work-on-task` — orient (status + guides + daily note), then auto-chain plan → execute (interactive)
3. `/vault-cli:plan-task` — sharpen (9 hard gates); never flips phase
4. **`/vault-cli:execute-task`** — the sole gate; flips planning → execution + prints first subtask + DoD reminder — this command
5. Start work — while working, use any of:
   - `/vault-cli:update-task` — log completed work, sync to daily note / parent goal
   - `/vault-cli:task-status` — grouped-checkbox status (Success Criteria / Tasks / DoD) + next step
   - `/vault-cli:next-steps` — next actionable steps; offer defer if nothing left today
6. `/vault-cli:sync-progress` — flush conversation to daily note + task pages
7. `/vault-cli:complete-task` — close task
8. `/vault-cli:session-close` — verify session is safe to end (synced, committed, no orphaned state)

Output ends with one of:
- `🚀 Running: <command>` followed by that command's own output (first unchecked subtask was a bare allowlisted slash-command call)
- `🎯 Start with: <subtask>` + `📋 When done, verify: <DoD>` (gate passed or idempotent re-entry)
- `❌ Plan not ready. Run /vault-cli:plan-task first.` (hard checks failed)
- `❌ Task closed (...).` + the reopen sequence (status/phase terminal)
- `❌ Planning gate not run. Run /vault-cli:plan-task first.` (phase: todo, or empty phase)
- `❌ No task detected. Pass a task identifier or name.` (input error)
