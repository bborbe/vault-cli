# Work-on Session Lifecycle

This document records the design decisions behind the `work-on` session-start fix
(spec 040, revised by spec 041): why `task work-on` / `goal work-on` persist a
session id only once the headless bootstrap turn has finished on a non-TTY caller,
and what each branch of `StartSession` does and does not guarantee.

Spec 040 originally had the non-interactive branch return within ~10 seconds while
the turn kept running. That shipped a worse bug: the Vault UI offers **Resume** as
soon as `claude_session_id` appears, so it advertised a session whose transcript was
still being written — `claude --resume` failed, and a second writer could land on the
same jsonl. Spec 041 inverted it. **An id on disk now means the session is
resumable**, not merely that one exists.

It is decisions only — implementation details live in the code and its doc
comments. The spec's Design section is the source; this file is its durable form.

## Session id ownership

The session id is minted by the **caller**, not by `claude`. `handleClaudeSession`
in `pkg/ops/workon.go` and `pkg/ops/goal_workon.go` generates it with
`github.com/google/uuid` through the injected `uuidGenerator func() string`
dependency (the same injection pattern as `libtime.CurrentDateTime` for the clock).
`StartSession` takes the id as a parameter and returns only an error; it never
invents or substitutes an id.

`claude --session-id <uuid>` is documented by the client itself as *"Use a specific
session ID for the conversation (must be a valid UUID)"* (verified 2026-08-27). The
caller mints the id so it can be passed to the child and correlated with the
transcript the child writes.

## Post-exit write ordering

On the **task path** the fresh id and its `metrics_sessions` entry are now persisted
**before the child is spawned**: `persistSessionAndMetrics` runs first, then
`StartSession`. The reason is the child's own `/vault-cli:work-on-task`
session-connect: it must read `claude_session_id` already set, so its "already
connected, do NOT overwrite" step fires instead of scanning the transcript directory
and attaching whichever transcript was most recently modified. A spawn failure
triggers a re-read-based compensating clear that removes the id and that run's
metrics entry (see `## Failure path`).

The **goal and topic paths** (`pkg/ops/goal_workon.go`, `pkg/ops/topic_workon.go`) keep
their post-exit ordering unchanged: `persistGoalSessionID` / `persistTopicSessionID` run
only after `StartSession` returns cleanly. Because the turn can last up to the turn
timeout, another session can claim the page inside that window — a concurrent
`work-on`, an interactive `/vault-cli:work-on-goal`, or the headless child's own
session-connect. The persist therefore re-reads the page and stamps `claude_session_id`
only when it is still empty. When it holds a different non-empty id, that claimant keeps
the stamp and the goal or topic persist records the binding session in `metrics_sessions`
(`session_id` plus `started_at`, the turn start captured before `StartSession`) in the
same single write. When it already holds the binding id, nothing is appended. The append
rule deliberately differs from the task path: an uncontended goal or topic bind adds no
`metrics_sessions` entry. `work-on` still returns the binding session's id in every case,
and on the TTY branch that is the id it resumes. Two binds racing on the persist are
last-write-wins in the re-read→write gap, the same accepted race as on tasks.

On the task path the pre-spawn re-read before writing is load-bearing: the task file
is a shared, concurrently-written vault file (the headless turn mutates it too), so
writing the stale in-memory copy would revert those changes.

## The second writer: the session-connect append

`vault-cli task work-on` is no longer the only writer of a task's `metrics_sessions`.
The plugin's session-connect step in `agents/work-on-task-assistant.md` § Session
connect invokes `vault-cli task append-metrics-session "<task>" "<session-id>"` in the
branch that writes `claude_session_id`, after that write has landed. The verb lives in
`pkg/ops/metrics_session_append.go`; it appends through the same domain append
(`domain.TaskFrontmatter.AppendMetricsSession`) the work-on path uses, so the two
producers emit one shape rather than a lookalike.

The second writer exists because a fleet-spawned worker's session-connect is the only
party that can record a session the spawn shape deliberately does not pre-mint. Without
the append, the runs the manager layer exists to produce are exactly the ones missing
from session-cost analytics.

