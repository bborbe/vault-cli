# Archive

Archiving moves finished task pages out of the live tasks folder into dated
folders under `<tasks_dir>/archive/`. The move is a pure rename: the filename
never changes and the page content is byte-identical to the live page. It exists
so the live task list stays short without deleting anything.

Archiving is **off by default**. No vault is switched on by the archive feature
itself: enabling it is an operator decision made per vault in the vault-cli
config, after the rollout precondition below is satisfied.

## Archive layout

An archived page lives at:

```text
<tasks_dir>/archive/YYYY/MM/DD/<name>.md
```

The `YYYY`, `MM` and `DD` folders are the UTC date of the page's finish instant,
not the local date. The filename `<name>.md` is unchanged from the live page and
the file's bytes are not rewritten by the move.

## Configuration

A vault entry in the vault-cli config may carry an optional `archive` block:

```yaml
vaults:
  personal:
    name: personal
    path: <your-vault-path>
    archive:
      enabled: false   # switch on only after the rollout precondition below
      after_days: 30
```

- An absent `archive` block, or `enabled: false`, means archiving is off and
  `archive cleanup` does nothing.
- When enabled, `after_days` must be at least `1`. Config loading fails with an
  error naming `after_days` when an enabled block sets a smaller value.
- `after_days` is the age threshold: a page becomes eligible only when its finish
  instant is strictly more than `after_days` days before now.

## Eligibility rules

A task page is a candidate for a move only when **all** of these hold in the same
fetched snapshot:

- **Status**: `status` is `completed` or `aborted`.
- **Age**: its finish instant is strictly more than `after_days` days before now.
  The finish instant is taken from `completed_date` when present and parseable
  (a date-only value uses that calendar date as written); otherwise it is the
  last commit date of the page, in UTC.
- **No live lock**: either `lock_id` is empty, or `lock_valid_until` is present,
  parseable, and more than 2 minutes in the past. A `lock_id` with a missing or
  unparseable `lock_valid_until` counts as a live lock.
- **Goals finished**: every goal declared in `goals:` is `completed` or
  `aborted` in the same fetched snapshot. A goal that cannot be resolved,
  is missing, or is unreadable blocks the move.
- **Not recurring**: `recurring:` is absent or empty.
- **Not named by an open page** (operator, 2026-12-24, card
  b137b7244bd18a5bd390f7de736d7c19): no open task, goal or topic names the
  page in its `blocked_by` or `goals` frontmatter. A referrer is open unless its
  status is `completed` or `aborted`; a finished referrer does not keep the
  page. Links are normalised for brackets, alias, heading, path prefix and
  `.md`; referrers are the live top-level tasks, the goals under `goals_dir`
  and the topics under `topics_dir`, read once per run. A page kept by this
  rule stays live and is reported as `kept <name>: <reason>`.
- **Not already archived**: pages already under `archive/` are never candidates.
- **No archive name collision**: a page whose archive destination already exists
  (same path, or any archived page with the same filename) is skipped and
  reported, so a move never overwrites an archived page.

## Batching and safety

`vault-cli archive cleanup` never writes to the operator's vault checkout. It
works in its own cache clone at
`$XDG_CACHE_HOME/vault-cli/archive/<vault-name>` (or
`<home>/.cache/vault-cli/archive/<vault-name>` when `XDG_CACHE_HOME` is unset). Uncommitted edits and unpushed
commits in the checkout are untouched; the checkout sees the moves after its
normal pull.

- Moves are committed in batches: default **200 pages per commit** and **1000
  pages per run**, with **5 push attempts per batch**. Each commit message
  begins with `archive: move`.
- Pushes are fast-forward only. The tool never merges and never force-pushes.
- After a rejected push it re-fetches and re-checks eligibility before retrying.
  Pages that still cannot be placed after the attempt limit are reported as
  skipped, and the run exits `1`.

## Command and flags

```text
vault-cli archive cleanup [--vault NAME] [--dry-run] [--output json] \
  [--max-pages-per-commit N] [--max-pages-per-run N] \
  [--max-fallback-pages-per-run N] [--max-attempts N]
```

- `--vault NAME` selects the vault (the config's `default_vault` when omitted).
- `--dry-run` prints the plan without writing, committing or pushing.
- `--output json` emits the structured result instead of plain text.
- `--max-pages-per-commit N` caps pages per commit (default 200).
- `--max-pages-per-run N` caps pages per run (default 1000).
- `--max-fallback-pages-per-run N` caps how many pages without `completed_date`
  one run resolves from the git history (default 60). Pages without
  `completed_date` need a history walk; the walk runs in chunks of 20 literal
  pathspecs and starts no new chunk after 25 minutes. The fallback pages not
  reached are counted in the log as `archive fallback deferred to a later run`
  and wait for a later run; the starting window rotates with the run time
  (moving forward by the cap every hour) so a page that stays live because it
  is too young or unresolvable does not hold the same slots every run.
- `--max-attempts N` caps push attempts per batch (default 5).

Plain output:

- A vault with archiving disabled prints `archive: disabled` and exits `0`.
- A dry run prints one line per planned move,
  `would move <name> -> archive/YYYY/MM/DD/<name>.md`, then one
  `kept <name>: <reason>` line per page kept live by an open-page reference,
  then `would move count=<n>`.
- A real run prints a summary line
  `moved=<n> pushes=<n> attempts=<n> elapsed=<s>s`, preceded by a `skipped ...`
  line for each page it could not place and a `kept ...` line for each page
  kept live by an open-page reference (kept pages do not make the run exit 1).

## Rollout precondition

Archiving must not be switched on for a vault until the vault-api archive-aware
index and every tool fix the compatibility check names are released and
**deployed before** switching the vault on. Turning archiving on against an
older vault-api or an unfixed tool can leave archived pages invisible or
unreadable.

## Agent-vault caution

The agent vault is switched on only after a measurement on a copy. That vault
gets a commit every 2 to 3 seconds while a push takes 5 to 10 seconds, so a
cleanup run there competes with a much faster writer. Measure the behaviour on a
copy first, then decide.

## Current state

No vault is switched on by this change. Switching a vault on is an operator
decision made per vault.
