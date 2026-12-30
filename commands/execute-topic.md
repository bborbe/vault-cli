---
description: Gate planning → execution for a topic. Re-runs the five structural checks; on pass flips phase to execution. Refuses on any failed check with no phase mutation.
argument-hint: "<topic-file-path-or-name> (or detects from conversation)"
allowed-tools: [Read, Edit, Glob, Bash, AskUserQuestion, Task, Skill, WebFetch]
---

The **hard gate** between a topic's planning and execution. Refuses to flip `phase: planning → execution` unless all five structural checks pass. Idempotent on `phase: execution` — re-run it to confirm the topic is past the gate.

This command **must stay inline** — it analyzes the parent conversation when no argument is given; a sub-agent cannot see the conversation.

## When to use

After a topic's plan is genuinely complete, to formally enter execution. Re-run any time to confirm the topic cleared the gate.

```bash
/vault-cli:execute-topic                          # detects from conversation
/vault-cli:execute-topic "Some Topic Name"
/vault-cli:execute-topic 23\ Topics/Some\ Topic.md
```

## Process

### 1. Resolve topic path

**With argument:** exact path if path-like, else `Glob` `<topics_dir>/*<arg>*.md`. **Resolve the folder from `vault-cli config`, never a literal** — the per-vault folder is declared, not fixed (this vault renumbered its folders on 2026-09-13, which is how a hardcoded path once came to prepend a folder that no longer existed):

```bash
TOPICS_DIR=$(vault-cli config list --output json 2>/dev/null | python3 -c "import json,sys,os;cwd=os.path.realpath(os.getcwd());d=json.load(sys.stdin);print(next((v.get('topics_dir') or '23 Topics' for v in d if os.path.realpath(os.path.expanduser(v['path']))==cwd),'23 Topics'))" 2>/dev/null || echo "23 Topics")
```

The `|| echo` is a last-resort fallback for a vault with no config entry, not a default to prefer. Multiple matches → list and STOP. Zero → STOP.

**Without argument — detect from conversation** (in this priority order):

1. Most recent `/supervisor:topic-verify` or `/worker-verify` output — scan the parent conversation for the resolved topic name.
2. Most recent `[[Topic Name]]` wikilink referenced as a topic subject.
3. Most recently modified file in `<topics_dir>/`.

Multiple matches → ask via `AskUserQuestion`. Zero → `❌ No topic detected. Pass a topic identifier or name.` STOP.

Print `Detected topic: <name>` on first line so owner can interrupt before any state mutation.

### 2. Read status + phase

```bash
vault-cli topic get "<name>" status --output json
vault-cli topic get "<name>" phase --output json
```

### 3. Refusal cases (no mutation, exit non-zero)

Refuse and STOP if any apply:

- `status: completed` OR `status: aborted` → `❌ Topic closed (status: <value>). Reopen: vault-cli topic set "<name>" status in_progress; vault-cli topic set "<name>" phase planning — there is no reopen subcommand.` (the phase set is legal here because the topic is not in the inbox)
- `phase: done` → `❌ Topic phase is done. Reopen with the same two commands as above.`
- `phase: todo` OR `phase` empty AND `status: in_progress` → `❌ Topic has no plan yet (phase: todo). Approve it with vault-cli topic approve "<name>" once the topic passes /supervisor:topic-verify.` (planning is non-skippable; a topic with no `phase` key is exempt from the gate, so set `phase: todo` first with `vault-cli topic set "<name>" phase todo`)
  - **Exception — an operator-flagged `todo` topic is already approved.** When the row carries `flag: true` with `flag_set_by` `operator`/`legacy`, run `vault-cli topic work-on "<name>" --mode headless` (it advances `todo → planning` with no `approved_*` write) and re-read the phase instead of refusing. An agent-set or unattributed flag is not an approval and keeps the refusal. ⚠️ **Run it only when the topic already carries a `claude_session_id`; with the field empty, refuse as above.** `topic work-on` starts a new Claude session when that field is empty. This command never writes `claude_session_id` itself to clear the guard — the session that owns the topic records it in its own flow. `--mode headless` is load-bearing: the default `auto` follows stdin, and on a terminal it execs `claude --resume <id>`.

### 4. Status entry contract (mutate, then continue)

If `status` is in `next` / `backlog` / `hold` → flip to `in_progress`:
```bash
vault-cli topic set "<name>" status in_progress
```
Print: `ℹ️ Status: <old> → in_progress (resume from <old>)`

If `status` is already `in_progress` → continue, no mutation.

### 5. Run the five structural checks (collect ALL failures — never short-circuit)

The check set is **closed at five**. Topics carry **no** `# Definition of Done` — `# Completion Gate` is the DoD analogue at this level. A gate demanding `# Definition of Done` would fail every real topic.

Read the topic file once, then evaluate:

1. **`# Success Criteria` present** — the heading exists. Report by name if missing.
2. **`# Completion Gate` present** — the heading exists. Report by name if missing.
3. **`## Goals` present with ≥1 entry** — the section exists and lists at least one member. Report by name if missing or empty.
4. **Success Criteria binary** — `# Success Criteria` carries ≥ 2 binary checkboxes (`- [ ]` / `- [x]`). Report the count found.
5. **Criterion shape** — every `# Success Criteria` item and every `# Completion Gate` item carries an intent clause ("so that …") and an acceptance class (hard invariant, or optimization target with an operator-approved stopping rule); a zero/every criterion carries a mechanical inflow stop (scope definition frozen, inventory outside `# Success Criteria`); and no SC or Completion Gate box requires tasks or children to be completed or restates closing itself. Report each failing item by number and rule name — `intent-clause`, `acceptance-class`, `stopping-rule`, `inflow-stop`, `no-inventory`, `child-required`, `self-closing` (canonical list: `https://github.com/bborbe/vault/blob/v0.3.1/docs/task-writing.md` § Criterion Shape). The ~7-criteria cap is advisory — a note, never a failure.

