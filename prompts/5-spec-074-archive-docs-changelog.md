---
spec: ["074-archive-cleanup"]
status: draft
created: "2026-12-23T22:45:00Z"
---

# Document the archive layout, eligibility rules and rollout precondition

<summary>
- A new documentation page describes the archive folder layout, the move eligibility rules, the batched commit behaviour and the rollout precondition.
- The README and the command help both state that the vault-api index and the named tool fixes must be deployed before any vault switches archiving on.
- The documentation says the agent vault is switched on only after a measurement on a copy.
- The changelog records the archive feature under the existing unreleased section.
- No configuration or example in the repository turns archiving on.
</summary>

<objective>
Close the archive feature with accurate documentation: a dedicated archive page, README and command-help coverage of the rollout precondition, the archive layout and eligibility rules, and an unreleased changelog bullet, so operators know the layout, the safety rules and that no vault may switch archiving on before the vault-api and tool rollout.
</objective>

<context>
Read `CLAUDE.md` for project conventions and release/changelog rules, `docs/a2a-default-cluster.md` and `docs/baseline-file.md` for the docs-page style, and `README.md` around the command sections (the `### config` section and neighbouring command docs).

Read these files before editing:

- `docs/` directory — the docs pages are plain markdown documents; create `docs/archive.md`.
- `README.md` — command reference; add an `archive` section documenting `vault-cli archive cleanup`.
- `pkg/cli/archive.go` — the `archive cleanup` command's `Long` help created in prompt 1; add the precondition sentence and layout/eligibility summary.
- `pkg/config/config.go` — the `ArchiveConfig` struct and `Vault.Archive` field from prompt 1 (for accurate config documentation).
- `pkg/ops/archive_cleanup.go` — the operation options/defaults and eligibility implementation from prompts 1–2 (for accurate documentation of flags, defaults and rules).
- `CHANGELOG.md` — top of file: the existing `## Unreleased` section (do not create a second `## Unreleased` heading).
- `example/config.yaml` — the example config; it must NOT set archiving on.
- `/home/node/.claude/plugins/marketplaces/coding/docs/changelog-guide.md` — changelog bullet style and placement.
- `/home/node/.claude/plugins/marketplaces/coding/docs/documentation-guide.md` — documentation conventions.

`workflow: worktree` masks `.git` in the container, so every `make` call in `<verification>` needs `ROOTDIR=/workspace`; never run `git` in `<verification>`.
</context>

<requirements>
<!-- OPEN QUESTION: the spec AC grep names `config.yaml.example`, which does not exist in this repo; the example config is `example/config.yaml`. Verification below checks `example/config.yaml` instead. -->
<!-- OPEN QUESTION: the AC requires `! grep -rn 'enabled: true' ... docs/ README.md`, so the literal string `enabled: true` must NOT appear anywhere in docs/ or README.md — document the setting with a placeholder such as `enabled: <bool>` or prose instead. -->

1. **Create `docs/archive.md`** documenting the archive feature. It must cover:
   a. The archive layout `<tasks_dir>/archive/YYYY/MM/DD/<name>.md` (the exact substring `archive/YYYY/MM/DD` must appear; folder dates are UTC); the filename never changes and the page content is byte-identical to the live page.
   b. The config setting: a vault entry may carry an optional `archive` block with `enabled` and `after_days`; an absent block or `enabled: false` means off; enabling requires `after_days >= 1` or config loading fails naming `after_days`. Show the block with a placeholder or prose — do NOT write the literal string `enabled: true` anywhere in the file.
   c. The eligibility rules: status `completed` or `aborted`; finish instant strictly more than `after_days` before now (`completed_date` when present and parseable, date-only uses that calendar date as written, otherwise the last commit date of the page in UTC); no live lock (`lock_id` non-empty and `lock_valid_until` missing/unparseable or within 2 minutes of now); every declared goal in `goals:` is `completed` or `aborted` in the same fetched snapshot (a missing or unreadable goal blocks the move); `recurring:` absent or empty; pages already under `archive/` are never candidates.
   d. The batching and safety rules: `archive cleanup` works in its own cache clone (`$XDG_CACHE_HOME/vault-cli/archive/<vault-name>`, default `~/.cache/vault-cli/archive/<vault-name>`), never modifies the vault checkout (uncommitted edits and unpushed commits are untouched; the checkout sees moves after its normal pull), commits in batches (default 200 pages per commit, 1000 per run, 5 push attempts per batch) with `archive: move` messages, pushes fast-forward only, never merges or force-pushes, re-checks after a rejected push and reports skipped pages (run exits 1).
   e. The command and flags: `vault-cli archive cleanup [--vault NAME] [--dry-run] [--output json] [--max-pages-per-commit N] [--max-pages-per-run N] [--max-attempts N]`, the disabled output `archive: disabled`, the dry-run line `would move <name> -> archive/YYYY/MM/DD/<name>.md`, and the summary line `moved=<n> pushes=<n> attempts=<n> elapsed=<s>s`.
   f. The rollout precondition: archiving must not be switched on for a vault until the vault-api archive-aware index and every tool fix the compatibility check names are released and **deployed before** switching the vault on (the sentence must name both `vault-api` and `deployed before`).
   g. The agent-vault caution: the agent vault is switched on only after a measurement on a copy (the exact phrase `measurement on a copy` must appear); mention that the vault gets a commit every 2 to 3 seconds while a push takes 5 to 10 seconds.
   h. State that no vault is switched on by this change and switching a vault on is an operator decision per vault.