**The entry accumulates; it never replaces.** A session id already present is appended
again rather than suppressed. The accumulator is frozen by spec 036 AC 2 and spec 038's
Constraints, and the duplicate-id double-count is handled on the read side — the
interaction counter's per-distinct-session dedupe — never by a write-side guard.

**The append is non-fatal by decision.** A non-zero exit from the verb is a warning,
not a `⚠️` failure: the `claude_session_id` write stays in place and the run continues.
The id is the load-bearing field — an id on disk means the session is resumable — while
the metrics entry is analytics. The append is deliberately not in the agent
definition's `<critical_writes>` list.

**The generic write verbs refuse a caller-supplied value for the field.** `task set`,
`task add` and `task remove` refuse a `metrics_sessions` value supplied by the caller,
before any mutation, with no `--force` bypass, because `set` stores a scalar and `add` /
`remove` comma-split into a list of scalars — both shapes the dedicated list reader
discards. That refusal lives in `pkg/ops/metrics_session_write.go`. The one internal
exception is the `claude_session_id` write: `task set <task> claude_session_id <new>`,
`goal set <goal> claude_session_id <new>` and `topic set <topic> claude_session_id <new>`
that displace a different non-empty owner append that outgoing id to
`metrics_sessions` before storing the new id, so a taken-over session stays resolvable
by the exit and close paths. On goals and topics the append is skipped when the stored
value is not a uuid — a display name being rewritten to its id by vault-ui's session
resolve — or when the new value is empty. The append is internal to the session-id
write, not a caller-facing way to write the field.

**The removal is its own verb.** `vault-cli task remove-metrics-session <task-name>
<session-id>` removes **every** entry carrying that id while preserving every other
entry and every other frontmatter key. It cannot be folded into the generic verbs for
the reason the refusal above states: an entry is a map (`session_id` + `started_at`),
while `set` stores a scalar and `add` / `remove` comma-split into a list of scalars, so
every reader discards those shapes. That is why the refusal is absolute and why removal
is a dedicated verb rather than an entry in `knownTaskListFields` — a list field would
admit a shape nothing reads. When the last entry goes the `metrics_sessions` key is
deleted rather than left as an empty list, and a call whose id matches no entry exits
non-zero and writes nothing, so a mistaken id is a visible failure rather than a silent
no-op. The verb writes only the task file, takes no clock, and never touches
`claude_session_id`; the id write stays `task set`.

**Per-entry removal is what the shared-session rule requires.** The set of session ids
that collide on a task is read from `claude_session_id` **and** every `metrics_sessions`
id, so clearing the whole field would destroy legitimate runs' entries while a surviving
entry would keep the collision alive. `ClearMetricsSessions`, which fires on task
completion, is therefore not the tool.

**The concurrent-append race is accepted.** Two processes appending to the same task
file are last-write-wins, the same read-modify-write race the existing `work-on` path
has; a lost row is re-appended by re-running the verb. No lock, no re-read and no dedup
were added.

## Why stream-json was rejected

`--output-format stream-json --verbose` would deliver the session id in an init
event within ~1 second, which looks like a faster answer. It was rejected: returning
early from a stream would reintroduce the exact hazard this fix removes, from the
opposite direction — the parent would stop waiting on a live child that the request
context could still kill mid-write. The non-interactive branch waits on the child's
exit, not on a message the child emits — and an init event says only that a session
started, which is exactly the claim that proved untrustworthy.

## Why the TTY branch is untouched

The interactive branch keeps its blocking behaviour and its 5m cap unchanged. On a
TTY caller, turn 2 `syscall.Exec`s `claude --resume` against turn 1's on-disk
result, so the blocking wait is precisely what makes the handoff correct — turn 2
never races a live turn-1 child on the same session transcript.
`scenarios/005-work-on-resume-auto-invokes-subtask.md` regression-locks this path.
The branch is chosen by the `--mode` flag (`auto | interactive | headless`), not by
the tty: `--mode headless` from a real terminal takes the fast path, `--mode
interactive` from a pipe takes the blocking path.