**The member-links-resolve check is DELEGATED, not reimplemented.** Check 3 requires "≥1 entry, all resolving" — the *presence* half is checked here, the *resolving* half is delegated:

```
/supervisor:topic-verify "<name>"
```

`/supervisor:topic-verify` (claude-supervisor plugin) is the shipped verifier and owns the member-links-resolve check — its **check 2**. Do **not** reimplement link resolution where it can run: two implementations drift, and delegating honors [[Phase-Gated Topic Flow]] SC5 *"is called (not reimplemented)"*.

**Fallback — when the verifier cannot run here.** Two cases: the supervisor plugin is not installed (the command is absent), or this is a worker session (it is a topic-tier command; never call it from a session that works a task). Then check with a plain file lookup: take `goals_dir` and `tasks_dir` from `vault-cli config list` the way step 1 takes `topics_dir`, and for each `## Goals` list entry's `[[link]]` (without `|alias` or `#heading`) look for an exact, case-insensitive `<link>.md` in the goals folder, then in the tasks folder (an entry may name a task). Every link found → pass. Any link missing, no linked entry, or no resolvable folder → this gate's check 3 fails; name it. Print `ℹ️ Member links checked by file lookup (<plugin not installed|worker session>)`.

⚠️ **Consume check 2's result ONLY — never `topic-verify`'s aggregate verdict.** It reports **sixteen** rows: eleven page checks (necessity, excess, Completion-Gate checkability, no-double-declaration, `## Goals` entry format, status consistency, Status Summary reconciliation, …), one coverage read and four advisory rows. Refusing on its aggregate verdict would make this gate wider than its declared closed set of five and would refuse a structurally-complete topic for reasons outside this gate's authority. Read the report's `2. Member links resolve` line:

- `PASS` → the check passes.
- `FAIL` → this gate's check 3 fails. Name `topic-verify check 2` as the failing check and quote its reported issue.
- `UNPROVEN` → treat as a failure of check 3 and say so plainly. The verifier reports `UNPROVEN` when the page has no member set to resolve, which is not evidence of health.
- `SKIPPED`, or no such line (the run aborted) → the check did not run, which is not a pass. Treat as a failure of check 3 and quote the reason.
- `DRIFT` is a token only check 8 carries and is explicitly **not** a failure — it cannot appear on check 2.

The other fifteen rows are the topic's own governance and are reported by `/supervisor:topic-verify` for its own caller. They do not gate this transition.

### 6. Phase transition or refusal

**If ANY check failed AND `phase: planning`:**

Print:
```
❌ Topic not ready. Failed checks:
- <check name>: <one-line reason>
```

STOP. Do NOT flip phase. The topic's frontmatter must still read `phase: planning`.

**If all five checks pass AND `phase: planning`:**

```bash
vault-cli topic set "<name>" phase execution
```
Print: `✅ Phase: planning → execution`

**If `phase: execution`:** no flip, no check (already past the gate). Print: `ℹ️ Already in execution.`

## Notes

- **Refuses, never repairs.** A failed check is reported and the gate stops — the topic's owner fixes the page. This command never edits the topic's content, only its `phase`.
- **Five checks, closed set.** Do not add checks here. Topics have no `# Definition of Done`; `# Completion Gate` is the analogue.
- **Delegation is load-bearing.** The resolve half of check 3 belongs to `/supervisor:topic-verify`; the file lookup in step 5 is only the fallback for a session that cannot call it. Replacing the call with the lookup would violate the flow-vs-instrument split named in [[No Command Takes a Topic From Drift to Ready-to-Start]].
- **Reads the vault's [[Topic Writing Guide]]** as the canonical rule source for what a well-formed topic requires.
- **Idempotent on `phase`.** Safe to re-run on `phase: execution` — it writes nothing to `phase` and just confirms the topic is past the gate. (Step 4 still runs first, so a topic sitting at `phase: execution` with a non-`in_progress` status is moved to `in_progress`; that is the status entry contract, not a phase mutation.)

## Integration

Topic lifecycle:

1. `/supervisor:topic-verify` — validate (read-only, sixteen rows, eleven of them page checks; topic-tier, needs the supervisor plugin)
2. `/worker-verify` — take a topic from drift to ready-to-start (read-only, advises fixes)
3. **`/vault-cli:execute-topic`** — the gate; flips planning → execution on a clean pass, refuses otherwise — this command
4. Work the topic's members via the task/goal lifecycle

Output ends with one of:
- `✅ Phase: planning → execution` (gate passed)
- `ℹ️ Already in execution.` (idempotent re-entry)
- `❌ Topic not ready. Failed checks: ...` (one or more checks failed)
- `❌ Topic has no plan yet (phase: todo).` (phase: todo)
- `❌ Topic closed (...).` + the reopen sequence (status/phase terminal)
- `❌ No topic detected. Pass a topic identifier or name.` (input error)
