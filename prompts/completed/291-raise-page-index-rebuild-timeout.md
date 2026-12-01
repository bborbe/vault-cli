---
status: completed
summary: Raised the page-index rebuild timeout from 2 to 10 minutes, updated its doc comment, corrected the staleness-bound doc, and added an Unreleased changelog bullet
execution_id: vault-cli-rebuild-timeout-exec-291-raise-page-index-rebuild-timeout
dark-factory-version: v0.198.17
created: "2026-11-20T21:32:00Z"
queued: "2026-12-01T18:28:40Z"
started: "2026-12-01T18:31:01Z"
completed: "2026-12-01T18:34:39Z"
---

# Raise the page-index rebuild timeout so a large vault's index can build

<summary>
- A vault with a very large task folder currently fails its page-index rebuild because the rebuild is capped at two minutes.
- The failure leaves the task index permanently stale, and the consuming service reports itself unready.
- The rebuild cap is raised to ten minutes, long enough for the large vault to finish.
- Small vaults are unaffected: a fast rebuild never approaches either cap.
- The architecture doc that states the current two-minute bound is updated to match.
- The two places that consume the cap keep using it unchanged. The documented worst-case staleness bound rises with the cap (from about 3 minutes to about 11 minutes); nothing else changes.
</summary>

<objective>
Make the page-index rebuild complete on a vault with ~31,000 files in one folder, without changing behaviour for small vaults. Measured 2026-12-01: `private-agent/tasks` holds **31,003** `.md` files and `private-personal/25 Tasks` holds **14,254** — both exceed the current two-minute cap, so both currently publish nothing.
</objective>

<context>
Read first, in this order:
- `pkg/index/index.go` — the `const rebuildTimeout` declaration and its doc comment (the line to change).
- `pkg/index/index_build.go` around line 201 and `pkg/index/index_file.go` around line 46 — the two `context.WithTimeout(context.WithoutCancel(ctx), rebuildTimeout)` call sites that consume it; they stay unchanged.
- `docs/page-index.md` § Staleness bounds — it states the current two-minute bound and must be corrected to match.
- `CLAUDE.md` — dark-factory workflow and the four-way version-alignment rule (the releaser owns version strings and tags).
- `CHANGELOG.md` — it has no `## Unreleased` section yet; add one.
</context>

<requirements>
1. Raise `const rebuildTimeout` from `2 * time.Minute` to `10 * time.Minute` and update its doc comment to explain the large-vault page snapshot.
2. Update `docs/page-index.md` § Staleness bounds: change the stated bound from two minutes to ten minutes, keeping the "rescan interval plus that timeout" sentence correct.
3. Create a `## Unreleased` section in `CHANGELOG.md` directly below the preamble block (the `All notable changes…` line and the three `* MAJOR / MINOR / PATCH` lines) and above the newest `## vX.Y.Z` section — currently `## v0.203.0`, but re-read the file and use whatever heading is on top when you execute. Add one bullet containing the words "rebuild timeout" describing the raised cap.
</requirements>

<constraints>
- Change only `const rebuildTimeout` and its doc comment in `pkg/index/index.go`; do NOT touch the two call sites (`index_build.go:201`, `index_file.go:46`).
- Do NOT make the timeout configurable — a higher constant is the whole change.
- Do NOT hand-bump the four version strings and do NOT create a tag — `autoRelease` owns them.
- Do NOT commit.
- No new test: the change is a value-only change to one constant (no code path, no boundary/validator/serialization), and no existing test asserts the old value (verified: no test in `pkg/index` references `rebuildTimeout`). If the `docs/dod.md` validation pass asks for a test of the changed behaviour, report this reasoning rather than adding a constant-equality test, which would prove nothing.
- `specs/in-progress/068-pkg-index-metadata-page-index.md` still states the two-minute bound; updating that in-progress spec is out of scope for this prompt.
</constraints>

<verification>
- `grep -n 'const rebuildTimeout' pkg/index/index.go` prints `const rebuildTimeout = 10 * time.Minute`
- `grep -c '(2 min)' docs/page-index.md` prints `0`
- `grep -c '10 min' docs/page-index.md` prints a non-zero count
- `grep -c 'rebuild timeout' CHANGELOG.md` prints a non-zero count
- `make precommit` passes
</verification>
