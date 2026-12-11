---
description: Work on a topic — show the topic's context (member goals with status, SC tally), pick the next goal, and hand it off (Start / Resume / leave alone) instead of executing it; never flips a goal or task to execution
argument-hint: "<topic-name> [--non-interactive]"
allowed-tools: [AskUserQuestion, Bash(vault-cli resolve *), Bash(vault-cli topic show *), Bash(vault-cli goal get *), Bash(vault-cli goal counts *), Bash(vault-cli goal work-on *)]
---

## Usage

```bash
/vault-cli:work-on-topic "Topic Name"
/vault-cli:work-on-topic "Topic Name" --non-interactive
```

The topic name is **required** — pass it as a quoted string. A topic is the cross-cutting container above goals: this command shows which goals sit under it, which one to pick next, and hands that goal off. It never executes anything.

## Process

1. **Parse input**
   - Parse `$ARGUMENTS`: if it contains `--non-interactive` → set `MODE=non_interactive` and strip that flag token; otherwise `MODE=interactive`. Use the stripped arguments as the topic identifier everywhere below — NEVER pass the flag token into a `vault-cli` call.
   - If no argument remains after stripping: `❌ Pass a topic name: /vault-cli:work-on-topic "Topic Name"` and STOP

   **`MODE=non_interactive`** is for headless callers (`claude --print`). The command NEVER calls `AskUserQuestion`; a gate that would ask instead prints and stops.

2. **Look the topic up — typed, never guessed**
   - Run `vault-cli topic show "<name>" --output json`. Success → continue.
   - On a not-found error, run `vault-cli resolve "<name>" --output json` only to name what the entity actually is, then print `❌ "<name>" is a <type>, not a topic. Use /vault-cli:work-on-<type>.` — and for `type: "ambiguous"` name both candidates — and STOP.
   - Any other `topic show` error → print it and STOP. This command never creates a topic.
   - **Why the typed lookup, not the ambiguity stop:** the operator already chose the type by invoking this command, so a goal/topic collision must not block it. The ambiguity stop belongs in `/vault-cli:work-on`, where the type is genuinely unknown.

3. **Show the topic context**
   - `vault-cli topic show "<name>" --output json` for the topic's own frontmatter — read `fields.status` and `fields.phase`. Member goals are NOT topic frontmatter: take them from the topic's Goals section — `# Goals` or `## Goals`, whichever the page uses — ignoring fenced code blocks and counting only bullet lines that name a wikilink. That is the same parser `vault-cli goal complete` uses, so the two commands never disagree about membership.
   - For each member goal, read `vault-cli goal get "<goal>" status --output json` and `phase`, plus `priority` (needed by step 4), and `vault-cli goal counts "<goal>" --output json` for `sc_ticked` / `sc_total`.
   - Print one block: the topic's `status` / `phase`, then one line per member goal — name, `status`, `phase`, SC tally — then the total (`N goals · M in_progress · K terminal`). Keep the order the topic page lists them in.

4. **Pick the next goal** — never invent work
   - Among the topic's member goals, prefer `in_progress` over `backlog`/`next`, then the lowest `priority` number, then the topic page's order. Terminal goals (`completed` / `aborted`) are never picked.
   - If every member goal is terminal: print `✅ All goals under "<topic>" are terminal — nothing to hand off.` and STOP.

5. **Session check — what the goal records, not a liveness verdict**
   - Read the picked goal's recorded session: `vault-cli goal get "<goal>" claude_session_id --output json`.
   - Empty → offer Start (step 6).
   - Non-empty → report it as a **recorded** session and offer Resume with that id. Do not claim it is live.
   - If liveness could only be established with a tool this command does not preapprove, report `indeterminate` and stop — never guess, and never reach for an unapproved command (a headless caller would stall on its permission prompt).
   - **Never read `status: in_progress` as "someone is working this"** — it is a queue state, not a liveness signal.

6. **Hand off — never execute**
   - **Start** (goal has no recorded session): `vault-cli goal work-on "<goal>" --mode headless` — the same call vault-ui's ▶ Start on a goal makes: it spawns a goal session that surveys the goal and hands off its next task. ASK mode gets explicit confirmation first; NO-ASK mode prints the command and the `--resume <session_id>` follow-up instead of running it.
   - **Resume**: print the resume command for the recorded session id.
   - **Leave alone**: print the picked goal and stop.
   - In ASK mode present the available actions via `AskUserQuestion` (Start / Resume / Leave alone), then act on the answer.
   - **No phase write of its own.** This command never runs `plan-task`, `execute-task`, or any phase flip. The one phase write in the whole flow belongs to the started command: `vault-cli goal work-on` advances an operator-flagged goal `todo → planning` on entry (`pkg/ops/goal_workon.go`). NO-ASK never runs it, so NO-ASK writes nothing.

7. **NO-ASK — survey, record, stop**
   Under `--non-interactive`: print the context block, the picked goal, its session state and the Start / Resume command, then STOP. No `AskUserQuestion`, no auto-start, no phase write.

## Notes

- **Why inline, not a sub-agent:** the whole job is a few `vault-cli` reads plus one hand-off decision; a sub-agent would add a dispatch round without adding judgment.
- **Read-only except the hand-off.** Every step before 6 reads; step 6 starts a session only on explicit confirmation (ASK) or prints the command (NO-ASK).
- **Never creates.** A missing topic or a missing member goal is reported, never created — topic creation and goal framing are separate commands.
- **Typed lookup here, ambiguity stop in `work-on`.** This command looks the topic up directly (`topic show`), because the operator already chose the type; `/vault-cli:work-on` is where a goal/topic collision must stop, since there the type is unknown.

## Integration

Topic-first workflow:

1. `/vault-cli:work-on-topic "<name>"` → context + next-goal pick + session-state check, then hand off
2. The goal runs in its own session; re-run this command to survey the topic and pick the next goal
3. `/vault-cli:update-topic` reconciles the topic page against disk after the goals move

Sibling commands:
- `/vault-cli:work-on-goal <name>` — goal-first workflow (the hand-off this command performs)
- `/vault-cli:work-on-task <id>` — direct task prep
- `/vault-cli:work-on <name>` — auto-detect task / goal / topic, dispatch to the matching command
- `/vault-cli:topic-status` — topic progress only, no delegation
