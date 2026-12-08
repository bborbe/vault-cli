---
description: Create a new goal in the configured vault with guided prompts
argument-hint: "[goal description] [--non-interactive] [--vault NAME] [--objective NAME]"
allowed-tools: [Task, Read, Write, Glob, Grep, Bash, AskUserQuestion]
---

Invoke the goal-creator agent to create a goal file in the vault.

Parse `$ARGUMENTS`:
- `--non-interactive` (deprecated alias: `--tool`) → MODE=non_interactive (orchestration mode, JSON output, no prompts)
- `--vault NAME` → target a specific vault (otherwise use the default vault from `~/.vault-cli/config.yaml`)
- `--objective NAME` → link to parent objective by name (interactive mode resolves via Glob/AskUserQuestion if ambiguous)
- Remaining text → goal description / title

Pass the parsed arguments to the goal-creator agent.

**Operator work in the description is planned as its own task.** When the goal description names work only the operator can do (an export from an external tool, a review of generated output, a play-test), the goal-creator applies the size test in claude-supervisor `docs/attention-and-delegation.md` § 4 (installed at `~/.claude/plugins/marketplaces/claude-supervisor/docs/attention-and-delegation.md`) — work that fails it is listed in `# Tasks` as its own `role: human` task, and the agent task that waits on it names it in `blocked_by`; work that passes it is an attention card and gets no task. Keep that part of the description intact when passing it on; do not fold it into an agent step.
