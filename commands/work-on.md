---
description: Auto-detect task, goal or topic from argument and dispatch to the correct assistant — one command, no type-memorization required
argument-hint: <name-or-jira-id>
allowed-tools: [Task, AskUserQuestion, Skill, Bash(vault-cli resolve *)]
---

Auto-detects whether `<name-or-jira-id>` is a task, goal or topic, then dispatches to the appropriate command. Eliminates the need to remember `/vault-cli:work-on-task` vs `/vault-cli:work-on-goal` vs `/vault-cli:work-on-topic`.

## Usage

```bash
/vault-cli:work-on BRO-12345                          # Jira-ID → task (regex match, zero CLI calls)
/vault-cli:work-on "Existing Task Name"               # probe vault → task → work-on-task-assistant
/vault-cli:work-on "Existing Goal Name"               # probe vault → goal → work-on-goal-assistant
/vault-cli:work-on "Existing Topic Name"              # probe vault → topic → work-on-topic
/vault-cli:work-on "Not Found"                        # not found → always create (free text → pick task/goal; Jira ID → task)
```

## Process

### Phase 1 — Classify

1. **Validate input**: if no argument or empty string → print `❌ Pass a task/goal/topic name or Jira ID: /vault-cli:work-on "<name-or-jira-id>"` and STOP

   **Parse the mode first.** If `$ARGUMENTS` contains `--non-interactive` → set `MODE=non_interactive` and strip that token before classifying; otherwise `MODE=interactive`. Use the stripped argument everywhere below, and forward the flag to whichever command this one dispatches (step 6 appends it for the topic route). Without this, a headless caller reaches the Notes fallback below and stalls on an `AskUserQuestion` nobody can answer.

2. **Jira-ID fast path**: if argument matches `^[A-Z][A-Z0-9]+-\d+$` (e.g. `BRO-20996`, `TRADE-1234`), classification is `task` — goals never have Jira IDs. Skip to Phase 2 dispatch. Zero CLI calls, zero vault probes.

3. **Probe via resolve**: run `vault-cli resolve "<argument>" --output json`. Parse the output:
   - `found: true, type: "task"` → classification = `task`
   - `found: true, type: "goal"` → classification = `goal`
   - `found: true, type: "topic"` → classification = `topic`
   - `found: true, type: "ambiguous"` → classification = `ambiguous` (see step 6)
   - `found: false` → classification = `not_found`

### Phase 2 — Dispatch

4. **If `task`**: invoke the `vault-cli:work-on-task-assistant` agent with the argument as the prompt:
   ```
   Task tool with:
     subagent_type: 'vault-cli:work-on-task-assistant'
     prompt: 'Find details and guides for: {argument}'
   ```
   Then continue with Phase 3 (drive to execution), identical to `commands/work-on-task.md` Phase 5.

5. **If `goal`**: invoke the `vault-cli:work-on-goal-assistant` agent:
   ```
   Task tool with:
     subagent_type: 'vault-cli:work-on-goal-assistant'
     prompt: 'Find goal: {argument} and prepare work context'
   ```
   The assistant handles task selection and delegation — exactly as `commands/work-on-goal.md` Process step 2.

6. **If `topic`**: invoke `/vault-cli:work-on-topic "<argument>"` via `Skill: vault-cli:work-on-topic "<argument>"` (append ` --non-interactive` in NO-ASK mode). It shows the topic's member goals with their statuses and SC tally, picks the next goal, and hands it off. It does **not** execute anything — see Phase 3's topic note.

7. **If `ambiguous`**: print every candidate from `.candidates` as `<type> — <name>`, then `❌ Ambiguous name — "<argument>" matches more than one entity kind. Re-run with /vault-cli:work-on-task, /vault-cli:work-on-goal or /vault-cli:work-on-topic to choose.` and STOP. Never guess which one was meant.

8. **If `not_found`**: run Phase 4 (Handle not_found).

### Phase 3 — Drive to execution

**The `topic` route does not auto-chain.** `/vault-cli:work-on-topic` surveys a topic and hands a goal off; it never runs `plan-task` or `execute-task` and never flips a phase. Its own output is the final output — do not chain into it.

