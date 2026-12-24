---
description: Pre-close checklist — verify the session is safe to end (synced progress, committed work, no orphaned state)
allowed-tools:
  - Read
  - Glob
  - Grep
  - AskUserQuestion
  - Skill
  - SendMessage
  - Bash(vault-cli:*)
  - Bash(git status:*)
  - Bash(git log:*)
  - Bash(git rev-parse:*)
  - Bash(git worktree:*)
  - Bash(git ls-remote:*)
  - Bash(git branch:*)
  - Bash(jq:*)
  - Bash(ls:*)
  - Bash(jobs:*)
  - Bash(ps:*)
  - Bash(dark-factory status:*)
  - Bash(grep:*)
  - Bash(find:*)
  - Bash(lsof:*)
  - Bash(command -v:*)
  - Bash(python3:*)
---

End-of-session safety check. Verifies progress is documented, working trees are clean, and nothing important is still in flight. **Output is terse:** either `✅ Nothing to do — safe to close Claude :)` or a short numbered list of open items. Never prints a checklist table. Never asks yes/no.

**A clean verdict releases the worker's own slot.** On a clean verdict — mode 1 or mode 2 — the command runs `claude-wrapper self-exit` (Phase 9.5), which ends the process only when every condition is re-verified on disk: the task is terminal (`aborted`, or `completed` with `phase: done` and no open box) **or parked** (`in_progress` with a `defer_date` that parses to a future instant), no open attention **ask** is left for it (a card the session minted at its own `Stop` is a report, not an ask, and is ignored), and this session owns its own pane. A refusal prints one named line and the session stays alive. A session with outstanding items is never auto-closed.

This command **must stay inline** — it analyzes the parent conversation (touched files, completion signals, reflect + self-improve signals); a sub-agent cannot see the conversation.

Use before:

- Closing a long Claude Code session
- `/clear` or `/compact` when you want to keep history elsewhere
- Switching to a different project / context

## Runtime detection

```
VAULT_CONFIG     = `vault-cli config list --output json` (parsed once, cached for the session)
GH_AVAILABLE     = `command -v gh` exits 0
SEMSEARCH_MCP    = `mcp__semantic-search__search_related` present in session tools
DARK_FACTORY     = `command -v dark-factory` exits 0
TASK_LIST        = TaskList tool present in session
CLOSER_SWEEP     = a task-sweep skill/command is present in session (name ends in
                   `close-obsolete-tasks`); absent → Phase 4.6 names files only
```

If any integration is absent, skip its phase silently — never error. Folder paths come from `VAULT_CONFIG` per vault; never hardcode `24 Tasks/`, `23 Goals/`, etc.

## Workflow

Run each phase in order **silently** — collect findings in memory, do NOT report inline. Only the Phase 9 final output is shown to the user. If a phase passes, no output. If a phase finds something open, capture it for the final list.

### Phase 1: Detect session scope (silent)

Collect — do NOT print yet. The summary goes in Phase 9 output.

Find what the session actually touched:

- **Goals**: edits this session under any vault's `<vault.goals_dir>` (from `VAULT_CONFIG`). Resolve each to its title + obsidian:// link.
- **Tasks**: edits this session under any vault's `<vault.tasks_dir>` (from `VAULT_CONFIG`). Resolve each to its title + obsidian:// link.
- **Repos**: walk every file path edited this session, find the nearest ancestor with a `.git` dir, dedupe. Express as `~/...` relative path.
- **Background tasks**: any still-running shell tasks from this session.

**"Edits" includes CLI mutations, not just `Edit` / `Write` tool calls.** A `vault-cli task set` / `goal set` / `clear` writes frontmatter to a file under `tasks_dir` / `goals_dir` — that file is touched and belongs in these lists. Reading "edits this session" as "files I opened with an editor tool" is the natural reading, and it is wrong: it empties the list for whole command families.

The emptied list is not a cosmetic problem — it silently disarms Phase 4.5. `/plan-day` writes **only** via `vault-cli task set` (`flag`, `planned_date`, `due_date`, `priority`) and never opens a task file with `Edit`. So a session that planned the day and then closed reports zero touched tasks, the anchor-task gate never runs, and the verdict is clean no matter what was left `in_progress`.

Observed 2026-09-05: `/plan-day` mutated five tasks; three were still `in_progress` at close and none was flagged. The miss surfaced only by accident, when an unrelated revert re-touched one of them through a tool call. **A gate that scans an empty set reports the same "clean" as a gate that scanned everything** — the failure is indistinguishable from success at the point it matters.

If multiple vaults touched, group goals/tasks per vault. Cap each list at 5 (show "+N more" if longer).

**Goal-anchored session?** A session is goal-anchored when a touched goal is this session's goal anchor. Either signal qualifies:

1. **Session link (exact):** a touched goal's `claude_session_id` frontmatter matches THIS session's ID — the transcript dir name is canonical; fall back to the anchor task's `claude_session_id` only when the transcript name is unavailable:
   ```bash
   grep -m1 '^claude_session_id:' "<vault.path>/<goals_dir>/<goal>.md"
   ```
2. **Conversation signal (inline):** this conversation invoked `/vault-cli:work-on-goal "<goal>"` — the anchor event even when the goal ended up unconnected. `work-on-goal`'s assistant refuses to guess a `claude_session_id` when its title-match finds 0 matching sessions (headless runs, un-renamed sessions), so the goal often has no ID to match — but the session is unmistakably the goal's management session, and this command already analyzes the parent conversation for Phase 1. Observed 2026-09-06 e2e: a headless `work-on-goal` on [[Automatic Vault Optimization]] left the goal unconnected and session-close flagged it as outstanding — the exact close-offer-on-an-open-goal defect this mode exists to fix.

Either signal → `GOAL_ANCHORED=true`, anchor goal = that goal. Neither (or no goals touched) → task-anchored / unanchored; every goal rule below stays in the current flagging mode.

### Phase 2: Sync progress to vault (delegate to skill)

Invoke the skill. Literally this call, not an inlined equivalent:

```
Skill: vault-cli:sync-progress --nested
```

`--nested` is not optional: this close is already running, and without the flag a completion established inside `sync-progress` makes its Phase 6 panel instruct a second `/vault-cli:session-close` — restarting the close that invoked it.

If the skill aborts ("No vault context detected", "No completion or PR detected"), report that briefly and continue — not all sessions produce vault-tracked work.

**Do NOT skip this step, and do NOT reimplement it inline.** "Run the sync-progress logic yourself" is not a valid reading — observed 2026-08-10, where the agent hand-checked the daily note instead of invoking the skill, skipped writing the session's entry, and then reported the session clean. Phase 7 is the backstop for exactly this, but it only catches the omission if it is written as specified below. Even sessions that "just talked" can include decisions worth recording.

**Exception — the record already exists.** If this session's work is ALREADY represented under "What happened today", do NOT invoke the skill: a second run appends duplicate entries. Two routes get you there, and both count:

1. **`/vault-cli:sync-progress` already ran in THIS conversation** and no vault-tracked work happened since. This ordering is normal, not exotic — the Integration section below lists `sync-progress` as the mid-session checkpoint, so an operator running it and then closing is the expected path. Observed 2026-08-16.
2. **The entry was written during task execution.** Recurring operational tasks routinely carry a `Document findings in today's daily note` subtask, so the record lands as a task deliverable, before close. Observed 2026-08-29 on a Prometheus alert-triage task: the entry was written during execution, this clause did not recognise that route, and the operator had to invoke `/vault-cli:sync-progress` by hand — which then wrote nothing, because the record was already there.

**Decide from the file, not from memory of what ran.** Run Phase 7's representation check (defined there — do not restate its matching rules here, they will drift) and treat a match as the exception firing. That test is route-agnostic: it answers "is the record there", which is the thing that actually matters, whereas "did the skill run" is a proxy that misses route 2.

Either way, state the skip explicitly in the Phase 9 output ("Phase 2 satisfied by the earlier sync-progress run" / "Phase 2 satisfied — entry written during task execution") rather than passing over it silently, so Phase 7's representation check still has something to verify against.

### Phase 3: Check git state for each touched repo

For every repo the session touched (cwd + any other repos with edits in this conversation), run:

```bash
cd <repo> && git status --short
# Check upstream first — without this, `git log @{u}..` errors AND a fallback echo
# would be miscounted as an unpushed commit by any line-counting consumer.
cd <repo> && git rev-parse --abbrev-ref @{u} >/dev/null 2>&1 && git log --oneline @{u}.. || true
```

Interpret per repo:

- `git status --short` output → uncommitted changes (count + first few file paths)
- `git log @{u}..` output → unpushed commits; **empty output means either caught-up-with-remote OR no upstream configured** — both are silent-OK states
- Untracked files matching sensitive patterns (`.env`, `*.key`, `credentials.json`) → from `git status --short` (the `??` lines)

If any repo has uncommitted/unpushed work, ASK whether to commit/push before closing. Do NOT auto-commit — surface the choice.

**Exception: vaults with obsidian-git autocommit.** If the repo is a vault path (matches any `VAULT_CONFIG[].path`), pending edits are the steady state — obsidian-git handles them. Don't flag.

**Scope: files THIS session edited.** Phase 5 already applies this reasoning to processes —
*"a machine-wide `ps` scan cannot tell a sibling session's daemon from your own, and flagging
someone else's is a false positive that makes the verdict untrustworthy."* Files are the same
class and never got the same treatment. A repo this session merely `cd`'d into can hold a
sibling session's dirty tree or unpushed commits, and flagging those asks the operator to
adjudicate work that is not theirs to resolve.

Cross-check every dirty path and unpushed commit against the files this session actually
edited — from the conversation, not from `git status` alone:

- **Overlap** → report normally; it is this session's work.
- **No overlap** → report as `<repo>: N dirty file(s) / N unpushed commit(s) — NOT this
  session's, informational only`, and **never name it in the closer's `approve:` line**.
  A sibling's work is surfaced so the operator knows it exists, not so they resolve it here.

Observed 2026-09-05: `nuke` was flagged on **three consecutive** `session-close` runs for a
sibling session's `agent/` edits — which then became four unpushed commits (`release v0.34.4`,
a `github-update-go-watcher` pin bump) as that session progressed. The operator selected it as
an action item twice; both times the correct action was none, and the command had to decline
and re-ask instead of acting.

### Phase 3.5: Detect uncleaned feature worktrees

For each touched repo (from Phase 1), list worktrees:

```bash
cd <repo> && git worktree list
```

Filter to **non-durable worktrees** — paths whose final component does NOT match `master`, `main`, `dev`, `prod` (these are the deployment-locked worktrees and stay forever).

**Check for a detached HEAD first — the branch-based tests below cannot classify one.**

```bash
cd <worktree> && git symbolic-ref -q HEAD >/dev/null || echo "DETACHED"
```

