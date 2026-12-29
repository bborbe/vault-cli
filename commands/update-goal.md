---
description: Update goal with completed work, close through the vault-cli verb when done, management summary, and next-step suggestion — delegates to goal-manager-agent
allowed-tools: Task
argument-hint: (detects from conversation)
---

Update goal progress: auto-detect goal from the current conversation, close through `vault-cli goal complete` when the goal's Success Criteria and Definition of Done are all evidenced, refresh the management summary, calculate metrics, and suggest the next step.

## Process

1. **Validate input** (none expected — agent auto-detects from conversation context).

2. **Invoke goal-manager-agent**:
   ```
   Task tool with:
     subagent_type: 'vault-cli:goal-manager-agent'
     prompt: 'ACTION: update\nARGS: (none — detect goal from conversation context)'
   ```

3. **Done.**

The agent handles:
- Detect goal from conversation context (wiki-links, file paths, mentions)
- Read goal structure + subtask statuses (resolved against `tasks_dir` for the active vault)
- Analyze conversation for completed work
- Close through `vault-cli goal complete` when the goal's Success Criteria and Definition of Done are all evidenced — the verb is the gate; the agent never ticks boxes by hand
- Determine if the change is noteworthy
- If noteworthy: write one entry to the goal's log file with `vault-cli log append "<goal>" --vault "<vault>" --text "<what changed>"` and refresh `## Current Status` / management summary — never add a dated entry to the page's `# Progress` or `## Recent Progress` section
- If noteworthy: append a goal-level entry to today's daily note
- Calculate metrics (tasks remaining / completed, success-criteria coverage, time horizon)
- Suggest the next concrete step

## Notes

- Vault detection via `vault-cli config list` + `$PWD`; folders (`goals_dir`, `tasks_dir`, `daily_dir`) come from the matched vault config
- No hardcoded paths or vault assumptions
- **Never appends to the page** — a noteworthy change writes one entry to the goal's log file (`vault-cli log append "<goal>" --vault "<vault>"`, which also adds the page's `Log: [[<goal> Log]]` link when missing); a run that changed nothing writes no page and no log entry. The rule is pinned by `scripts/update-topic-log-rule-test.sh`.
- Sibling commands: `/vault-cli:update-task`, `/vault-cli:complete-goal`, `/vault-cli:goal-status`, `/vault-cli:work-on-goal`