## The fate of --output-format json

`--output-format json` is **kept on both branches**, and on both it is now
load-bearing. The interactive branch validates the blob from `cmd.Output()`. The
non-interactive branch redirects the detached child's stdout to a caller-owned temp
file and validates the same blob after the child exits, through the shared
`validateSessionTurn` helper.

Validation is not optional. `claude` reports a `session_id` even for a turn that did
no work or failed outright, so an unvalidated id would be handed to the operator as
resumable when it is not — the same class of lie this fix exists to remove. The
validation verdict, not the process exit status, is what decides: a turn whose result
is `num_turns: 0` or `is_error: true` is an error, and so is one whose output carries
no valid turn result at its start — no id is persisted in any of those cases. Trailing
bytes after the result are ignored: the first JSON value in the captured output is the
turn result, whatever follows it. The same shared `validateSessionTurn` still serves
both branches.

A temp **file** rather than a pipe is deliberate: the child writes to an inherited fd
with no reader, so there is no pipe-buffer deadlock and no EPIPE if the parent goes
away, and the file is complete once `cmd.Wait()` returns. It is unlinked eagerly, so
no path — including cancel and timeout, where the child still holds the fd — leaves
anything behind. Stderr still goes to `os.DevNull` — which is precisely why the
exit code carries no diagnostic content and is now the fallback signal rather than
the primary one.

## What the turn timeout does and does not cover

On the non-interactive branch `StartSession` blocks on a channel fed by the child's
`Wait`, bounded by `sessionTurnTimeout` (30m, tunable). The bound is a **wait bound,
never a kill**: the child is detached in its own process group and survives expiry —
the parent only stops waiting. `--max-turns` is inert (`maxTurns` is -1), so a
legitimate agentic chain can run for minutes; 30m is roughly 6-10x the observed turn
length, chosen to bound a pathological hang without cutting off normal work.

Expiry and ctx cancellation still return an error and the caller persists nothing —
those two are unchanged. A non-zero child exit is no longer a failure by itself.
Once the child has exited, the captured result is read and validated: the
**validated result outranks the exit code**: when the blob validates, the turn is
a success and the id persists.

Why the exit status is the weaker signal by construction: the child's stderr goes to
`os.DevNull`, so a non-zero exit arrives with no accompanying explanation, while the
result blob is a structured document the code already knows how to validate. Trusting
the opaque signal over the structured one was the inversion. The mirror-image lie
matters too: discarding a session that *can* be resumed costs the whole turn, while
the false positive it was guarding against costs one failed `claude --resume`.

The exit status remains the reason in exactly one case: the output is missing,
unreadable, or not valid turn JSON, so there is no `result` text to surface. When the
blob parses but fails a predicate, the error leads with the child's own `result` text
and names the failed predicate — `claude reported is_error: true`, `claude returned
num_turns: 0`, `claude returned empty session_id`. The compensating clear is
unchanged: it still fires on every error the detached turn returns. Only the
definition of "failed" moved.

**The read is never hoisted above the `select`.** The read lives inside the
child-exited branch. On the timeout and cancellation paths the child is still running,
so any bytes in the output file are partial by definition and must never be validated
as success. This is a regression lock with a unit test behind it, not a stylistic
preference — a future reader who "simplifies" the read out of its branch reintroduces
the bug in a worse form.

This is deliberately **not** an inactivity watchdog — a session that hangs after
starting is left to the Vault UI's existing `claude_session_started` cleanup sweep,
which is out of scope here.

## Failure path

On the **task path** the id is pre-persisted, so a failed spawn runs a compensating
clear: a re-read-modify-write that removes the id and that run's `metrics_sessions`
entry while preserving any frontmatter the child wrote before failing (for example
`phase: planning`). The re-read is load-bearing — clearing from the stale in-memory
copy would revert the child's writes. If the clear itself fails it is logged as a
warning and never masks the original spawn error. The **goal path** persists nothing
on failure and needs no clear.

