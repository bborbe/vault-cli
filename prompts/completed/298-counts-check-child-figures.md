---
status: completed
summary: Extended goal/topic counts --check to compare child-task figures (total, completed, aborted, open) against disk, with different-population and historical-line exclusions, plus tests and docs.
execution_id: vault-cli-goal-topic-counts-exec-298-counts-check-child-figures
dark-factory-version: v0.201.3
created: "2026-12-09T22:48:42Z"
queued: "2026-12-09T22:48:42Z"
started: "2026-12-09T22:52:39Z"
completed: "2026-12-09T23:04:04Z"
---

# Make counts --check compare the child-row figures too

<summary>
- The check mode currently compares only the Success Criteria and closure tallies written in a Status Summary.
- The child-task figures — the ones that go stale fastest — are not compared at all.
- On a real goal page carrying `92 task rows — 75 terminal (66 completed, 9 aborted), 17 open`, the command derives 113 / 79 / 9 / 25 and still exits zero.
- The check must compare those child figures against disk and exit non-zero when they disagree.
- Status Summaries are long history logs, so only the current reading of a figure is compared — never a dated snapshot.
- Figures from a different population — checkbox tallies, task-list rows, "done / open" pairs — must never be compared.
</summary>

<objective>
Extend the Status Summary comparison in `vault-cli goal counts --check` and `topic counts --check` to cover the child-task figures (total, completed, aborted, open), so a stale child count no longer passes silently while a correct page is never flagged.
</objective>

<context>
Read `pkg/ops/counts.go` — `statusSummaryMismatches`, `lineMismatches`, `segmentLabel` and the `counts*Regex` block are the code this prompt extends. Today the parser splits a line into segments and compares only a `<n>/<m>` ratio whose segment also carries an `SC` or `DoD` label, so no child figure is ever compared.

Read `docs/goal-writing.md` § "Counts in the Status Summary" — the contract. Its table already lists child rows as a derived figure.

**Real shapes the vault writes.** These are measured, not idealized — the status words are usually wrapped in backticks, and one page carries a dated snapshot:

```
**92 task rows — 75 terminal (66 completed, 9 aborted), 17 open (12 in_progress, 4 next, 1 backlog)**
**64 member tasks — 41 `completed` · 23 `aborted` · 0 open**
78/79 member tasks terminal (71 `completed`, 7 `aborted`)
6 completed, 2 aborted, 10 in_progress
```

Strip backticks as well as `**` before matching — 39 corpus lines write `` N `completed` `` and 37 write `` N `aborted` ``, so a matcher that handles only `**` misses about 40% of them.

**Shapes that must NOT be compared** — they are a different population, and every one of them appears in the real corpus:

```
17/17 boxes, 0 open        (a single task's checkbox tally — 10 lines)
12 done / 3 open           (a done/open pair — 7 lines)
9 of 10 completed          (a fraction with a different denominator — 3 lines)
50 completed/aborted       (a terminal count, not completed)
9 completed goals          (goals, not child tasks)
2 aborted as moot          (a narrative use of "aborted")
76 rows · 60 ticked        (the # Tasks list)
5/5 tasks done             (a # Tasks-list ratio)
51 tracked tasks           (9 lines — a different population)
99 linked tasks            (3 lines — a different population)
```

**Historical lines must be skipped.** Status Summary sections are append-only logs: 87 corpus lines carry a figure *and* a historical marker, e.g. `**Snapshot 2026-11-16T16:35 (historical — superseded by the Progress line above; kept for provenance):** **73 terminal · 18 open**`. Those are intentionally frozen readings.
</context>

<requirements>
1. **Thread the child figures through the comparison.** `buildCountsResult` already computes them; pass `childTotal, childCompleted, childAborted, childOpen` into `statusSummaryMismatches` and `lineMismatches` (both signatures gain the four ints).

