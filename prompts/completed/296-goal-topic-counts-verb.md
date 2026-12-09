---
status: completed
summary: Added read-only `goal counts` / `topic counts` operations and CLI verbs that derive child/section counts from disk and, with `--check`, report Status Summary figures that disagree with disk.
execution_id: vault-cli-goal-topic-counts-exec-296-goal-topic-counts-verb
dark-factory-version: v0.201.1
created: "2026-12-09T13:38:04Z"
queued: "2026-12-09T13:38:04Z"
started: "2026-12-09T13:40:19Z"
completed: "2026-12-09T16:56:06Z"
---

# Add read-only goal and topic counts verbs

<summary>
- A new read-only command reports how many child tasks a goal page or a topic page has, split into completed, aborted and open.
- The same command reports how many of the page's own Success Criteria boxes are ticked, and how many of its closure-section boxes are ticked.
- Every figure is computed from the task files and the page itself on disk, never read out of the page's prose.
- An optional check mode compares those derived figures against the counts already written in the page's Status Summary.
- When a written count disagrees with disk, the check names the page, the line, the figure written and the figure derived, and exits non-zero.
- The command writes nothing at all, so a second run is identical to the first.
- The Status Summary itself stays hand-written — this adds a checker, not a rewriter.
- Nothing about existing goal, topic or task behaviour changes.
</summary>

<objective>
Add `vault-cli goal counts <name>` and `vault-cli topic counts <name>` so that the counts a reader sees in a goal or topic page's `# Status Summary` can be checked against disk in one command instead of by hand. The command is read-only: it prints the derived figures and, with `--check`, reports every figure that disagrees with the page and exits non-zero.
</objective>

<context>
Read `CLAUDE.md` for project conventions (architecture: Interface → Constructor → Struct → Method; `pkg/ops/` returns structured results and never prints; the CLI layer owns all output formatting).

Read `docs/goal-writing.md` § "Counts in the Status Summary" — it is the spec for this prompt. Do not change it inside this prompt; it is committed on this branch. Read `docs/output-formatting.md` for the `--output json` convention, and `docs/development-patterns.md` § "Adding a New Command", § "Multi-Vault Pattern" and § "Output Format" for the layered command shape and the name-addressed-versus-vault-wide rule.

Read these for the patterns the new code follows:

- `pkg/ops/closure_gate.go` — `findSection(body, heading string) ([]string, bool)` and `sectionCheckboxItems(lines []string) ([]string, int)` already parse a named section and its checkboxes. Reuse both; do not write a second checkbox parser. The same file holds `normaliseGoalLink(link string) string`.
- `pkg/ops/goal_complete.go` — `taskLinkedToGoal(task *domain.Task, goalName string) bool` is the existing relation match. It normalises each `goals:` value through `normaliseGoalLink`, which strips `[[ ]]`, a `|alias`, a `#heading` and any `dir/` prefix. **Use this.**
- `pkg/ops/list.go` — `taskHasGoal` is an exact `g == goal` match. **Do NOT use it here**: the vault stores `goals:` and `topics:` values as wikilinks (`- '[[Goal Name]]'`), so an exact match counts almost nothing.
- `pkg/storage/storage.go` — `TaskStorage.ListTasksStrict(ctx, vaultPath)` returns every task and fails on an unreadable file (preferred over `ListTasks`, which silently skips).
- `pkg/ops/topic_complete.go` — `goalMembers` shows the goal/topic storage lookup and `storage.ErrNotFound` handling.
- `pkg/ops/frontmatter_entity.go` — `NewGoalShowOperation` / `NewTopicShowOperation` show the storage-to-operation constructor shape; `EntityShowResult` shows the snake_case JSON-tag convention.
- `pkg/cli/cli.go` — `createGoalCompleteCommand` / `createGoalDeferCommand` show bespoke flag wiring for a subcommand. `createEntityShowCommand` shows the **name-addressed read** body shape: `ops.NewVaultDispatcher().FirstSuccess` over the vaults, printing inside the callback so exactly one result is emitted. `createGoalCompleteCommand` is mutation-shaped (`runMutation`/`MutationResult`) and must not be used for the body; `createGenericLintCommand` is a **vault-wide** loop (lint every goal in every vault) and is the wrong shape for a name-addressed command.

The vault's task frontmatter carries the child links. `domain.TaskFrontmatter` has typed accessors `Goals()` and `Status()`; it has **no** `Topics()` or `Topic()` accessor, so read those with the embedded `GetStringSlice("topics")` and `GetString("topic")` helpers.
</context>