**Exception — the child is still running.** When the parent merely stopped waiting
(ctx cancelled, e.g. the browser tab closed during a vault-ui Start, or the 30m bound
expired), `StartSession` returns an error wrapping `ErrSessionStillRunning`. The
detached child is alive and owns the id, so the task path skips the compensating clear
and keeps the id and its metrics entry; it still returns the error. Clearing there made
the row look unowned while the session heartbeated, and the flagged-tick opened a
second session on it (observed 2026-12-07). The clear runs only when the child has
exited with a failed turn, or the spawn itself failed.

The persist step itself can also fail — the re-read or the write. When it does, the
caller is handed an **empty** id, never the one it minted. Nothing landed on disk, so
reporting the id would advertise a session the UI cannot resume, which is the same lie
in a different place. The rule is uniform: the id is returned only when it is on disk.

## The per-session lock

Spec 042 closes the last gap the post-exit ordering left open: nothing stopped a
second process from targeting a session id whose transcript was still being
written. Two claude processes working the same session id both append to the single
transcript `~/.claude/projects/<cwd>/<session-id>.jsonl`, and interleaved appends
corrupt the jsonl — silent corruption, not merely a duplicate window: a resumed
session reads garbage mid-line, and the corruption is only noticed later, if at
all. Nothing guarded against it before.

**The invariant.** The per-session lock is held for the whole time a process writes
the transcript. On the spawn path the parent holds it from the start of
`StartSession` until the call returns, released by a deferred unlock on every return
path — clean turn, child exit error, ctx cancel, or the 30m bound. On the interactive
resume path the lock fd survives the `syscall.Exec` into `claude --resume`
(FD_CLOEXEC is cleared on it), so the resumed claude process itself holds the lock
until it exits; a concurrent work-on on the same id is refused for the whole
interactive session, which is exactly the window that matters.

**No stale lock.** The kernel releases the flock when the holding process exits —
normal exit, crash, or SIGKILL — so a re-work-on on the same session id succeeds
immediately afterwards. There are no cleanup sweeps, no compensating clears, and no
lock TTL; the kernel is the only party that ever frees a lock, and it cannot fail to
do so.

**The refusal.** A contended acquire returns `ErrSessionBusy` — a sentinel beside
`ErrStarterUnavailable` in `pkg/ops/errors.go`, wrapped via `github.com/bborbe/errors`
so `errors.Is` works — with a message naming the session id. `task work-on` and
`goal work-on` surface it as a **hard** failure (`Success: false`), never downgraded
to a warning, while the `ErrStarterUnavailable` soft path (warning, exit 0) is
unchanged: a missing starter is an environment quirk, a busy session is a contract
violation. `LOCK_EX|LOCK_NB` means the acquire never blocks and never retries — two
racers collapse to one winner plus one refusal, zero corruption.

**The lock directory.** The default lock directory sits under the user's home, on a
real local persistent filesystem — never tmpfs, never a shared or network mount,
because a lock on a mount cleared on reboot or shared across hosts would reopen the
double-writer window. It is created on demand with owner-only permissions, and the
directory must not be world-writable: an attacker-writable directory would let a local
user pre-hold a lock and DoS work-on on any session id. The lock file itself is empty
— no secret material.

**Lock scope.** The lock covers the launch path only: `StartSession` (both the
interactive and non-interactive branches) and `ResumeSession`. The cached-id
non-interactive re-persist path spawns no writer and takes no lock; liveness gating
there belongs to the vault-ui follow-on, not to the locker.

**The detached-child safety property.** On the spawn path, when the parent stops
waiting — a failed turn, ctx cancel, or the 30m bound — the detached child keeps
running *without* the parent's lock. On the task path the id is pre-persisted, and the
safety argument is layered: during the running window Resume is not offered for a live
turn (the Vault UI resolver fix, shipped separately) and the per-session lock (spec
042) refuses a second writer on the same id, so the child running unlocked is not
targetable; on a failure where the child has exited (or never started) the
compensating clear removes the id, so it cannot stay resumable-looking. On ctx cancel
or the 30m bound the child is alive, so the id is kept (see `## Failure path`). The goal path keeps its post-exit ordering, so there the id is only
on disk once the child has exited.