2. **Scan only a line that names the child population.** A line is eligible only when it contains `task rows`, `member tasks` or `member rows`. A line naming no child population is never scanned for a child figure. On an eligible line, strip `` ` `` and `**`, then recognize:
   - `<n> task rows` / `<n> member tasks` / `<n> member rows` → `ChildTotal` (in a `<n>/<m> …` form the denominator is the total)
   - `<n> completed` → `ChildCompleted`
   - `<n> aborted` → `ChildAborted`
   - `<n> open` → `ChildOpen`

3. **Never compare a figure from a different population**, even on an eligible line:
   - `<n> open` when the next word is `box`, `boxes`, `linked`, `rows` or `row`; or when the line reads `<n>/<m> boxes, <n> open`; or `<n> done / <n> open`.
   - `<n> completed` when preceded by `of ` (`9 of 10 completed`), followed by `/aborted` (`50 completed/aborted`), or followed by ` goals`.
   - `<n> aborted` when the next word is `as`, `rows`, `row`, `task`, `vehicle` or `vehicles`.
   - A bare `<n> rows` is never a child total — only `<n> task rows`, `<n> member tasks` and `<n> member rows` are.
   - A `<n>/<m> tasks` ratio stays uncompared (it carries no SC/DoD label, and the `# Tasks` list is not the child population).

4. **Skip a historical line.** A line carrying `historical`, `superseded`, `provenance`, `snapshot`, `as of <date>` or `refreshed <date>` records an earlier reading — never compare a figure on it. Emit at most one mismatch per `Field` per page, taken from the first non-historical line that carries it.

5. **Keep the existing behaviour.** The `SC <n>/<m>` and `DoD <n>/<m>` comparison, the `CountMismatch` shape, the exit semantics and the read-only contract are unchanged. `Field` names the figure: `child_total`, `child_completed`, `child_aborted`, `child_open`, `SC` or `DoD`.

6. **Update `docs/goal-writing.md` § "Counts in the Status Summary"** — state that the child figures are compared as well as the SC and closure tallies, and name which phrasings are recognized (`task rows`, `member tasks`, `member rows`) and which are not (`tracked tasks`, `linked tasks`, bare `rows`, `boxes`, `done / open`), so an author knows which form gets checked.

7. **Add a `CHANGELOG.md` bullet** under `## Unreleased`, prefixed `feat:`, ending with `Task: 6b0da83a-7426-49ae-89a5-7271cb48a3be`.

8. **Tests in `pkg/ops/counts_test.go`**, each asserting the exact number of mismatches plus the `Field`, `Written` and `Derived` of each:
   - a goal page reading `92 task rows — 75 terminal (66 completed, 9 aborted), 17 open` while disk derives different figures → one mismatch per disagreeing child figure;
   - a page whose child figures all agree → zero mismatches;
   - `0 open boxes` with a non-zero derived `ChildOpen` → **zero** mismatches;
   - `<n>/<m> boxes, 0 open` and `<n> done / <n> open` → **zero** mismatches;
   - `9 of 10 completed` and `50 completed/aborted` with differing derived figures → **zero** `child_completed` mismatches;
   - `9 completed goals` and `2 aborted as moot` → **zero** mismatches;
   - `<n> rows · <n> ticked` → zero mismatches;
   - a backticked line `41 `completed` · 23 `aborted`` → the figures **are** compared, not skipped;
   - a `Snapshot … (historical — superseded …)` line carrying stale figures → **zero** mismatches;
   - two lines carrying the same figure, one stale → exactly one mismatch for that `Field`;
   - a fixture whose Status Summary lines are copied verbatim from `24 Goals/attention-controller Is the Fleet's Single Source of Session State.md` (backticked status words, `12 done / 3 open`, `17/17 boxes, 0 open`) → zero child mismatches;
   - the existing `SC`/`DoD` cases still pass unchanged.

9. **Self-check before finishing.** Re-run `<verification>` and confirm it passes, then walk requirements 1–8 against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- The command stays read-only: no write call is added.
- Do NOT change the derived-figure arithmetic or the `--check` exit semantics.
- Do NOT add `tracked tasks`, `linked tasks` or bare `rows` as total shapes — they are a different population in this vault.
- Existing tests must still pass.
- Repo-relative paths only; the sole absolute path is the `/workspace` mount in `<verification>`.
</constraints>

<verification>
Run `ROOTDIR=/workspace make precommit` — must pass.
</verification>