A detached worktree comes from the build-at-a-pin pattern (`git worktree add /tmp/<svc>-<tag> <tag>`, then `VERSION=<tag> make build upload`) that operational runbooks prescribe for rebuilding a component at its deployed pin without moving that pin. One fleet rebuild can create a dozen.

Every test below silently no-ops on it, and all three negatives read as "leave it alone":

| Test | On a detached HEAD |
|---|---|
| `ls-remote --heads origin "$(git branch --show-current)"` | branch name is **empty** → matches nothing → non-zero |
| (a) `rev-list --count $(merge-base HEAD origin/master)..HEAD` | **0** — a release tag is an ancestor of master |
| (b) merge-commit name match | compares against an **empty** branch name → never fires |

Treat a detached worktree as **orphaned outright** — flag it, and skip (a)/(b) entirely. It has no branch and therefore no unpushed work: its commits are by construction already reachable from the tag it was created at, so removing it cannot lose anything. Observed 2026-09-13: a fleet rebuild left **15** such worktrees across 11 repos; by the branch rules alone every one read as "leave it alone" and would have been stranded.

```
N. Orphan worktree (detached at <tag>): <path> — `cd <parent> && git worktree remove --force <path>`
```

For each non-durable worktree **that is on a branch**, check if its branch still exists on the remote:

```bash
cd <worktree> && git ls-remote --exit-code --heads origin "$(git branch --show-current)" >/dev/null 2>&1
```

- Exit-code **zero** → the branch is still on the remote. ⚠️ **That is not evidence of work in flight** — a merged branch that was never deleted is still on the remote, so this arm alone reads a **merged** worktree as a live one. Run test **(b)** from the block below; it is the only test that answers *was this merged*:
  - **(b) positive** → merged into master and merely undeleted → **orphaned**; flag it. Observed 2026-09-27: `claude-supervisor-board-release` read "work in flight, leave alone" for hours after its PR merged, and became flaggable only once the branch was deleted.
  - **(b) negative** → leave alone (a parked session, or work never merged). Test (a) is deliberately *not* consulted here: it reads **0** both for a merged branch and for a freshly-created one, so it cannot separate them.
- Exit-code **non-zero** → the branch is absent from the remote, which has two very different causes. **Split them before flagging** — a fresh worktree reads identically to a cleaned-up one. Run **both** tests; either one positive means orphaned:

  ```bash
  # (a) commits this branch holds that master does not
  cd <worktree> && git rev-list --count "$(git merge-base HEAD origin/master)"..HEAD
  # (b) did master absorb this branch tip via a merge commit? Matched on the
  #     merge's SECOND PARENT, never on its subject line. Read every parent in
  #     ONE pass: `%P` lists them all, so this is one git process + one awk. A
  #     per-commit `git rev-parse "$m^2"` spawns a process per merge commit and
  #     did not finish in 120s on a repo with thousands of them.
  cd <worktree> && git log --merges --format='%H %P' origin/master | awk '{print $3}' | grep -qx "$(git rev-parse HEAD)"
  ```

  - **Either test positive** → the branch was merged — typically deleted by `gh pr merge --delete-branch`, but **deletion is not required**, which is why the zero-exit arm above consults (b) too. The worktree is **orphaned** — kept work is committed and merged; the worktree itself is now garbage.
  - **Both negative** → the worktree was **just created** and its branch was never pushed. Nothing was ever merged, so nothing was cleaned up; it cannot be an orphan. **Leave it alone.** Observed 2026-09-11: `feature/status-toggle-icons` and `feature/status-toggle-lines` both read "remote gone" while both had 0 commits beyond master — one of them a sibling session's worktree created minutes earlier. Flagging it would have named live work for removal.

  **Test (b) is not optional — the commit count alone is not a merge detector.** These repos merge with merge commits only (`allow_squash_merge=false`, `allow_rebase_merge=false`), so a merged branch's tip stays an *ancestor* of master: `git merge-base HEAD origin/master` returns HEAD itself and (a) reads **0**. Judging on (a) alone therefore classifies every merged worktree as freshly created and silently disables this check. Observed 2026-09-11: all ten orphaned worktrees in `vault-cli` computed 0 commits beyond base, and none would have been flagged. The count still earns its place — it is the only signal for a squash- or rebase-merged branch, whose commits never reach master. ⚠️ **Match on the merge's second parent, never on its subject line.** The subject is forge-specific, and a subject match fails in the dangerous direction: it reports a **merged** branch as freshly created, so the worktree is left alone. Observed 2026-10-01: an `sm-isac` worktree whose tip `b465911e09` was an ancestor of `origin/master` behind `c32e8646c7 Pull request #38909: …` (Bitbucket) — the old awk required `$1=="Merge" && $2=="pull" && $3=="request"` and read 0. Forgejo's `Merge pull request '…' (#65) from feat/… into main` fails it too, for a second reason: `$NF` is the *target* branch (`main`), not the source. `git merge-base --is-ancestor` is not a substitute either — it is equally true for a branch freshly cut from master's tip.

Cross-check against other still-active Claude sessions: a worktree from a sibling session (different cwd, different conversation) may be active — don't flag those. Use a conservative test: if any process under the worktree path is running (`lsof +D <worktree>` shows hits, or any `cwd` in `/proc` or via `ps -o pid,cwd` matches), assume it's actively used.

**Exclude your own process tree before believing a hit.** A sweep that has `cd`'d into a worktree makes that worktree look occupied *to itself* — the harness shell sits there with its `cwd` inside, and `lsof +D` reports it. Observed 2026-09-21 on `tts-mcp`: two orphaned worktrees each showed a live `zsh` inside them, and both were the checking session's own shell, left by a `cd` one command earlier. Compare each hit's pid against `$$` and its parent chain, then re-check with `ps -p <pid> -o pid=,etime=,command=` — a pid that has already exited (`(gone)`) proves the hit was transient. Unfiltered, this guard silently disables itself on exactly the worktrees the sweep just visited, which are the ones it is closest to judging.

**The session's own cwd is never a mode-3 blocker.** A worktree whose path is this session's working directory is by definition in use, and it cannot be removed while the session lives — so listing it as outstanding creates a blocker no run can clear, and every repeat run reports the identical verdict. Report it under a post-close heading and keep it out of the mode-3 list. Observed 2026-10-12 on `lib-mdm-fix-lint`: genuinely orphaned (branch merged as `e8db2f8d`, deleted from the remote, 0 commits beyond master), yet two consecutive runs emitted the same `🔵 READY` naming only it. The own-process exclusion above is what makes this reachable — it is right for judging *other* worktrees, and it is exactly what leaves the session's own one flagged.

**Decide first, list second.** A flagged worktree is either removed now or surfaced as outstanding — **never both**. Evaluate the three removal conditions below before writing any Phase 9 line.

**Remove it yourself, without an `approve:` line, when all three hold:**

1. **This session created it and has finished with it** — a worktree the session made for its own task, whose work is now merged. ⚠️ Never the session's own cwd: a worktree whose path is this session's working directory cannot be removed while the session lives (see above), so it is never a candidate.
2. **Its branch is merged, by the test that flagged it.** Either arm counts — test (b)'s merge-second-parent match, or test (a)'s commit count for a squash- or rebase-merged branch. Do **not** re-derive this from a forge-specific check: `gh pr view --json state` reads GitHub only, and the detector above is deliberately forge-agnostic (commit `858e9cc`). A detached worktree satisfies this by construction — it has no branch, and its commits are reachable from the tag it was created at.
3. **Its working tree is clean** — `git status` reports no modified, staged or untracked files.

Removal loses nothing and is reversible: the branch's commits are merged and reachable from `origin/master`, and `git worktree add` recreates the checkout. Run `git worktree remove <path>` yourself, then report the removal in the close summary instead of listing it as outstanding.

**Only when any of these hold, surface it in Phase 9 as outstanding — keeping the `approve:` line:**

- **Uncommitted work.** `git status` in the worktree is not clean, or it holds commits not reachable from `origin/master`. The user may have local changes they want to inspect first; that is the whole reason removal was never automatic here, and it still governs this case.
- **Another session's worktree.** This session did not create it, or a live process still has it as its cwd. A sibling session's worktree is not this session's to remove.
- **The merge test is inconclusive.** If you cannot show the branch merged by the file's own test, treat it as unmerged and surface it.

The Phase 9 line, for a worktree you did **not** remove:

```
N. Orphan worktree: ~/code/<name> (branch <feat>, deleted from remote) — `git worktree remove ~/code/<name>`
```

⚠️ **The ordering above is the fix, not a style choice.** Observed 2026-10-18 on `claude-supervisor-receipt`: a session created the worktree itself, merged its branch 36 minutes earlier (`ed056aae`), read `merged, clean` in its own session-close output — and still emitted `approve: git worktree remove`, because the unconditional *"Surface in Phase 9 as outstanding"* instruction stood **above** the removal conditions and was executed first. A rule that permits removal while instructing the listing first produces the ask anyway.

### Phase 4: Check active task list (TaskCreate)

If `TASK_LIST` is available, list tasks with status `in_progress`. Each one represents work the session started but didn't finish.

Report: "X tasks still in_progress: …". Ask whether to mark complete, defer, or leave for next session.

### Phase 4.5: Check session anchor task is complete

The one-task-per-session contract: each Claude session anchors on a single vault task; closing the session is the routine bookend between two task sessions. If that anchor task is still `in_progress`, closing now means abandoning it mid-flight — exactly the failure mode `/vault-cli:complete-task` and `/vault-cli:sync-progress` closer panels are designed to prevent.

