---
description: Request human review of a task (execution -> human_review)
argument-hint: "<task-name> [--non-interactive]"
allowed-tools: Bash(vault-cli task request-review:*)
---

<objective>
Move a task from phase execution to phase human_review using vault-cli when only the operator's verdict remains. Refuses when any `# Tasks` checkbox is still open or the task is not at phase execution.
</objective>

<process>
1. Parse arguments:
   - If contains `--non-interactive` (or deprecated `--tool`) → MODE=non_interactive, remove flag from args
   - Otherwise → MODE=interactive
   - Extract task name from remaining args

2. **MODE=interactive (default):**

   a. Run vault-cli:
      ```bash
      vault-cli task request-review "{task_name}"
      ```

   b. Report the result:
      - On success, print: `✅ Requested review of [[{task_name}]]: phase human_review`
      - On refusal, print the refusal message verbatim (open `# Tasks` boxes or wrong phase) and stop.

3. **MODE=non_interactive (--non-interactive flag):**

   a. Run vault-cli:
      ```bash
      vault-cli task request-review "{task_name}" --output json
      ```

   b. Return the JSON result from vault-cli
      STOP. Never ask questions.

4. vault-cli handles internally:
   - Refuses a task whose phase is not `execution` (phase unchanged)
   - Refuses a task with any open `# Tasks` checkbox (`- [ ]` or `- [/]`), phase unchanged
   - On pass, sets `phase: human_review` in one write
   - Open boxes in `# Success Criteria` or `# Definition of Done` do not block
</process>

<success_criteria>
- vault-cli task request-review invoked (NOT Edit tool for frontmatter)
- MODE=non_interactive: Returns JSON only
- MODE=interactive: Full report or the refusal message
</success_criteria>