When the `work-on-task-assistant` (task route) or `work-on-goal-assistant` (goal route) report ends with `Ready to work on this task.`, resolve `<name>` from the `📋 Task: <name>` line and follow `commands/work-on-task.md` Phase 5 exactly: **both modes auto-chain** `Skill: vault-cli:plan-task "<name>"` → (on `✅ Plan ready` or `✅ Task sharpened`) `Skill: vault-cli:execute-task "<name>"`, stopping at planning if plan-task reports unresolved gaps. In non-interactive / headless mode, append ` --non-interactive` to both skill arguments so the chain runs under NO-ASK — no `AskUserQuestion` anywhere, gaps printed rather than asked. This applies to both the task route and the goal route. The goal route does NOT re-invoke `work-on-goal-assistant` — it takes the selected task name from the assistant's already-returned `📋 Task: <name>` line and auto-chains that task's plan → execute.

**Session-connect surfaces through the chain.** Whichever route runs, the underlying assistant (task or goal) sets the entity's `claude_session_id` frontmatter to the current session when empty (real UUID detected from the transcript dir, falling back to the entity name) and reports it. `commands/work-on-task.md` Phase 5 step 5 then echoes the `/rename <name>` hint — the session gets named after the entity, connecting it to the task/goal in the session list / Vault UI.

### Phase 4 — Handle not_found (always create)

`work-on` **always creates a file** on `not_found` — never a "create it?" consent prompt. The only question is *which type*, and that depends on how Phase 1 classified the input.

**Headless gate (checked first):** if this command was invoked headlessly — the calling context cannot answer `AskUserQuestion` (e.g. the `vault-cli work-on` CLI bootstrap runs `claude --print` and passes `--non-interactive`) — create nothing, since the interactive create skills cannot run under `claude --print`. Print the `not_found:` report and STOP. (The Jira-ID branch below also inherits `commands/work-on-task.md` Phase 4's own non-interactive gate.)

Branch on the Phase 1 classification path:

- **Jira-ID input** (Phase 1 step 2 fast-path → `task`): delegate to `commands/work-on-task.md` Phase 4 verbatim — it auto-creates the task (no prompt), then re-invokes `work-on-task-assistant`. A Jira ID is unambiguously a task.
- **Free-text input** (Phase 1 step 3 `resolve` returned `found: false` → type genuinely unknown): the file type cannot be inferred, so ask **only which type** via `AskUserQuestion` — two options, **no "stop / don't create" escape** (this is type disambiguation, not a consent gate):
  1. `Task` — invoke `Skill: vault-cli:create-task "<SUGGESTED_NAME>"`, then on success re-invoke `work-on-task-assistant` (`prompt: 'Find details and guides for: <new task title>'`)
  2. `Goal` — invoke `Skill: vault-cli:create-goal "<SUGGESTED_NAME>"`, then on success re-invoke `work-on-goal-assistant` (`prompt: 'Find goal: <new goal title> and prepare work context'`)

  `SUGGESTED_NAME` is the input string verbatim (free text has no Jira summary to derive from). On create failure or user cancel inside the create skill, print `❌ Create failed or was cancelled. No file created; no follow-up invocation.` and STOP.

## Integration

Task lifecycle (extends `commands/work-on-task.md` Integration section):

1. `/vault-cli:create-task` / `/vault-cli:create-goal` — capture
2. **`/vault-cli:work-on`** — orient + auto-detect type + dispatch, then auto-chain plan → execute (both modes) — this command
3. `/vault-cli:plan-task` — sharpen; auto-invoked by work-on (interactive), or run directly
4. `/vault-cli:execute-task` — gate planning → execution; auto-invoked by work-on when the plan is clean, or run directly
5. Work → `/vault-cli:update-task` / `/vault-cli:task-status`
6. `/vault-cli:sync-progress` → `/vault-cli:complete-task`
7. `/vault-cli:session-close`

## Notes

- `work-on-task.md`, `work-on-goal.md` and `work-on-topic.md` are functional aliases. `work-on` uses the task route for Jira IDs (unambiguous task) and the free-text route for unknown types; the goal route delegates to `work-on-goal-assistant`, which shares work-on-goal's find-or-create behavior (auto-creates the goal on `not_found`); the topic route delegates to `work-on-topic`, which never creates.
- No hardcoded Jira hostname, project key, or vault path — everything detected at runtime
- `vault-cli resolve` dependency: must be installed (binary with `topic` support). If `resolve` exits non-zero or outputs invalid JSON: in ASK mode print a clear error (`❌ vault-cli resolve failed — ensure vault-cli is installed and current`) and fall back to `AskUserQuestion` asking the user to pick task vs goal manually; in NO-ASK mode print the same error and STOP — never ask a caller who cannot answer.
- Works in any vault registered with `vault-cli config`
