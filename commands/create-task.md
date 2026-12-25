---
description: Create a new task in the configured vault with guided prompts
argument-hint: "[task description] [--docs-only|--code] [--non-interactive] [--vault NAME]"
allowed-tools: [Task, AskUserQuestion, WebFetch]
---

Create one task file in the vault — two when the description mixes agent work with operator work too large for an attention card: the chosen agent then splits the operator work out as its own `role: human` task and puts it in the agent task's `blocked_by` (shape: `https://github.com/bborbe/vault/blob/v0.3.1/docs/task-writing.md` § Human review task). Which agent performs the write depends on whether the task is a docs-only change, so resolve that first.

## Parse arguments

- `--docs-only` → `ROUTE=docs` (explicit)
- `--code` → `ROUTE=code` (explicit)
- `--non-interactive` (deprecated alias: `--tool`) → `MODE=non_interactive` (JSON output, no prompts)
- `--vault NAME` → target a specific vault (otherwise resolve it per **Resolve the vault** below — never fall through to the default vault)
- Remaining text → task description / title

**`MODE` defaults to `interactive` when `--non-interactive` is absent.** The route block below switches on it, so it is always assigned — an unset `MODE` matches neither arm and leaves `ROUTE` unassigned.

## Resolve the vault

- `--vault NAME` given, or cwd inside a vault path → use it.
- Neither → ask with `AskUserQuestion`, offering the vault names from `vault-cli config list`. Never infer the vault from the task's topic, and never fall through to `default_vault`: the configured default is a different vault, and landing there is a silent wrong answer.
- **`MODE=non_interactive`** → do not ask and do not default. Fail with `❌ Pass --vault — the vault cannot be inferred headlessly.` and STOP. Mirrors the route block's arm above: a headless caller cannot answer, and a wrong guess silently takes the wrong path.

Same convention as `commands/reflect.md` and `agents/graph-auditor.md` — resolve the vault, or ask; do not guess.

## Resolve the route

Every path below either assigns `ROUTE` or stops; nothing falls through.

If **both** `--docs-only` and `--code` were passed → fail with `❌ Pass only one of --docs-only / --code — they are mutually exclusive.` Without this guard neither branch below runs and the command dispatches nothing at all.

If neither was passed:

- **`MODE=interactive`** → ask exactly one `AskUserQuestion`:
  *"Docs-only change (guide / KB page / runbook / note)?"*
  1. **Yes — write the file directly** → `ROUTE=docs`
  2. **No — full task-creator pipeline** → `ROUTE=code`

  Take the selected option's key as `ROUTE`. Do not ask again, and do not ask anything else.

- **`MODE=non_interactive`** → do **not** infer the route from the title; a headless caller cannot answer, and a wrong guess silently takes the wrong path. Fail with `❌ Pass --docs-only or --code — the route cannot be inferred headlessly.` and STOP.

## Failures

A failure prints its human line, and in `MODE=non_interactive` **also** writes the machine-readable object to stdout — that mode's contract with its caller is a single JSON object, so prose alone is unparseable to a headless caller:

```json
{"success": false, "error": "<the human line>"}
```

## Dispatch

- **`ROUTE=docs`** → dispatch the **`task-writer`** agent.
- **`ROUTE=code`** → dispatch the **`task-creator`** agent.

Pass the parsed arguments — the description, `--vault`, `--non-interactive` — to the chosen agent. Strip `--docs-only` / `--code`; they are routing flags and mean nothing to the agents.

**Both agents write `role:` and `mode:` at creation**, from the role × mode decision matrix — single home `claude-supervisor` `docs/role-mode-matrix.md` (installed at `~/.claude/plugins/marketplaces/claude-supervisor/docs/role-mode-matrix.md`); cited, never restated. A body with no signal takes the matrix defaults (fields are omitted only when the matrix file is unreadable), so `/supervisor:open` reads the decision instead of re-deriving it.

Do NOT chain `/vault-cli:plan-task` — leave the task at `phase: todo` for the operator to approve.