**Scope this check to TOUCHED tasks only** (Phase 1's `Tasks` list). Vault tasks not touched in this session belong to OTHER sessions (running in sibling tabs OR queued for the orchestrator to pick up next) — they are NOT this session's responsibility and MUST NOT be flagged here.

**A follow-up task this session CREATED is not an anchor — exclude it.** "Touched" is implemented as "edited a file under `tasks_dir`", and creating a file counts as editing it. But a task spun out mid-session is queued work for a *future* session, and the vault convention defaults new tasks to `in_progress` — so every session that files a follow-up trips this gate. That is a whole legitimate category, and the only lever available at close is a status flip, which silences the gate without changing anything real. `sync-progress.md` Phase 4a already draws this line: *"Follow-up items filed AS SEPARATE specs/tasks/ideas do NOT count as blockers — they explicitly off-scope themselves."*

A touched task is **excluded** from this gate when BOTH hold:

1. its file was created during this session (it did not exist when the session began), AND
2. its `claude_session_id` does not name this session — i.e. `work-on-task` never anchored on it.

Determine (1) from this conversation first — you created the file, so you know. When that is unclear (resumed session, post-compaction), fall back to git, since the vault is a repo:

```bash
cd <vault.path> && git log --diff-filter=A --format=%H -1 -- "<tasks_dir>/<task>.md"
```

Empty output means the file is untracked — created and not yet autocommitted, i.e. new. A commit hash predating this session means pre-existing → the exclusion does NOT apply, and the gate runs normally. **When you cannot establish (1) either way, treat the task as pre-existing and let it flag** — a false flag costs the operator one glance, a false exclusion silently drops the anchor gate this phase exists to enforce.

Everything else touched and `in_progress` still hard-flags. Condition 2 is load-bearing: a session that creates a task *and then works it* has made it the anchor, and abandoning that is exactly what this phase exists to catch.

Observed 2026-09-02: a session completed its anchor, filed two follow-up tasks, and close flagged both — the operator reported it as near-daily (*"You do it every day nearly"*), and the proposed resolution was to flip both to `next` purely to clear the flag. The originating task [[Make Session-Close Refuse to Close While the Anchor Task Is In_progress]] weighed *mine vs sibling-session* and never considered *created-this-session*; this is that unconsidered third category, not a reversal of its Out of Scope.

**A task the fleet owns is not an anchor either — exclude it.** "Touched" also covers a `vault-cli task set` that parked, re-drove, or otherwise nudged a *bot-created* queue task: an `Analyze Sentry issue …` alert, a healthcheck probe, any file carrying a producer's `task_type` with **no `claude_session_id` naming this session** and not created here. The session used it as an operational lever — park it to stop a dispatch loop, re-drive it to run a probe — and it is not the session's work. Resolving it at close asks the operator to adjudicate the fleet's queue, and the only lever is the same status flip that changes nothing real. Observed 2026-09-14: closing a session that had parked two `sentry-fix` probes forced the operator to resolve both before the verdict could go clean, while the session's own anchor was already `completed`. The same scope test as above applies — if the `claude_session_id` names this session, or the file was created here, it is an anchor and the gate runs normally.

**A task this session only mirror-promoted is not an anchor either — exclude it.** A sync that mirrors Jira state onto the vault — `/jira-sprint-sync` is the one that ships here — writes `status` / `phase` / `assignee` to bring an in-sprint task onto the board, which makes the file "touched" although the session never worked it. The same scope test decides it: if the `claude_session_id` names this session, or the session actually worked the task, it is an anchor and the gate runs normally. Otherwise the write was a mirror, not a claim, and flagging it asks the operator to resolve work no one in this session started. Observed 2026-10-02: a session ran the daily alert check and then `/jira-sprint-sync`, which promoted a `next` row to `in_progress`; close hard-flagged that row **twice**, forcing a `🔵 READY` and an `approve:` line where the session was otherwise clean — and the only honest resolution available was "leave it open", which keeps mode 3, so a sync-and-close session could never reach `⚪ DONE`.

**A task another live session holds is not an anchor either — exclude it.** "Touched" also covers an append to a row this session does not own: a released session recording its findings, a manager proposing an edit, a `vault-cli task set` on a peer's row. The scope test is the same shape as the two paragraphs above: if the `claude_session_id` names this session, or the session actually worked the task, it is an anchor and the gate runs normally. Otherwise the row belongs to whoever holds it, and flagging it asks the operator to resolve a row another live session is actively working — often through an `approve:` line whose only honest answer they have already given. Observed 2026-10-14: a session released from its row when the goal manager restamped `claude_session_id` to a peer appended one `# Progress` entry and was hard-flagged as its own anchor.

For each touched task `T`, capture status AND error state:

```bash
STATUS_OUT="$(vault-cli task get "$T" status --output json 2>&1)"
STATUS_EXIT=$?
```

Interpret:

- `STATUS_EXIT == 0` and parsed `value` field:
  - `status: completed` → ✅ silent OK
  - `status: in_progress` → ⚠ **HARD flag** — the session anchored on this task but never completed it. This is a blocker on the clean verdict, not a soft warning: it forces Phase 9 into mode 3 (outstanding) and must be the item named in the closer's `approve:` line. There is no "no action needed" / "correct, standing trigger" / "deliberate" annotation that downgrades an `in_progress` anchor task to clean — a task that is designed never to complete still blocks the clean close until the operator explicitly resolves it (complete / hold / abort, defer it to a future instant, or explicitly choose to leave it open). Note the difference: choosing to leave it open is a *resolution the operator makes*, stated in the output — it keeps the mode-3 verdict rather than clearing it, which is precisely what an "annotation" would wrongly do. Observed 2026-08-30: a standing-trigger anchor task stayed `in_progress` by design, session-close flagged it as outstanding but named a worktree-cleanup item as the `approve:` item instead, and the session closed `⚪ DONE` with the anchor unfinished. The task is the gate; no other item stands in for it. **Three cases clear the flag before it is raised:** the created-this-session exclusion above (check it first), **a deliberately stopped task** — `stopped: true` whose `stop_date` is newer than the task's `flag_set_at` (read with `vault-cli task get "<title>" stopped`, `… stop_date`, `… flag_set_at`), which is a recorded operator retirement rather than an abandoned anchor: it reaches a clean verdict and the closer carries it in one clause (`later (on <task> stand-down)`) instead of offering to resolve it. The test is **ordering, never presence** — a stop **older** than the flag keeps the HARD flag, because the operator re-flagged the row after stopping it; and a missing or unparseable stamp is fail-closed and keeps it too. Measured 2026-11-24 on `Classify the Heat-Pump Penetration Seal`: flag cleared 17:10, stopped 18:05:33, deliberately re-flagged 19:36:58 — a presence-only test would have ignored the operator's newest mark on exactly that row. And **a parked task** — `in_progress` carrying a `defer_date` that parses to a **future instant**, where the session has nothing left to do this turn and a re-check time is recorded, so it reaches a clean verdict instead of mode 3; freeing the slot is the whole purpose of parking. A past, date-only, offset-less or unparseable `defer_date` is **not** a park and keeps the HARD flag: a stale row must not free its slot. **A park is not complete until a watch names the session — on a host that has the park mechanism, the session must run `park-event.py register` before parking.** The park-due step reads registered watches only and never looks at `defer_date`, so a `defer_date` with no watch is a session nothing wakes. The exit guard that would refuse such a park (spec 067, PR #378) is **not on master yet** — until it ships, the exit is accepted silently, and this instruction is the only thing standing between a park and a session nothing resumes. On the Phase 9 carve-out path the 🟡 WAITING panel's `⏰ Ends:` would likewise name a mechanism nothing registered. Resolve the producer and register before leaving the session parked — `PARK_EVENT="$(ls -d "${CLAUDE_CONFIG_DIR:-$HOME/.claude}"/plugins/cache/claude-supervisor/supervisor/*/ | sort -V | tail -1)scripts/park-event.py"` (honour `CLAUDE_CONFIG_DIR`: a verify or fleet session runs under it, and a root resolved from `$HOME` alone would find no producer and wrongly conclude the mechanism is absent), then `python3 "$PARK_EVENT" register --task "<task>" --event "<what is being waited on, in words>" --recheck "<the same defer_date>"` (`--session` defaults to `$CLAUDE_CODE_SESSION_ID`; `--task` writes the task's `park_event` frontmatter) — and confirm with `python3 "$PARK_EVENT" list | grep "<the event text you passed>"` (the watch slug is derived from `--event`, not from the task name, so grepping the task name finds nothing). On a host where the mechanism is not installed — no `park-event.py` under the resolved plugin cache — this step does not apply, the same host class the exit guard fails open on.
  - created this session AND not anchored (see the exclusion above) → ✅ silent OK (follow-up filed for a later session, never this session's anchor)
  - `status: hold` / `status: aborted` → ✅ silent OK (deliberate non-completion, owner already decided)
  - `status: next` / `status: backlog` → ✅ silent OK (touched as a side-reference, not as an active anchor)
- `STATUS_EXIT != 0` OR JSON parse failure → ⚠ surface as outstanding (do NOT silently skip — a failed check means the anchor-task gate is unverified, which is exactly the failure mode this phase guards against)

For each `in_progress` task that was **not** excluded above, surface in Phase 9 as outstanding:

```
N. Task [[<title>]] still in_progress — `/vault-cli:complete-task "<title>"` to finish, `/vault-cli:defer-task "<title>" <date>` to push out, set status hold/aborted if abandoning, or **leave it open and say so plainly**
```

**"Leave it open" is a real resolution, and often the only correct one.** A task gated on a scheduled event — a soak window, a deferred re-measure, a dated follow-up — is neither finished nor abandoned, and forcing a status flip to clear the flag records something false. Two of the three other options are actively wrong for it:

- `hold` is for blocks with **no** resume date. Setting it on a task that resumes on a known date misstates the reason it is not moving.
- `defer` may be the operator's choice, but this command must not propose it — it is banned as a suggestion.

So the flag stays (Phase 4.5 is still a hard block, and mode 3 still applies), the `approve:` line offers leaving it open, and the reason is stated in the output. What is forbidden is closing **silently** with an unresolved anchor, not closing with an anchor that is deliberately still open.

Observed 2026-09-06: an anchor task was gated on a 48h verification window with a watcher already armed. The template offered only complete / defer / hold, so `hold` was proposed — contradicting the vault's own status semantics (*"never set `hold` for a task with a scheduled `defer_date`… reserve `hold` only for blocks with no scheduled resume date"*). The operator caught it with one word: *"why … hold?"*

**Within one session, a resolution already given is not re-asked.** Before flagging a task, scan this conversation for an explicit resolution the operator already stated for it — "leave it open", a complete/hold/abort decision, or a `pick`/`approve:` reply naming it. If one exists, do NOT re-surface the task as an outstanding item and do NOT re-emit its `approve:` line; carry it forward in one clause instead (`[[<task>]] still in_progress — left open by your earlier decision, unchanged`), placed in the **Session summary** block — never in the numbered outstanding list, which would re-surface it. With the item suppressed, the run takes the clean verdict **when no other outstanding item remains** — a dirty repo, an orphan worktree, or a Phase 8 signal still forces mode 3; the carry-forward clause is what keeps the still-open anchor visible. Re-flag it only if its `status` or its `# Tasks` set changed since. ⚠️ **The hard flag on the FIRST run is unchanged** — this governs the repeat only; the flag exists to make an unresolved anchor visible once, not to demand the same answer on every invocation.

For each task whose status lookup FAILED, surface in Phase 9 as outstanding:

```
N. Anchor-task check unverified for [[<title>]] — `vault-cli task get` failed (exit <code>, stderr: <first-line>). Investigate before close: `vault-cli task get "<title>" status` or open the file directly. Closing now skips the in_progress safety gate for this task.
```

Do not collapse failures into a generic warning — each unverified task is its own outstanding line so the user sees scope explicitly.

**Do NOT** check `[/]` items on the daily note here. Those represent the day's overall queue; items not touched by this session belong to other sessions and the orchestrator. Flagging them would force the user to clear unrelated work before closing — exactly the rule one-task-per-session is meant to avoid.

**MIT exception:** if today's daily-note "Most important task" checkbox `- [ ] [[Task]]` references a task that IS in this session's touched list AND that task is still `in_progress`, the warning above already covers it — no extra rule needed. If the MIT was not touched, it's a separate session's concern.

**Goals get the same check.** Phase 1 already detects touched goals, but until 2026-08-10 nothing verified their status — a goal left `in_progress` with every subtask done sailed through close unflagged, while the equivalent task was caught. Run the identical check against Phase 1's `Goals` list:

```bash
STATUS_OUT="$(vault-cli goal get "$G" status --output json 2>&1)"
STATUS_EXIT=$?
```

Interpretation is identical to the task branch above — `completed` / `hold` / `aborted` / `next` / `backlog` are silent OK, `in_progress` flags, a non-zero exit or parse failure surfaces as its own outstanding line rather than being skipped. Same scoping rule too: **touched goals only**. A goal this session never edited belongs to another session.

For each `in_progress` goal — except the anchor goal of a goal-anchored session (Phase 1's `GOAL_ANCHORED`), which the goal-anchored exemption below covers — first resolve its manager, then decide **whether a decision is owed**. Those are two separate questions, and the split is what this phase is for.

**Run the resolver — never compose these lines by hand.** Pass it every goal this session touched (Phase 1's `Goals` list). It reads each goal's `status`, counts SC, resolves the manager (goal page first, then a topic page whose `## Goals` section lists the goal), probes that id with `session-liveness.py --check`, and prints exactly one line per in-scope goal — the `goal …` report-only form for a goal with an open task, and `closable goal …` for a drained one:

```bash
VAULT_CLI_SCRIPTS="$(ls -d ~/.claude/plugins/cache/vault-cli/vault-cli/*/scripts 2>/dev/null | sort -V | tail -1)"
bash "$VAULT_CLI_SCRIPTS/session-close-goals.sh" "<vault-root>" --goal "<title>" --goal "<title>"
```

Copy its stdout into the closer **verbatim**. An empty stdout means no goal is in scope and Phase 4.5 owes no line — express that by omission, never by inventing a line.

⚠️ **A close whose summary block lacks a line the resolver printed is invalid**, even when every other check passes. Re-print the closer with the line before finishing. That rule is the whole point of the script: a line the session must *compose* is droppable, and one it must *reproduce* is checkable. Measured 2026-10-20 — session `44db8e09` ran this phase's lookup itself, received `status=in_progress` for a touched goal, and printed a closer containing no goal line at all; neither the report-only line nor the old outstanding item appeared.

Only exit 0 `LIVE` counts as a live manager; exit 1 `ABSENT`, 2 `UNKNOWN`, 3 `AMBIGUOUS`, 4 `MALFORMED`, and no id anywhere all read as **no live manager** — the resolver applies exactly that rule, so an indeterminate id never prints as a manager.

⚠️ **This is deliberately narrower than that section's task-level chain**, which ends at the Fleet Manager. That chain answers *who owns this task*; this one answers *who can be told a goal is closable*. A worker messages only a manager it can prove is live, and never escalates to the Fleet Manager on its own — so "no live manager" is a real answer here, not a fall-through.

**A goal with ≥1 open task — report only, never ask.** Goals span 1–4 weeks and sessions do not, so an open goal is the ordinary steady state, and its status is the managing session's own write (`claude-supervisor` `commands/manager-loop.md` § Manager contract: `status` / `phase` stay the manager's own). A task-anchored session that finished its anchor owes no decision here, so emit **one information line and nothing else** — no outstanding item, no `approve:` / `pick` / `you run:` / `review:` line, no `AskUserQuestion` naming the goal:

```
goal <title>: in_progress, <n>/<m> SC — managed by <manager>
goal <title>: in_progress, <n>/<m> SC — no live manager
```

`<n>/<m>` is ticked SC over total SC, read from the goal page's `# Success Criteria`. Emit exactly one of the two forms — never both, and never the `managed by` form when `--check` was non-zero. It belongs in Phase 9's **Session summary** area (see there), never in the numbered outstanding list.

**A closable goal (every task terminal, every SC ticked) — a decision is owed.** Someone must close it, so it does not become an information line. Route it to its live manager first: when `--check` returned 0, `SendMessage` that manager naming the goal and emit **no** operator line for it. `SendMessage` addresses a session by **name**, so map the id first — `session-liveness.py --list --json` carries both `sessionId` and `name`; the `ListAgents` roster shows only a registry ref, never the session id. Otherwise — no live manager — surface it in Phase 9 as outstanding, exactly as today:

```
N. Goal [[<title>]] still in_progress — `/vault-cli:complete-goal "<title>"` to close, `/vault-cli:defer-goal "<title>" <date>` to push out, set status hold/aborted if abandoning, or **leave it open and say so plainly**
```

⚠️ **`SendMessage` is the only action available here.** A worker never resumes or starts a manager (`~/.claude/CLAUDE.md` § Worker Does Not Open Sessions), so an `ABSENT` or `UNKNOWN` manager is **not** a resume invitation — it is simply no live manager, and the operator line stands. ⚠️ **`manager-liveness.py --state --topic` is not a substitute:** it answers whether the manager's *loop* is armed, not whether a session is addressable.

**Within one session, a resolution already given is not re-asked.** Before flagging a goal, scan this conversation for an explicit resolution the operator already stated for it — "leave it open", a complete/hold/abort decision, or a `pick`/`approve:` reply naming it. If one exists, do NOT re-surface the goal as an outstanding item and do NOT re-emit its `approve:` line; carry it forward in one clause instead (`[[<goal>]] still in_progress — left open by your earlier decision, unchanged`), placed in the **Session summary** block — never in the numbered outstanding list, which would re-surface it. With the item suppressed, the run takes the clean verdict **when no other outstanding item remains** — a dirty repo, an orphan worktree, or a Phase 8 signal still forces mode 3; the carry-forward clause is what keeps the still-open anchor visible. Re-flag it only if its `status` or its `# Tasks` set changed since. ⚠️ **The hard flag on the FIRST run is unchanged** — this governs the repeat only; the flag exists to make an unresolved anchor visible once, not to demand the same answer on every invocation.

For each goal whose status lookup FAILED:

```
N. Goal check unverified for [[<title>]] — `vault-cli goal get` failed (exit <code>, stderr: <first-line>). Investigate before close.
```

A goal legitimately outliving the session is common — goals span 1–4 weeks, sessions do not. The flag is a prompt to confirm that's deliberate, not an assertion the goal should be closed.

**Goal-anchored sessions are exempt from the flag.** When Phase 1's `GOAL_ANCHORED` is true, the anchor goal is NOT an outstanding item — a goal session exists to manage a 1–4-week goal, so the goal ending `in_progress` is the expected steady state (mirrors the 2026-09-06 `work-on-goal` fix: a goal session hands tasks off, it does not complete the goal). Instead resolve the anchor goal's open-task state:

1. Walk its `# Tasks` wikilinks (leading `[[...]]` of each list item — same rule as `execute-goal.md` step 7), **skipping struck rows** (`- [ ] ~~[[Task]]~~`) — a task retired from the tracked set is not an open task, so counting it would report the goal as still draining and name a retired task as the next one (`docs/output-formatting.md` § Conditional segments). Resolve each remaining wikilink to `<tasks_dir>/<Title>.md`, read each task's `status`:
   ```bash
   vault-cli task get "<Title>" status --output json
   ```
2. **Open tasks remain** (≥1 task not `completed` / `aborted`) → the goal is not outstanding; Phase 9 names the next open task (the first in `# Tasks` order) under the goal (the global rule: *"When the anchored goal has remaining tasks, the next action is the next task under that same goal — name it"*).
3. **All tasks terminal** → the goal has drained; Phase 9 lists it normally as the outstanding item to close (`/vault-cli:complete-goal "<title>"`), and the `sync-progress` → `session-close` recommendation becomes available.

For task-anchored sessions touching a goal, the split above applies unchanged: an open goal is a report-only information line, and only a **closable** goal reaches a manager or the operator. The old blanket "confirm this is deliberate" prompt is gone — it asked the operator to ratify a decision that belongs to the manager, and it parked a finished worker on a question nobody needed to answer.

### Phase 4.6: Check tasks this session CAUSED (not just touched)

Every phase above asks *"what did this session edit?"* — Phase 4.5 says so explicitly ("Scope this check to TOUCHED tasks only"), and that scoping is correct: it stops the command nagging about work belonging to sibling sessions. But it leaves a gap.

A session can also **cause** tasks it never edits. It fires a trigger, or merges a PR, and an external producer writes a task file into some vault. That task is neither touched-by-this-session nor another session's business — so nothing looks at it, and the session that set the work in motion reports clean while the work sits open.

Observed 2026-08-12: a session triggered a PR review, the producer wrote a review task, the PR then merged (making the review moot), and close reported `nothing queued`. The user had to ask "what about this task?" — it was still `in_progress`. Phase 4.5 could not have caught it: the session never opened that file.

**Skip silently** if Phase 1 recorded no repos AND no PRs — with no session artifacts to match against, there is nothing this phase can attribute.

For each vault in `VAULT_CONFIG`, scan `<vault.path>/<vault.tasks_dir>` for files meeting ALL of:

- non-terminal `status` (anything except `completed` / `aborted`), AND
- references **this session's PR URL, qualified by owner/repo** (e.g. `bborbe/claude-supervisor#294`) from Phase 1's PR list, AND
- NOT touched this session (if touched, Phase 4.5 already owns it — never double-flag), AND
- NOT created by this session as a follow-up — Phase 4.5 excludes those deliberately, and they are not moot work an external producer left behind; they are queued work the operator just filed. Re-flagging them here would reinstate the daily false positive Phase 4.5's exclusion exists to remove.

⚠️ **Never match on a bare repo name, and never on a bare PR number.** When the repo is the one the tooling itself ships from, its name appears in most of the fleet's tasks, so a name match returns the whole board rather than the session's work. A bare `pull/<N>` collides across repos for the same reason — `#294` exists in every repo that has merged that many PRs. Observed 2026-09-27: a name match over `25 Tasks/` returned ~120 tasks and the result had to be re-derived; the owner-qualified URL returned the single task that mattered.

⚠️ **And owner-qualifying is not sufficient on its own — the match needs a trailing word boundary.** `<owner>/<repo>#2` is a *prefix* of `<owner>/<repo>#207`, `#209`, `#210`, so a plain `grep -F` on the qualified form returns every two-digit PR in that repo. Observed 2026-09-29: the scan returned **5** tasks for a `bborbe/claude-supervisor#2` reference — they cite `#207`, `#209`, `#210` and `#217`, and **none cites `#2`**. Match with a trailing boundary — `grep -rE '<owner>/<repo>#<N>([^0-9]|$)'` — and confirm each hit cites the number you meant before surfacing it.

Each match is work this session set in motion and walked away from. Surface in Phase 9 as outstanding, one line per task:

```
N. Task caused by this session still open: <title> (<vault>) — <why it may be moot>
```

If `CLOSER_SWEEP` is available, append its invocation as the suggested fix. If not, name the file path and let the operator decide.

**Never auto-close.** The producing pipeline may still legitimately own the task — a merged PR makes a *review* moot, but says nothing about, say, a follow-up task the same producer created. Flag and suggest; the close decision is the operator's.

**Stay producer-agnostic.** Do not hardcode task types, producer names, vault names, or sweep-script paths — this command ships to installs with one vault, no pipelines, and no sweep skill, where the phase must skip in silence rather than error.

### Phase 5: Check for orphaned background processes

**Scope: THIS session's processes only.** Build the candidate list from the conversation, not from the process table — a machine-wide `ps` scan cannot tell a sibling session's daemon from your own, and flagging someone else's is a false positive that makes the verdict untrustworthy.

Enumerate background work **this session started**:

- Bash calls made with `run_in_background: true` in this conversation
- `Monitor` watches armed in this conversation
- Long-running foreground commands this session backgrounded explicitly

If that list is empty → **skip this phase silently. Do NOT run `ps aux`.**

Only for PIDs already on that list, confirm liveness:

```bash
ps -p <pid> -o pid=,etime=,command= 2>/dev/null
```

Report only those that are still alive. Don't kill anything without confirmation.

**Never flag a process this session didn't spawn** — including `dark-factory daemon`, watchers, or dev servers belonging to sibling Claude sessions. Each session cleans up its own; another session's daemon is that session's business, and its `session-close` will handle it.

### Phase 6: Check for in-flight dark-factory work

If `DARK_FACTORY` is absent OR no project in scope has a `.dark-factory.lock` file → skip silently.

"In scope" means a repo **this session touched** (Phase 1's `Repos` list). A dark-factory project this session never edited belongs to another session — skip it, even if its daemon is running.

Otherwise, check daemon status:

```bash
cd <project> && dark-factory status 2>&1 | grep -E 'Current:|Queue:|verifying'
```

Report:

- Active container (still executing): name + duration
- Queued prompts: count
- Specs in `verifying`: count + names (these need `dark-factory spec complete` after AC verification)

If a spec is in `verifying`, ASK whether to verify+complete it now or leave for later.

### Phase 7: Check daily note

For each vault matching cwd (or the unambiguous vault if all session work was in one), read its `daily_dir` from `VAULT_CONFIG` and check that today's daily note exists **and that THIS session's work is represented in it**.

```bash
TODAY="$(date +%Y-%m-%d)"
DAILY_DIR="$(vault-cli config list --output json | jq -r --arg p "$(pwd)" '.[] | select($p | startswith(.path)) | .path + "/" + .daily_dir')"
DAILY="$DAILY_DIR/$TODAY.md"
ls "$DAILY"
```

**"Populated" is not the test — representation is.** Checking only that *some* `###` heading exists under "What happened today" passes trivially on any day earlier sessions already wrote entries, which is most days after the first. Observed failing 2026-08-10: the section held four entries from prior sessions, so the check went green while the current session's work was entirely absent, and the entry had to be written by hand afterwards.

Instead, take Phase 1's touched `Tasks` + `Goals` list and require that at least one `###` entry under the "What happened today" section references at least one of them by `[[wikilink]]`:

```bash
# Exits 0 if an entry for T exists under "What happened today", 1 if not,
# 2 on input error (missing note) — which is NOT the same as "absent".
#
# Resolve the script under the PLUGIN root, never the cwd. It ships inside the
# plugin, and this phase runs from a vault — which has no scripts/ — so a bare
# `bash scripts/…` resolves to nothing and the check silently never runs. It
# works under `make test` only because there the cwd IS the plugin repo.
# (CLAUDE_PLUGIN_ROOT is not set in a session, so it cannot be used here.)
VAULT_CLI_SCRIPTS="$(ls -d ~/.claude/plugins/cache/vault-cli/vault-cli/*/scripts 2>/dev/null | sort -V | tail -1)"
bash "$VAULT_CLI_SCRIPTS/daily-note-has-entry.sh" "$DAILY" "$T"
```

**The check lives in `scripts/daily-note-has-entry.sh`, not inline here, and it
has tests.** It has shipped three separate bugs — hardcoded heading level,
unescaped regex metacharacters in the title, and an unterminated range paired
with an unanchored grep. Every one was invisible to reading and obvious to
running, and the third failed in the direction this phase cannot tolerate: it
returned a match when the section held **no** entry for the task, and Phase 2's
exception consults the same test, so a false pass silently suppresses the
entry-writing Phase 7 exists to guarantee.

`scripts/daily-note-has-entry-test.sh` (run by `make test`) pins all three as
regression cases — a later-section heading, a checkbox inside another session's
entry, a body-text mention, a parenthesised title, and an `h2`-heading vault.
Each of the three false-pass cases fails against the pre-fix implementation.
**Change the check there, not here**, and let the tests prove it.

The script's header documents the three past bugs and the wikilink forms it must
match (bare, aliased, `#heading`, and path-prefixed — the last does not even
*begin* with the title, so anchoring on `[[$T` fails). Over-matching is the
correct bias: a false pass silently reinstates the original bug (close reports
clean, record is missing); a false flag costs one glance.

- Match found → ✅ silent OK.
- No touched task/goal appears → ⚠ flag as outstanding.
- Phase 1 touched no tasks or goals at all (pure repo work, talk-only session) → fall back to the old weaker test (section exists and is non-empty), and do not flag on absence — there is nothing to match against.

**Report the symptom, not a guessed cause.** A missing entry has at least three causes that look identical from here: Phase 2 was skipped or inlined, the skill ran but aborted ("No vault context detected" / "No completion or PR detected"), or it ran and legitimately found nothing worth writing. Naming only the first sends the reader to debug the wrong thing.

Flag text for Phase 9:

```
N. Daily note has no entry for this session's work ([[<touched task/goal>]] not referenced) — Phase 2 was skipped, aborted, or found nothing to write. Check its output above. If the anchor task is still `in_progress`, run `/vault-cli:update-task`; otherwise run `/vault-cli:sync-progress` before closing
```

This is deliberately a flag, not an auto-fix: silently generating an entry here would hide that Phase 2 produced nothing.

**Why the remedy branches — and why the flag may legitimately stand anyway.** `sync-progress` records a *completed* session and declines for an anchor still `in_progress`, which is exactly the case that raises this flag; naming it alone was a dead end. `/vault-cli:update-task` is the writer for in-progress work, but it is conditional too: it appends a daily-note entry only when the session's progress is noteworthy (see `commands/update-task.md`). A session with nothing noteworthy therefore leaves this flag standing on purpose — the flag is a prompt to check, not a promise that a writer will clear it. Resolve the anchor (Phase 4.5) when the session is actually finished.

### Phase 8: Detect reflect-worthy signals

Decide whether the session produced enough durable learning to warrant `/vault-cli:reflect`. Reflect is expensive (extracts → writes KB entries) and noisy if run on trivial sessions; running it on every session would erode KB quality. This phase therefore **only detects signals**. Whether to *run* reflect is decided in **Phase 9.4**, which applies the finding rule to what is detected here — do not read this phase's caution as a standing ban on auto-reflect.

Resolve the knowledge dir(s) and runbooks dir(s) from `VAULT_CONFIG`:

- `KNOWLEDGE_DIRS` = list of `<vault.path>/<vault.knowledge_dir>` for each vault in scope
- `RUNBOOK_DIRS` = vault subdirs whose basename matches the regex `^[0-9]+ [Rr]unbooks$` (auto-discover; no config field today). Common cases: `65 Runbooks`, `70 Runbooks`.

Score the session silently:

| Signal | Detection | Weight |
|---|---|---|
| New or major edit to a knowledge/runbook file | Files under `KNOWLEDGE_DIRS` or `RUNBOOK_DIRS` created or with > 30 lines changed this session | +2 each (cap +4) |
| Org-/infra-level config decision | Conversation mentions `gh api`, secrets/variables, rulesets, branch protection, GitHub App, IAM, org policy | +1 |
| Tradeoff discussion captured | ≥ 3 `AskUserQuestion` calls this session, OR explicit "option A vs B" framing in assistant output | +1 |
| New reusable artifact created | Workflow templates, scripts, runbook procedures added to a vault or repo | +1 |
| Substantive session | > 50 tool calls total (rough proxy) | +1 |

If **total score ≥ 3** → flag as reflect candidate. Otherwise skip silently.

Do NOT run `/vault-cli:reflect` from here — this phase detects only. Its signal is consumed by **Phase 9.4**, which is the single place that decides whether to run it. There is no operator question at session end any more.

### Phase 8.5: Detect runbook improvements

If a runbook was executed this session, surface gaps so the runbook can be updated. **Detect, rate, suggest — never auto-edit.**

**Detect runbook usage:** scan conversation for `Read` of files under any vault's `RUNBOOK_DIRS` (see Phase 8). If none, skip silently.

**Extract gaps for each runbook used:** compare what the session actually did vs what the runbook documents:

- Procedures executed that runbook doesn't mention (e.g. discovered endpoint via source grep)
- Troubleshooting scenarios encountered but not covered (e.g. multi-day stale vs only "yesterday")
- Tools/commands the session needed but runbook omits
- Outdated paths/commands corrected mid-run

**Significance filter** (mirrors `/vault-cli:reflect` — all three must be YES):

| Question | Must be YES |
|---|---|
| Would future runs benefit? | Yes |
| Non-obvious from current runbook text? | Yes |
| Not documented elsewhere in the vault? | Yes |

**Rate each gap:**

- **HIGH** — procedure missing; caused investigation time (grep'd source, asked user, trial-and-error)
- **MEDIUM** — scenario/variant not covered; would speed diagnosis next time
- **LOW** — cosmetic, nice-to-have, minor wording

Cap at 3 gaps per runbook. Skip if none pass the filter.

**Surface in Phase 9 output as a mode-2 suggestion** — a NUMBERED item appended to the clean verdict's list, alongside the reflect and self-improve suggestions (never auto-edit the runbook):

```
N. Runbook improvements: <N HIGH, M MEDIUM> in [[<runbook>]] — review + edit
```

⚠️ **A runbook improvement is advisory, so it must NOT force mode 3.** The item names no blocking action — its own verb is "review + edit" — so placing it in the outstanding list makes it forbid the clean verdict and re-emit the same `approve:` line on every run until the operator acts on it. That is a re-ask loop over a note, on a session whose own anchored work is already finished, and the loop is invisible to the operator: the closer looks like any other blocker.

Measured 2026-10-11: a completed Sunday health check surfaced one HIGH runbook gap, and the identical `approve:` line was emitted across **two consecutive** `/vault-cli:session-close` runs — the operator resolved the gap by hand in-session rather than through the loop. The recurrence is not incidental: `[[Trading - Bot Health Check]]`'s own Change History records a gap found on 5 of its last 6 entries, so this path fires on most runs of that runbook.

Treat it like the self-improve suggestion: surfaced, numbered, and optional. A gap the operator leaves unaddressed costs nothing — it is re-detected on the next run that executes that runbook, which is the same property that makes a verdict file unnecessary here. (Reflect is **not** in this optional class any more — Phase 9.4 takes it itself when its signal fires.)

### Phase 8.6: Link hygiene for session-touched vault pages

Vault pages created/edited this session can end up orphaned or one-way-linked — discoverable only if something links *to* them. **Detect, surface, never auto-link.** Scope strictly to `.md` files the session touched under any `VAULT_CONFIG[].path` (skip repos / non-vault dirs). Skip silently if none.

For each touched vault page (cap 5):

**1. Orphan check (HIGH)** — does any *other* vault page link to it?

```bash
# Search EVERY vault path in VAULT_CONFIG, not just the one owning the file.
# Read into an ARRAY — the shell here is often zsh, which does NOT word-split an
# unquoted "$paths" string. A bare `grep ... $ALL_VAULT_PATHS` passes all paths as
# ONE argument, grep fails, stderr is swallowed, and every link reads UNRESOLVED —
# a false flag indistinguishable from a real one. Verified 2026-08-16.
#
# ONE portable form, deliberately — no zsh/bash branch. A shell-specific pair
# invites the wrong pick, and the failure is silent in the direction that matters:
# the bash-only array builtin does not exist in zsh, so the array comes back
# EMPTY, the search matches nothing, and every link reads unresolved. Verified
# 2026-09-29 (true count: one) — after the same trap on 2026-09-06 and 2026-08-16.
ALL_VAULT_PATHS=(); while IFS= read -r p; do ALL_VAULT_PATHS+=("$p"); done < <(vault-cli config list --output json | jq -r '.[].path')
# basename without .md, matched as a [[wikilink]] (with or without alias/heading)
grep -rlF "[[$BASENAME" "${ALL_VAULT_PATHS[@]}" --include='*.md' | grep -vF "$FILE" | head -1
```

**Sanity-check the search before trusting a negative.** `echo "${#ALL_VAULT_PATHS[@]}"` must be ≥1, and a known-good link must resolve. An empty result from a broken search looks exactly like a clean result from a working one — see [[Checks That Report False Green]].

Zero inbound links on a **newly created** page = orphan. Flag HIGH — it won't be found again.

**2. Broken outbound links (HIGH)** — extract `[[Target]]` targets from the page; verify each resolves to a file in **any** vault in `VAULT_CONFIG` (`find/glob` by basename). Unresolved target = broken link or typo. Flag with the target name.

**Build `ALL_VAULT_PATHS` as an array and sanity-check it here too — check #1's zsh warning applies to this check verbatim.** Same multi-path search, same trap: an unquoted `$paths` reaches `find`/`grep` as ONE argument, the search fails, stderr is swallowed, and **every** target reads UNRESOLVED. Reuse the array built for check #1 rather than rebuilding it; if you do rebuild, use the same portable form. Before trusting ANY negative, prove the search works:

```bash
# Both must hold before a single "unresolved" is believed.
[ "${#ALL_VAULT_PATHS[@]}" -ge 1 ] || echo "BROKEN: empty vault path list"
find "${ALL_VAULT_PATHS[@]}" -name "<a page you know exists>.md" -not -path '*/.git/*' | head -1
```

Observed 2026-09-06: the sweep reported **18 of 18** links unresolved across a task + goal pair — including a page whose absolute path had been printed one tool call earlier. Rebuilt with a proper array, the true count was **5**. Note the failure direction: this floods rather than silences, which is its own hazard — 13 false positives buried 5 real dead links (a phantom task roadmap that was blocking the goal), and a check that flags everything trains the operator to stop reading it, at which point it hides the real hits too.

**Tag-line wikilinks are not page links — exclude them from check #2.** Many vaults write the `Tags:` line as wikilinks (`Tags: [[Task]] [[Inbox]] [[OmniFocus]]`) for tags that intentionally have no page. Resolving those the same way as body links reports the vault's own tagging convention as broken. Observed 2026-08-20: `[[OmniFocus]]` was flagged on a generated recurring task, and it turned out to be one of **14** unresolved tag names across that vault's 74 generated tasks (`[[Backup]]` ×7, `[[Planning]]` ×5, `[[Review]]` ×4, `[[Finance]]` ×4, …) — not one broken link but the house style. Worse, the flag sent the operator to "fix" a source template, where the one-file change would have created drift against 73 siblings. When extracting targets, skip any wikilink on a line matching `^Tags:` — check body links only.

**Cross-vault links are normal — search all vaults for both checks.** Scoping resolution to the owning vault reports every legitimate cross-vault wikilink as broken. Observed 2026-08-16: a task in `Personal` linking `[[Boss Memory]]` was flagged unresolved because the check searched only `Personal` and `Trading`; the page lives in the `Boss` vault and is referenced by 20+ files across two others. A false "broken link" costs the operator a needless investigation and erodes trust in the whole verdict — search wide, and treat a hit in any vault as resolved.

**3. One-way link to a hub/canonical page (LOW)** — if the page links to a hub/index/concept page (`page_type: hub`, or a `*Hub*`/`*Concept*`/`*Pipeline*` page) that does **not** link back, the new page is invisible from the hub. Suggest a reciprocal backlink. Soft signal — suggest, don't insist.

**Significance filter** — only flag #3 when the target is a genuine hub/canonical page a reader would navigate *from*. Don't flag reciprocity for every incidental mention.

**Surface in Phase 9 output** (never auto-edit):

```
N. Link hygiene: [[<page>]] orphaned (no inbound links) — add a backlink from [[<likely hub>]]
N. Link hygiene: [[<page>]] → [[<target>]] unresolved (broken wikilink / typo)
N. Link hygiene: [[<hub>]] doesn't link back to [[<new page>]] — one-way (consider reciprocal link)
```

### Phase 8.7: Detect self-improve-worthy signals

Decide whether the session revealed enough **tooling friction** to warrant `/coding:self-improve` (reviews the session, proposes ≤2 durable improvements to commands / agents / rules). Unlike reflect, this stays **suggest-only** — never auto-run; auto-invoking always erodes signal. (Reflect is decided in Phase 9.4; self-improve remains the operator's call, because it edits the harness.) Reflect captures durable *knowledge*; self-improve captures *friction in the tooling* — a different signal set, so score it separately.

Score the session silently:

| Signal | Detection | Weight |
|---|---|---|
| General correction to assistant behavior | User corrected a non-one-off behavior that generalizes beyond this task ("did u read…", "always X", "don't Y") | +2 |
| Repeated instruction | Same instruction given 2+ times this session | +2 |
| Command / agent / skill misfired | A slash command or agent gave wrong output, needed a retry, or was abandoned mid-run | +1 |
| Documented rule violated | Assistant broke a rule in a `CLAUDE.md` it should have followed | +1 |
| Manual multi-step workflow with no command | ≥3-step procedure reinvented by hand that no existing command/skill covers | +1 |

If **total score ≥ 3** → flag as self-improve candidate. Otherwise skip silently.

Do NOT run `/coding:self-improve` from here. Only surface the suggestion in Phase 9. The user decides whether to invoke it.

### Phase 9: Final status line — one of three modes

**Do NOT print a checklist table. Do NOT ask a yes/no question.** The point of the command is a one-glance answer.

Always start with a **Session summary** block (from Phase 1 scope), then the verdict.

**Summary block** (always shown, even when nothing else is):

```
Session worked on:
- Goals: [Goal Title](obsidian://open?vault=V&file=PATH), [Other Goal](...)
- Tasks: [Task Title](obsidian://open?vault=V&file=PATH)
- Repos: ~/code/sm-octopus, ~/code/run
- Carried forward: [Title](obsidian://open?vault=V&file=PATH) still in_progress — left open by your earlier decision, unchanged
```

Omit any line with zero entries. If nothing was touched (e.g. talk-only session), omit the block entirely.

**Open-goal status lines (Phase 4.5).** For each touched `in_progress` goal with **≥1 open task**, append one line directly below the summary block — not a bullet, and never inside the numbered outstanding list, so it reads as information rather than an item:

```
goal <title>: in_progress, <n>/<m> SC — managed by <manager>
```

Use `— no live manager` instead when no live manager resolves. This line is what keeps the open goal visible while removing the ask; a closable goal does not appear here (it reaches a manager or the outstanding list instead). ⚠️ **These lines come from `session-close-goals.sh` and are copied, not written** — see Phase 4.5. If the resolver printed a line for a goal and this block lacks it, the close is invalid: add it and re-print.

The `Carried forward:` line is emitted only on a repeat run, for an anchor the operator already resolved this session — Phase 4.5's within-one-session clause. It is that clause's only home; never also list the item in the mode-3 numbered list.

**Verdict — three modes:**

**Mode gate (Phase 4.5 is a hard block, not a suggestion):** if any touched task is `in_progress`, modes 1 and 2 (the clean verdicts) are **forbidden** — the verdict MUST be mode 3 (outstanding), with that task as an outstanding item. **A parked task is the exception:** `in_progress` carrying a `defer_date` that parses to a future instant reaches the clean verdicts, because the session has recorded when it will resume and nothing is left to do now. A past, date-only, offset-less or unparseable `defer_date` is not a park and stays mode 3. An `in_progress` anchor task can never be annotated away ("no action needed", "standing trigger", "deliberate") into a clean verdict; the operator must resolve it (complete / hold / abort, defer it to a future instant, or explicitly choose to leave it open) before the session can be suggested as closeable. Leaving it open is a resolution, not an annotation — the verdict stays mode 3 and the task stays on the list. ⚠️ **That sentence governs the FIRST resolution only.** Once the operator has given one in this session, Phase 4.5's within-one-session clause applies on any repeat run: the item is carried forward in one clause in the summary block instead of being re-listed, its `approve:` line is not re-emitted, and the run reaches the clean verdicts. Without this carve-out the gate and the clause deadlock — mode 3 would demand an `approve:` line the clause forbids. Modes 1 and 2 are reachable only when every touched task is `completed`, `hold`, `aborted`, `next`, `backlog`, **parked** (`in_progress` with a future `defer_date`), **or** is a task the operator already resolved this session (Phase 4.5's within-one-session clause) — a carried-forward `in_progress` task does not block them.

**Goal-anchored sessions are exempt from the goal half of the gate.** The Phase 4.5 block above is about touched *tasks* — that stands unchanged. But an anchor goal left `in_progress` with open tasks does NOT force mode 3: it is the goal session's designed steady state, exempted in Phase 4.5. A goal-anchored session reaches the clean verdicts on the same task conditions as any session; the open goal is then reflected in Phase 9's `goal …` information line, never as an outstanding item — the one exception is a DRAINED anchor goal (all tasks terminal), which Phase 4.5 routes to its live manager or lists as outstanding (drained goals go through mode 3, not this path). ⚠️ **Phase 4.5's split governs every session, not only goal-anchored ones** — an open goal never forces mode 3 for anyone; only a closable goal does.

**1. Clean + no follow-up signals fired** (all phases ✅ — including every touched task resolved, **and** reflect score < 3, **and** self-improve score < 3, **and** no Phase 8.5 runbook gap):

```
<summary block, if any>

✅ Nothing to do — safe to close Claude :)
```

**2. Clean + reflect, self-improve, and/or runbook-improvement signals fired** (all phases ✅, and reflect score ≥ 3, self-improve score ≥ 3, and/or a Phase 8.5 runbook gap):

⚠️ **Run Phase 9.4 before emitting the block below.** This template carries the reflect outcome (`ran it` / `skipped:` / `failed:`), so emitting it first would leave that field guessed. Phase 9.4 sits later in this file only because the phases are grouped by kind, not by execution order — its own header states the ordering.

```
<summary block>

✅ Nothing outstanding — but the session has follow-up-worthy moments. Append whichever fired, as a NUMBERED list:

1. `/vault-cli:reflect` — <what fired it: new knowledge files, decisions captured> — <ran it | ran it: wrote <N>, skipped <M> (sensitivity) | skipped: no finding that names no existing KB page | failed: <reason>>
2. `/coding:self-improve` — <what fired it: corrections, retries, missing command>
3. Runbook improvements: <N HIGH, M MEDIUM> in [[<runbook>]] — review + edit
```

Phase 8.5's runbook-improvement item is an **advisory entry in this list, never a mode-3 *blocker*** — it is advisory and names no blocking action. It is therefore not what puts a session into mode 3; but when a session reaches mode 3 for an unrelated reason it also appears in that list's advisory tail, so it is never silently dropped. See Phase 8.5 and mode 3 below.

**Number these items even though the verdict is clean.** Nothing is being asked — Phase 9.4 already took the reflect default — but the numbers give the operator a stable handle when they read the transcript back and want to pick one up later (`do 1 + 2`). Mode 3 has always been numbered; keeping the same shape here means a session that ends in either mode reads the same way.

⚠️ **Most of these items are invocable commands; the runbook-improvement item is not.** Its action is a review of a runbook, and Phase 8.5 never auto-edits one, so there is nothing to invoke. That is why the list names it as a pointer rather than a command, and why `do 3` still reads correctly if the operator picks it up by hand later — the number selects the follow-up, not necessarily a command.

**Renumber from `1` whenever fewer than all three fired** — the example's `1.` / `2.` / `3.` is the all-three case, not a fixed slot assignment. Two fired → `1.` and `2.`; one fired → still number it `1.`, because a one-item numbered list costs nothing and keeps the transcript's shape identical across runs. There is no closer list to stay in lockstep with any more — the mode-2 panel carries no options.

**3. Outstanding items** (any phase ⚠ — Phase 8.5's runbook-improvement suggestion does **not** force mode 3 on its own, because it is advisory; but it is still **surfaced here** when the session reaches mode 3 for an unrelated reason, in the advisory tail below. "Does not force mode 3" is not "is dropped in mode 3" — the two are different claims, and only the first is what Phase 8.5's move to mode 2 means):

```
<summary block>

⚠ Outstanding before close:

1. <repo>: N uncommitted file(s) — <first path>
2. ~/.claude: untracked <file>
3. Orphan worktree: ~/code/<name> (branch <feat>, deleted from remote) — `git worktree remove ~/code/<name>`
4. dark-factory daemon (pid X) — spawned by THIS session, still running in <project>
5. Link hygiene: [[<new page>]] orphaned — add backlink from [[<hub>]]
6. Consider /vault-cli:reflect — N knowledge file(s) created, org-level decisions captured
7. Consider /coding:self-improve — N friction signal(s): general correction, command misfire
8. Runbook improvements: <N HIGH, M MEDIUM> in [[<runbook>]] — review + edit
```

Append the reflect, self-improve, and runbook-improvement suggestions as the last numbered item(s) only if their signals fired. **Items 1–5 are blockers; 6–8 are the advisory tail** — **in a mode-3 session none of the three is auto-run** ("suggest-only"), which is why they sit together and why a runbook gap belongs here even though it cannot *cause* a mode 3. ⚠️ **That is a statement about mode 3 only.** In mode 2, Phase 9.4 runs reflect itself, so the blanket "never auto-run" does not describe reflect outside a mode-3 session — read that way it contradicts Phase 9.4 on the same page. One line per item. No table, no tree, no asking. The user reads the list and decides what to do next.

⚠️ **Item 3 covers the still-asks cases only.** A worktree this session created, whose branch is merged by the file's own test and whose working tree is clean, is **removed** under the no-ask rule in Phase 3.5 and reported in the close summary — it never reaches this list, so it never becomes a mode-3 blocker.

Never auto-close a session with outstanding items, never auto-commit, never auto-kill anything but this session's own pane (Phase 9.5), never auto-self-improve. **`reflect` is no longer an operator question** — a mode-2 session takes the default itself in Phase 9.4 (run `/vault-cli:reflect` only when **the Phase 8 reflect signal fired (score ≥ 3)** *and* the session recorded a finding that names no existing KB page, else take nothing) and then exits. The command's own write is the worker's self-exit on a clean verdict; everything else is the one-line verdict or the numbered open list.

### Phase 9.4: Take the mode-2 default (mode 2 only)

**Runs before the verdict block is emitted and before Phase 9.5's self-exit** — the mode-2 body list in Phase 9 carries the outcome, so the outcome must exist first. One rule, no judgement call beyond it:

**Run `/vault-cli:reflect` if and only if BOTH hold:** (a) **the Phase 8 reflect signal fired — score ≥ 3** — and (b) this session recorded a finding that names no existing KB page. Clause (a) is what keeps Phase 8's cost bound intact: a session that raised no reflect signal never runs it, whatever else put it in mode 2. A finding is a durable learning — a corrected cause, a measured mechanism, a decision with its evidence — written in the conversation or in the anchor task's `# Results` / `# Progress`. "Names no existing KB page" is checked against **Phase 8's resolved `KNOWLEDGE_DIRS`** — the `VAULT_CONFIG`-derived list, never the literal `50 Knowledge Base/`, which `commands/reflect.md` explicitly forbids hardcoding and which is the wrong folder on a vault whose `knowledge_dir` is e.g. `50 Knowledge`. **The check is performed the way `commands/reflect.md` Step 3 performs it** — ≥ 2 `search_related` framings drawn from the *domain and problem* (never from a title you just drafted), filtered to the resolved dirs, with ≥ 2 keyword sets over the same dirs via `Glob`/`Grep` as the fallback when semantic search is absent. A single clean filename match is weak evidence of novelty, not proof. If the resolved dirs already carry the lesson, the reflection would only duplicate it.

**Otherwise take nothing.** When the call is genuinely close, take nothing — a missed reflection costs one deferred write the operator can trigger by hand; a spurious one costs a KB page they have to delete, and it delays every exit that follows.

**Invoke it as `Skill: vault-cli:reflect --non-interactive`** — the same form Phase 2 uses for `sync-progress`, plus the flag. ⚠️ **The flag is load-bearing, not cosmetic.** `commands/reflect.md` asks two questions when run bare (which learnings, and `Proceed? (y / n / skip)`), so invoking it interactively would replace one operator gate with a worse one — it would block *before* the exit this phase exists to reach, and mint the attention card that makes `claude-wrapper self-exit` refuse. `--non-interactive` is reflect's own NO-ASK contract: it takes every significant learning, prefers ENHANCE over a near-duplicate, writes nothing when no vault matches cwd, and ends on a single `reflect: wrote …` / `reflect: wrote … ; skipped … — sensitivity` / `reflect: skipped — …` / `reflect: failed — …` line.

Then record the outcome on the mode-2 list's reflect item, using reflect's own terminal-line vocabulary: `ran it` (it printed `reflect: wrote …` with nothing skipped), `ran it: wrote <N>, skipped <M> (sensitivity)` (it printed the mixed form), `skipped: no finding that names no existing KB page`, `skipped: <reflect's own reason>`, or `failed: <reason>`. **A mixed run is never recorded `ran it` alone** — that drops the skipped count the mixed line exists to carry. **When the reflect signal did not fire** there is no reflect item to annotate and none is invented — clause (a) already means reflect was never in scope for that session. **A reflect that errors or writes only partly is recorded `failed: <reason>`, never `ran it`, and still continues to Phase 9.5** — the pane closes either way, and the failure is visible in the transcript rather than silently reported as success.

**Why a rule and not a question.** The menu this replaces was optional follow-ups on a finished task — exactly the shape that reads as a decision the session could have made itself. It was asked 43 times in one window, and every ask held a finished pane open. The rule above is the decision the operator was being asked for; taking it here is the fix.

**What the rule does not cover.** `/coding:self-improve` stays an operator action — it edits the harness, and a session silently rewriting its own commands is a different risk class from writing a KB page. A Phase 8.5 runbook gap stays a pointer — Phase 8.5 never auto-edits a runbook. Both remain listed in the verdict as information.

### Phase 9.5: Release the worker's slot (clean verdict only)

**Modes 1 and 2.** A clean verdict means no outstanding item and no open gate. Mode 3 has outstanding items and may not end the process. Mode 2 reaches this phase only **after** Phase 9.4 has taken its default — it no longer carries an unanswered `pick` line, because it no longer asks.

```bash
claude-wrapper self-exit
```

The command re-verifies every condition itself — it does not trust this command's verdict:

- this session's own claude process runs the command and has a terminal of its own: a dtach session, with or without a tab showing it, or a WezTerm pane. A headless worker has neither, and it inherits its spawner's `$WEZTERM_PANE` — acting on that would close the manager's tab;
- the task carrying this session's `claude_session_id` is `status: aborted`, `status: completed` with `phase: done` and zero `[ ]` / `[/]` boxes, or **parked** — `status: in_progress` carrying a `defer_date` that parses to a **future instant**. `hold` is not finished, and a past, date-only, offset-less or unparseable `defer_date` is a stale row rather than a park;
- the attention store holds no open **ask** for this session, and an unreachable store is a refusal, never a clear gate. The card a session mints at its own turn end is not an ask and is ignored: the `Stop` hook opens it as a report of what the session would do next, and only the session's own end clears it — so refusing on it would be a deadlock, since the exit is what produces that end. An `AskUserQuestion` card is ignored too once the store holds its answer (`answered_at`) and the session's log shows a later turn end, because a modal cannot outlive its turn. Any other card minted by an actual `AskUserQuestion` or permission prompt still refuses, as does an item whose provenance cannot be proven — an unreadable mint log, or no matching record in it. A corrupt line is skipped rather than fatal; the item it belonged to then simply has no proof of being a closer, and refuses.

On success it prints `SELF-EXIT: exit — …`, ends this session's process and closes the tab showing it. On any failed condition it prints `SELF-EXIT: stay — <reason>` and returns; **that line is informational, not an outstanding item** — do not add it to the verdict, and never re-run the command to force an exit, and never hand `/exit` to the operator instead: a session with no tab has no prompt to type it into, and the claude-wrapper daemon closes a finished one.

`claude-wrapper` ships with claude-supervisor. On a host without it the command is not found: report `the exit was refused — claude-wrapper is not installed` and stop.

### Closer panel — verbatim, no rewording

Append below the verdict. This command is terminal; without a fixed closer the trailing "name a concrete next action" convention gets improvised, and improvisation reliably produces a next-task recommendation — the exact thing the one-task-per-session contract forbids.

⚠️ **A carried-forward `in_progress` anchor keeps the clean verdict but not the `⚪ DONE`.** The mode gate above deliberately lets a task the operator already resolved this session reach modes 1 and 2 — but `~/.claude/CLAUDE.md` names `⚪ DONE` while the anchored task is still `in_progress` an anti-pattern, and requires 🔵 READY / 🟡 WAITING / 🔴 BLOCKED in its place. So in every clean-verdict block below, when the anchor task still reads `in_progress` on disk this run, emit the block's body unchanged and replace its `⚪ DONE` line with the panel the anchor's own state calls for — 🟡 WAITING with `later (on <trigger>):` when every open item is clock-bound, 🔵 READY when the next step is the operator's. Closing a session is not the same claim as the task being finished, and only the anchor's own status licenses `⚪ DONE`. Observed 2026-10-14 and 2026-10-15: two consecutive runs reached a clean verdict with a carried-forward anchor and had to improvise the panel against this section's own verbatim rule, because no block below offered one.

**Clean verdict, mode 1 (no follow-up signals fired — matching mode 1's header above):**

```
⚪ DONE
👤 You: nothing — session closed
⏰ Next: you open a new session; the orchestrator picks the next anchor
```

**Clean verdict, mode 2 (reflect, self-improve, and/or a runbook-improvement gap fired):** the verdict is still clean, and the body lists the follow-ups **as information**. It does not ask — Phase 9.4 has already taken the default, and this block is what ends the process:

```
⚪ DONE
👤 You: nothing
⏰ Next: this pane closes now (session-self-exit)
```

⚠️ **There is no `pick any —` line, and no `⏰ Next: your reply`.** This block used to end on an operator menu — `pick any — 1. /vault-cli:reflect · 2. /coding:self-improve · 3. review the runbook gap · 4. nothing — close` — and that menu was the single largest recurring operator gate on the board (43 of 47 sessions carrying a `pick any` closer over one window, 2026-10-23 measurement). It also **blocked the worker's own exit**: `claude-wrapper self-exit` refused while the attention store held an open card for the session, and the menu minted one, so a finished worker sat on a pane until a human answered. (Since 2026-11-02 the script ignores a card the session minted at its own `Stop` — a turn-end report, not an ask — so that particular deadlock is closed; a real ask still refuses.) A finished session now decides for itself (Phase 9.4) and exits.

⚠️ **The `⏰ Next:` line claims an exit the command can still refuse.** `claude-wrapper self-exit` returns `SELF-EXIT: stay — <reason>` for a non-terminal anchor task, an open attention card, an unreachable store, or a session with no terminal of its own. When it does, **replace the `⏰ Next:` line with `⏰ Next: the exit was refused — <reason>`** and leave the rest of the panel as it stands. The panel must not assert a close that did not happen — the carve-out above already applies this to the `⚪ DONE` line for a carried-forward `in_progress` anchor, and this is the same rule one line down.

⚠️ **This carve-out wins over the goal-anchored block's `⏰ Next:` below.** On a goal-anchored clean verdict whose exit was refused, both rules claim that one line, so the precedence is stated here once rather than left to the reader: **the refusal wins**, because it is a fact about whether the close happened, while the goal's next task is a recommendation — and the panel must not assert a close that did not happen. Do not drop the task either: use the combined line, which carries both.

```
⏰ Next: /vault-cli:work-on-task "<next open task>" — the exit was refused (<reason>); the pane stays open
```

**A runbook-improvement item has no command of its own** — Phase 8.5 never auto-edits a runbook, so the item is a pointer, not an action. Name the runbook when exactly one gap fired (`Runbook improvements: 2 HIGH in [[<runbook>]]`); with two or more, keep the generic form and let the body's list name them.

**Never print `nothing — session closed` here.** The mode-2 list is information about work that already happened, not a queue of pending asks — `nothing` is correct precisely because Phase 9.4 has resolved the only actionable item (`reflect`) and the rest are records.

**Goal-anchored clean verdict** (Phase 1's `GOAL_ANCHORED` and the anchor goal still has open tasks — exempted in Phase 4.5, so the session can close clean): the `⏰ Next:` line names the next open task under the anchor goal instead of deferring to the orchestrator:

```
⚪ DONE
👤 You: nothing — session closed
⏰ Next: /vault-cli:work-on-task "<next open task>" — <N> open task(s) remain under the goal
```

⚠️ **If the exit was refused, this block does not apply as written.** The refused-exit carve-out above wins on the `⏰ Next:` line, and the combined form keeps the goal's next task:

```
⚪ DONE
👤 You: nothing — exit refused
⏰ Next: /vault-cli:work-on-task "<next open task>" — the exit was refused (<reason>); the pane stays open
```

**Outstanding items (mode 3):** `🔵 READY`, with `👤 You: approve:` naming exactly ONE item from the numbered list. **When an `in_progress` touched task is on the list, that task IS the item to name** — the `approve:` line must offer its resolution (`/vault-cli:complete-task "<title>"`, `/vault-cli:defer-task "<title>" <date>`, set status hold/aborted, or **leave it open and say so plainly**), never a different item (a worktree cleanup, uncommitted files, a daemon). Naming any other item while the anchor task sits `in_progress` repeats the 2026-08-30 defect: the session closed `⚪ DONE` with the anchor unfinished. The task is the gate; no other item stands in for it. ⚠️ **On a repeat run within the same session, an item the operator already resolved is not on the list** — Phase 4.5's within-one-session clause carries it forward in the summary block instead, so the `approve:` line names the next remaining item, or the run takes the clean verdict when none remains.

**Within one session, a resolution already given is not re-asked.** Same clause as Phase 4.5, restated here so the closer cannot disagree with it. Before emitting the `approve:` line for a goal or a task, scan this conversation for an explicit resolution the operator already stated for it — "leave it open", a complete/hold/abort decision, or a `pick`/`approve:` reply naming it. If one exists, do NOT re-surface it as an outstanding item and do NOT re-emit its `approve:` line; carry it forward in one clause instead (`[[<title>]] still in_progress — left open by your earlier decision, unchanged`), placed in the **Session summary** block — never in the numbered outstanding list, which would re-surface it. With the item suppressed, the run takes the clean verdict **when no other outstanding item remains** — a dirty repo, an orphan worktree, or a Phase 8 signal still forces mode 3; the carry-forward clause is what keeps the still-open anchor visible. Re-flag it only if its `status` or its `# Tasks` set changed since. ⚠️ **The hard flag on the FIRST run is unchanged** — this governs the repeat only; the flag exists to make an unresolved anchor visible once, not to demand the same answer on every invocation.

**Never name a specific next task — in a task-anchored session.** For task sessions, never name a specific next task and never recommend `/vault-cli:next-task`: next-session anchor selection belongs to the orchestrator (or to the user opening a fresh session), not to this command. Same rationale as `sync-progress.md` Phase 6 — closing one task's session is the routine bookend between two task sessions, so the global "no end-of-day suggestions" rule does not apply here.

**Goal-anchored sessions are the carve-out.** The global rule (`~/.claude/CLAUDE.md`) states: *"When the anchored goal has remaining tasks, the next action is the next task under that same goal — name it"*. When Phase 1's `GOAL_ANCHORED` is true and the anchor goal has open tasks, this command DOES name the next open task: on the goal-anchored clean verdict's `⏰ Next:` line, or — when mode 3 has outstanding items — on its own `⏰ Next:` line directly under the mandatory `approve:` line. The two can name different tasks: `approve:` resolves the blocking item, `⏰ Next:` names the goal's next open task. This resolves the contradiction the two rules created: task sessions never name a next task; goal sessions name the next task under the anchored goal.

**Goal-anchored mode-3 closer** (outstanding items + open anchor goal):

```
🔵 READY
👤 You: approve: <blocking item resolution — the in_progress touched task's complete/defer/hold, or the outstanding item named in Phase 9>
⏰ Next: /vault-cli:work-on-task "<next open task>"
```

**Drained anchor goal in mode 3** (the goal itself is the outstanding item): after `approve: /vault-cli:complete-goal "<title>"`, the `⏰ Next:` line is `/vault-cli:session-close` — the goal's session-scoped work is fully complete (global rule).

## Integration

End-of-session bookend of the per-session lifecycle:

```
session start → (work, tracked via per-task + per-day lifecycles) → /vault-cli:session-close
```

Pairs with:

- `/vault-cli:work-on-task` — anchor each session on a task
- `/vault-cli:sync-progress` — mid-session checkpoint
- `/vault-cli:complete-day` — per-day end bookend (day-level analog)

## Notes

- This command is **read + report**, not a write tool — with **two named exceptions**: the embedded `/vault-cli:sync-progress` skill writes progress files, and Phase 9.4 invokes `/vault-cli:reflect --non-interactive`, which creates or edits KB pages. Everything else is observation. **It no longer asks**: a clean verdict takes its own default and exits (Phases 9.4 and 9.5); only an unclean verdict puts a question to the operator.
- If the user has multiple Claude Code sessions running concurrently, this command only sees state of the current session's cwd and conversation — it cannot inspect sibling sessions.
- Respect global preferences: terse output, numbered options not either/or, no Claude attribution.
- Works in any vault registered with `vault-cli config`; gracefully skips integrations (dark-factory, gh, semantic-search, TaskList) not present in the session.