<requirements>
1. **New operation file `pkg/ops/counts.go`.** Declare:
   - `type CountsOperation interface { Execute(ctx context.Context, vaultPath, name string) (CountsResult, error) }`
   - `NewGoalCountsOperation(goalStorage storage.GoalStorage, taskStorage storage.TaskStorage) CountsOperation`
   - `NewTopicCountsOperation(topicStorage storage.TopicStorage, taskStorage storage.TaskStorage) CountsOperation`
   Follow the constructor/struct/method shape used by the neighbouring `pkg/ops` files, and wrap every error with `github.com/bborbe/errors` (`errors.Wrapf(ctx, err, …)`) — never `fmt.Errorf`. Propagate `storage.ErrNotFound` unchanged (wrapped), so the dispatcher can try the next vault.

2. **`CountsResult`** carries: `Name`, `FilePath`, `ChildTotal`, `ChildCompleted`, `ChildAborted`, `ChildOpen`, `SCTicked`, `SCTotal`, `DoDTicked`, `DoDTotal`, and `Mismatches []CountMismatch`, **every field carrying a snake_case JSON tag** (`json:"file_path"`, `json:"child_total"`, …) matching `EntityShowResult` in `pkg/ops/frontmatter_entity.go` and `MutationResult` in `pkg/ops/complete.go`. `CountMismatch` carries `Line` (the page's line text, string), `Written` (the figure as the page states it, e.g. `"3/4"`, string), `Derived` (the figure computed from disk, e.g. `"2/4"`, string) and `Field` (which quantity it is, string), also with JSON tags. Both figures are strings so a ratio's numerator and denominator are reported together; emit one mismatch entry per disagreeing figure.

3. **Child rows are resolved from frontmatter relations, never from the page's `# Tasks` list.**
   - Goal page: load all tasks with `TaskStorage.ListTasksStrict`, keep those for which `taskLinkedToGoal(task, name)` is true.
   - Topic page: keep tasks for which any of `task.Goals()`, `task.GetStringSlice("topics")` or `task.GetString("topic")` satisfies `normaliseGoalLink(value) == name`. There is no `taskLinkedToTopic`; apply `normaliseGoalLink` to each value before comparing.
   The page's `# Tasks` rows mix membership with context and must not be counted.

4. **Status buckets.** `ChildCompleted` = `status: completed`; `ChildAborted` = `status: aborted`; `ChildOpen` = every other status (including `next`, `todo`, `in_progress`, `hold`, `backlog`, and an empty status). `ChildTotal` is the sum of the three.

5. **SC and closure-section counting.** Read the page body with `findSection`, then `sectionCheckboxItems` on each section's lines: the total is the returned int, and ticked is `total - len(openItems)`.
   - `SCTicked` / `SCTotal` — the `Success Criteria` section, on both kinds.
   - `DoDTicked` / `DoDTotal` — the page's **closure section**, which differs by kind: a goal page carries `Definition of Done`; a topic page carries `Completion Gate` instead and has no `Definition of Done` at all. Count whichever the page actually carries, and leave the DoD pair at 0 when neither section exists.

6. **`--check` compares, it never writes.** `Execute` always computes `Mismatches` — the interface has no check parameter; the `--check` flag is CLI-only and decides whether the CLI prints the mismatch lines and exits non-zero. Parse the figures stated in the page's `# Status Summary` section and compare each against the derived value. The vault writes these figures in **both** orders, and the number-first form is at least as common as the prefix form, so recognize all of:
   - prefix: `SC <n>/<m>`, `DoD <n>/<m>`
   - number-first: `<n>/<m> SC`, `<n>/<m> success criteria`, `<n>/<m> DoD`, `<n>/<m> Definition of Done`
   - in any order, separated by `·`, `,`, `;` or a sentence-ending `.`, with the label optionally wrapped in `**`
   A figure the parser does not recognize is **not** compared — an unrecognized shape must never be reported as a mismatch. Report only genuine disagreements.
   Do **not** parse a `<n>/<m> tasks` figure: real pages write it from the `# Tasks` list, which requirement 3 forbids counting, so comparing it would report a false mismatch on a page that is not stale.

7. **CLI wiring.** Add `counts <name>` to the `goal` and `topic` command builders in `pkg/cli/cli.go`, each with a `--check` bool flag. Use `createGoalCompleteCommand`'s shape for the flag wiring only; the body is read-only and name-addressed, so resolve the name with `ops.NewVaultDispatcher().FirstSuccess` exactly as `createEntityShowCommand` does, printing inside the callback so exactly one vault's result is emitted. Do not use `runMutation`/`MutationResult`, and do not use `createGenericLintCommand`'s vault-wide loop — that would print once per configured vault and emit concatenated, invalid JSON. The operation returns data only; all printing happens in the CLI layer and must honour the existing `--output json` convention.

8. **Exit status.** With `--check`, when `Mismatches` is non-empty, print one line per mismatch naming the page, the line, the written figure and the derived figure, and return a non-zero exit. With no mismatch, exit zero. Without `--check`, exit zero when the page is found and print the derived figures; a name that no vault holds still exits non-zero. With `--output json`, emit the `CountsResult` (including `Mismatches`) as one JSON object and still exit non-zero on a mismatch — never mix plain mismatch lines into JSON stdout.

9. **Unit tests** in `pkg/ops/counts_test.go` (external `package ops_test`) using Ginkgo v2 / Gomega. Use mock storage (`mocks.TaskStorage`, `mocks.GoalStorage`, `mocks.TopicStorage`, as `pkg/ops/goal_topic_membership_test.go` does) for the count cases, and a real `os.MkdirTemp` vault with `storage.NewGoalStorage`/`storage.NewTaskStorage` (as `pkg/ops/goal_workon_test.go` does) for the byte-identical test — that assertion needs a file on disk, which mocks do not provide. **Use wikilink-form fixtures** (`goals:` → `- '[[Goal Name]]'`, `topics:` → `- '[[Topic Name]]'`) to match the vault's real storage form — a bare-name fixture would hide an exact-match bug. Cover both `NewGoalCountsOperation` and `NewTopicCountsOperation`:
   - a fixture goal page whose children are one `completed`, one `aborted` and one open task → `1/1/1` and `ChildTotal` 3; a child with an empty status counts as open;
   - a child whose `goals:` names a *different* goal is excluded from the count;
   - a topic page whose children link through `goals:`, `topics:` and the singular `topic:` are all counted, each as a wikilink;
   - a fixture page with one ticked and one unticked Success Criterion → `SCTicked` 1 of 2;
   - a goal page with one ticked and one unticked Definition of Done item → `DoDTicked` 1 of 2; a topic page with one ticked and one unticked `# Completion Gate` item → `DoDTicked` 1 of 2;
   - `--check` against a page whose Status Summary already carries the correct figures → zero mismatches;
   - a stale figure in a **number-first** shape → exactly one mismatch naming that figure; and a stale figure in the **prefix** shape (`SC <n>/<m>`) → exactly one mismatch;
   - a Status Summary carrying prose with no recognizable figure → zero mismatches (not a false positive);
   - running the operation twice leaves the page file byte-identical (assert on the file's content before and after);
   - marshal a `CountsResult` **with one populated `Mismatches` entry** and assert every key is snake_case, including the nested `CountMismatch` keys.

10. **CLI contract tests** in `integration/cli_test.go`, the file that already asserts exit codes and `--output json`: `goal counts "<name>" --check` exits non-zero and prints one line per mismatch on a stale fixture; exits zero on a correct fixture; and `goal counts "<name>" --output json` emits an object with snake_case keys. Add a multi-vault test: a config with two vaults where the goal lives in the second; assert exactly one output object and exit 0 — that proves the dispatcher is used rather than a per-vault loop. The `--check` exit code and the JSON shape are contracts the doc promises, and the `pkg/ops` unit tests do not cross the CLI boundary.

11. **Self-check before finishing.** Re-run `<verification>` and confirm it passes, then walk requirements 1–10 against the change one by one.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- The command is read-only: it must never write, create or modify a file. No `WriteGoal`, `WriteTopic`, or any storage write call in the new code path.
- Do NOT make the `# Status Summary` section machine-written. The section stays hand-written prose; this change only reads it.
- Do NOT count the page's `# Tasks` rows — only frontmatter relations.
- Do NOT use `taskHasGoal` — it is an exact match and the vault stores wikilinks.
- Do NOT change `docs/goal-writing.md` — it already carries the contract and is committed on this branch.
- Existing tests must still pass.
- Repo-relative paths only; the sole absolute path is the `/workspace` mount in `<verification>`.
</constraints>

<verification>
Run `ROOTDIR=/workspace make precommit` — must pass.
</verification>
