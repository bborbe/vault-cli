---
status: completed
summary: Switched goal/topic counts to ListTasksTolerant, carried skipped file names into CountsResult and CLI output, with docs, changelog, and tests updated
execution_id: vault-cli-goal-topic-counts-exec-297-counts-tolerant-listing
dark-factory-version: v0.201.1
created: "2026-12-09T17:53:39Z"
queued: "2026-12-09T17:53:39Z"
started: "2026-12-09T17:57:39Z"
completed: "2026-12-09T18:02:52Z"
---

# Make goal and topic counts survive an unreadable task file

<summary>
- The counts command currently aborts when any single task file in the vault cannot be read or parsed.
- One empty placeholder task file in the real vault is enough to make the command unusable.
- The command must instead count what it can read and name the files it could not.
- The skipped file names become part of the result, so they appear in both plain and JSON output.
- The output shape matches the weekly rollup, which already solved this exact problem.
- Nothing else about the counts command changes: it stays read-only and reports the same figures.
</summary>

<objective>
Make `vault-cli goal counts` and `vault-cli topic counts` tolerate unreadable task files by reading the tolerant task listing and reporting the skipped file names, so a single stray file cannot make the command unusable on a real vault.
</objective>

<context>
Read `pkg/ops/counts.go` — the file this prompt changes. Both `goalCountsOperation.Execute` and `topicCountsOperation.Execute` call `o.taskStorage.ListTasksStrict(ctx, vaultPath)`.

Read `pkg/storage/storage.go` — `TaskStorage.ListTasksTolerant(ctx, vaultPath) ([]*domain.Task, []string, error)` returns the readable tasks and the names of the files it skipped, and returns a walk error (missing or unreadable directory) rather than an empty set.

**This change has an in-repo precedent — follow it rather than inventing a shape.**
- `pkg/ops/rollup_weekly.go` — `RollupWeeklyResult.Skipped` is initialised to `[]string{}` and populated from `ListTasksTolerant`; read how it handles the three return values.
- `pkg/cli/rollup.go` — `writeRollupWeeklySkipped` renders the skip list as a single `skipped: a, b` line, omitted when nothing was skipped.
- `specs/completed/060-bug-rollup-aborts-on-frontmatterless-task-file.md` and `specs/completed/059-bug-bound-skip-warning-output.md` — the contract those two files implement: the listing never aborts on one bad file, the skips are named, and the JSON key renders as `[]` rather than `null` when empty.

Read `docs/goal-writing.md` § "Counts in the Status Summary" — the contract this command implements.

Why this matters: the vault holds a zero-byte task file that five pages link to, so it cannot simply be deleted. `ListTasksStrict` makes every counts invocation fail on it, which defeats the command's purpose.
</context>

<requirements>
1. **In `pkg/ops/counts.go`, replace both `ListTasksStrict` calls with `ListTasksTolerant`.** Handle the three return values as `pkg/ops/rollup_weekly.go` does: the readable tasks drive the counts, the `[]string` of skipped names is carried into the result, and a non-nil error is still wrapped with `errors.Wrap` and returned.

2. **Add `Skipped []string` to `CountsResult`** with the JSON tag `json:"skipped"`. Initialise it to an empty `[]string{}` when nothing was skipped, so JSON renders `"skipped":[]` rather than `null` — matching `RollupWeeklyResult` and spec 060's AC. Do not invent entries.

3. **Keep the read-only contract.** No write call is added. The command still never creates or modifies a file.

4. **Report the skips in the CLI** (`pkg/cli/cli.go`): in plain mode emit a single `skipped: a, b` line naming every skipped file, following `writeRollupWeeklySkipped` in `pkg/cli/rollup.go`, and omit the line entirely when nothing was skipped. In JSON mode the `skipped` field carries them and no extra plain line is printed. A skip must never change the exit code — only `--check` mismatches do.

5. **Update `docs/goal-writing.md` § "Counts in the Status Summary"** with one short paragraph: the counts are derived from the task files it can read, and any file it cannot read is named in the output rather than silently dropped.

6. **Add a `CHANGELOG.md` bullet** under `## Unreleased` (create the section directly below the preamble if it is absent), prefixed `fix:` and ending with `Task: 6b0da83a-7426-49ae-89a5-7271cb48a3be`.

7. **Update the existing tests in `pkg/ops/counts_test.go`.** Production no longer calls `ListTasksStrict`, so every existing `mockTasks.ListTasksStrictReturns(tasks, err)` stub must become `mockTasks.ListTasksTolerantReturns(tasks, nil, err)` — they are at roughly lines 74, 93, 112, 137, 153, 169, 183, 258, 278; match the call, not the line. Leaving them on the strict method makes the child-count and error-path cases fail, because the fake's unstubbed `ListTasksTolerant` returns zero values.

8. **Add two tests.**
   - A tolerant-listing case using the real `os.MkdirTemp` vault pattern already used for the byte-identical test: write one valid child task and one file whose content has no frontmatter; assert the counts still include the valid child and that `Skipped` names the bad file.
   - Extend the existing JSON-shape case so it marshals a `CountsResult` with a non-empty `Skipped` and asserts the key renders as `skipped`.

9. **Self-check before finishing.** Re-run `<verification>` and confirm it passes, then walk requirements 1–8 against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- The command stays read-only: no `WriteGoal`, `WriteTopic`, or any storage write call.
- Do NOT change the derived-figure arithmetic, the Status Summary parser, or the `--check` exit semantics.
- Do NOT delete or modify any file in the vault.
- Existing tests must still pass.
- Repo-relative paths only; the sole absolute path is the `/workspace` mount in `<verification>`.
</constraints>

<verification>
Run `ROOTDIR=/workspace make precommit` — must pass.
</verification>