2. **Update `README.md`**:
   a. Add an `archive` command section (near the other command sections) documenting `vault-cli archive cleanup` with its flags, the disabled behaviour, the dry-run, the summary line and a pointer to `docs/archive.md`.
   b. Include a sentence stating the precondition: the vault-api archive-aware index and every tool fix the compatibility check names must be released and **deployed before** switching a vault on — the sentence must contain both `vault-api` and `deployed before`.
   c. Do not write the literal string `enabled: true` anywhere in `README.md`.

3. **Update the `archive cleanup` command help in `pkg/cli/archive.go`**:
   a. Add the precondition sentence naming both `vault-api` and `deployed before` switching a vault on to the `cleanup` command `Long` help.
   b. Ensure the help also states the archive layout `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`, the eligibility rules in brief, the flags/defaults, and references `docs/archive.md`.
   c. Do not write the literal string `enabled: true` in the help text.

4. **Update `CHANGELOG.md`**:
   a. Add exactly one bullet under the existing `## Unreleased` section (below its existing bullet, before `## v0.228.1` or whatever the first released heading is). Do NOT add a second `## Unreleased` heading — `grep -c '^## Unreleased$' CHANGELOG.md` must print `1`.
   b. The bullet uses the existing long-form style (`- feat: ...` or similar) and describes the per-vault archive setting, `vault-cli archive cleanup` (batched guarded commits in its own cache clone, dry run), `task list --archived`, archive-aware goal task link sync, `task check-name` and move-back on write, and the rollout precondition. Include the word `archive` so the section walker finds the unreleased section.

5. **Verify no config enables archiving**:
   - `example/config.yaml` must not contain an archive block with `enabled: true` (and no config or example in the repo may set it).
   - `docs/archive.md`, `README.md` and `example/config.yaml` must not contain the literal string `enabled: true`.

6. **Self-check before finishing**: re-run `<verification>` and confirm every check passes (the grep counts are at least 1 and the changelog section check prints `## Unreleased`); walk requirements 1–5 against the changed files.
</requirements>

<constraints>
- No config or example in this change enables archiving; no real vault is touched.
- The archive path shape documented is `<tasks_dir>/archive/YYYY/MM/DD/<name>.md`; the filename never changes; page content is never rewritten by the move.
- The rollout precondition is stated in README and the command help, naming both `vault-api` and `deployed before` switching a vault on; the agent vault is switched on only after a measurement on a copy.
- `CHANGELOG.md` carries a bullet under `## Unreleased`; do not bump plugin versions or create a release section — the auto-releaser owns version bumps and tags.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- Do NOT use `git` commands in `<verification>` — `.git` is masked under `workflow: worktree`.
</constraints>

<verification>
```bash
ROOTDIR=/workspace make precommit
! grep -rn 'enabled: true' example/config.yaml docs/ README.md
grep -c 'vault-api' README.md
grep -c 'deployed before' README.md
grep -c 'vault-api' pkg/cli/archive.go
grep -c 'deployed before' pkg/cli/archive.go
grep -c 'archive/YYYY/MM/DD' docs/archive.md
grep -c 'measurement on a copy' docs/archive.md
awk '/^## /{sec=$0} /archiv/{print sec}' CHANGELOG.md | grep -qx '## Unreleased'
grep -c '^## Unreleased$' CHANGELOG.md
```
</verification>
