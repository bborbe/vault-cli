---
status: verifying
tags:
    - dark-factory
    - spec
approved: "2026-12-02T23:45:59Z"
generating: "2026-12-03T00:01:37Z"
prompted: "2026-12-03T00:01:37Z"
verifying: "2026-12-04T13:43:54Z"
branch: dark-factory/bug-workon-reports-undelivered-stored-answer
---

## Report a stored answer no delivery arm will reach

## Summary

- A stored answer that no delivery arm can reach is currently lost with no signal: `work-on` prints success and exits 0, and the operator's decision never arrives. The arms honour "an answer always reaches the session that asked" when they run; the gap is the case where none does.
- The distinction the fix needs is already recorded by the store, so this is not a liveness probe: the delivery attempt's own status says whether an arm gave up (`failed`), is still trying (`retrying`), declined on purpose (`held`), or never looked (`never_attempted`).
- `work-on` reports the lost cases and stays silent for the rest, including the ~2 s `retrying` window that a naive "is anything unconsumed" check would fire on.
- The notice is emitted on the **non-interactive** path, which is where the bug reproduces — not only inside `resumeInteractive`, which headless runs never reach.
- A new status-aware read supplies what the notice needs, leaving `FindUnconsumed` and the interactive injection path untouched.

## Problem

`An Answer Always Reaches the Session That Asked` exists so an answer arriving after its asker has exited is not lost. Two mechanisms serve it: `resumeInteractive` injects a stored answer inline on an interactive resume, and the attention watcher's headless arm carries the same answer into a pane-less session. Both work.

Neither covers the case where no arm runs at all. When the watcher is down, or the session never comes up, the answer sits in the store undelivered and nothing says so. `vault-cli task work-on` prints `✅ Now working on: …` and exits 0. The worker, on its next turn, asks the identical question — the exact failure `HeadlessAnswerDeliverer`'s own doc comment describes for the pane path.

**The naive fix is wrong, and this spec exists because of it.** The obvious change — "if a stored answer is unconsumed, warn" — was drafted and rejected. `FindUnconsumed` (`pkg/attention/reader.go`) returns the first answered item whose attempt is not `delivered`; that includes `retrying`, which is the normal state for ~2 s before the watcher delivers. A warning on that predicate fires on the happy path and makes "an answer is waiting" and "no answer" *less* distinguishable, not more. `prompts/ideas/workon-stored-answer-skip-notice.md` in this worktree is that rejected draft — parked at `status: idea` under a REJECTED header, out of the approval inbox, kept as evidence.

The distinction is already in the data. `attention-controller`'s `pkg/delivery-attempt.go` defines four outcomes an arm can write — `delivered`, `failed`, `held`, `retried` — and derives `never_attempted` and `pre_trail_unknown` at read time. Its comments draw the line exactly where this fix needs it:

- `retried` — "an arm that RAN and could not reach the session yet — still trying … It is NOT `failed`. A busy composer is a transient the arm itself retries, and recording it failed would paint the undeliverable marker on a card that delivers a moment later."
- `failed` — "the operator's cue that the answer did not arrive and someone should look."
- `held` — an arm that saw the gate and deliberately declined, "neither of the other two, and collapsing it into either is the defect it exists to prevent."
- `never_attempted` — nobody was present to write it, so it is derived: no arm ever looked.

So "the arm is there but slow" (`retrying`) and "no arm will reach it" (`failed`) are different stored values. Only `never_attempted` is genuinely ambiguous at read time, because it is also the state of an answer that arrived a moment ago — and that one is resolved by time, not by probing.

## Reproduction

Store state is the input; the reproduction is a read, not a race.

1. A task whose `claude_session_id` names a session that has exited.
2. An answered, text-carrying attention item keyed to that session id, whose delivery attempt reads `failed`.
3. `vault-cli task work-on "<task>" --mode headless` from a non-TTY shell.

Observed: `✅ Now working on: …` on stdout, exit 0, and no mention of the item. The answer is never surfaced and nothing records that it was not.

The same run against an item whose attempt reads `retrying` is **not** a reproduction — the watcher delivers it within ~2 s and the silence is correct. This is why the fix keys off the attempt status rather than the item's existence.

## Expected vs Actual

- **Expected:** a stored answer whose attempt is `failed`, or `never_attempted` past the delivery bound, is reported by `work-on` — the operator learns the decision did not arrive.
- **Actual:** `work-on` reports success and says nothing, so the answer is lost silently and the worker re-asks.

## Why this is a bug

The documented guarantee is that an answer reaches the session that asked. The `attention` package comment states the intent directly: "A card whose answer exists but was never delivered is an answer the worker never saw; re-surfacing it on the next resume is what lets the task continue instead of asking the same question again." The read half honours that only for the inline-injection path, and the store's own `failed` outcome exists as "the operator's cue that the answer did not arrive" — a cue nothing currently raises.

## Assumptions

Verified against source on 2026-12-03; recorded so the prompt-creator does not re-derive them.

- The `/api/1.0/attention/{item_id}/attempt` endpoint returns the **derived** status, including `never_attempted` and `pre_trail_unknown`, and does not 404 for an item with no attempt (`attention-store-attempt.go:290-318`).
- `answered_at` is present on the history wire (`attention-store-history-page.go:226`; `attention-item.go:201`, `*libtime.DateTime` with `json:"answered_at,omitempty"`).
- An item with no answer text is skipped by the reader (`reader.go:142-145`), so an open card carrying no answer is naturally silent. ⚠️ Not every open `held` card is answerless — a `menu-answer` held card ("answer hidden — handled elsewhere") can carry one — so AC5's `state`/bound rule, not the absence of text alone, is what keeps the pre-answer window silent.
- `AttentionDeliveryBound` is `5 * time.Minute` (`attention-watcher-job.go:65`).

## Goal

`vault-cli task work-on` reports a stored answer that no delivery arm will reach, keyed off the store's recorded delivery status and bounded in time, on the non-interactive path where the bug reproduces.

## Desired Behavior

1. A non-interactive `work-on` reports a stored answer whose attempt reads `failed`.
2. It reports a `never_attempted` answer only once the delivery bound has elapsed since `answered_at`.
3. It reports a `held` answer only when the card is **closed**, or when `answered_at` is past the bound — never in the pre-answer window.
4. It stays silent for `delivered`, `retrying`, `pre_trail_unknown`, and a `held` **open** card carrying no answer.
5. The interactive path is unchanged: `resumeInteractive` still injects `storedAnswerBlock`.

## Acceptance Criteria

- [ ] **AC1 — `failed` is reported on the non-interactive path.** `work-on --mode headless` against a task carrying a `claude_session_id` and a fake store whose attempt reads `failed` prints the warning on stdout and exits 0. — evidence: an integration test driving the cached-session path (no Claude spawn), asserting `⚠️` plus the item id in the output.
- [ ] **AC2 — `never_attempted` is reported only past the bound.** An item whose attempt is `never_attempted` produces the warning **only** when `answered_at` is older than the delivery bound. Inside the bound it produces nothing. — evidence: table test with a controllable clock, two cases (inside / outside), asserting presence and absence.
- [ ] **AC3 — `pre_trail_unknown` is silent.** It means "unknown fate", not "known lost", and its `answered_at` always predates `DeliveryTrailEpoch` (2026-09-29), so treating it as `never_attempted` would warn on every run forever. — evidence: table test asserting absence.
- [ ] **AC4 — `retrying` and `delivered` are silent.** — evidence: table test over both statuses asserting absence. This is the happy-path guard: it must fail if the check keys on `FindUnconsumed`'s non-nil result.
- [ ] **AC5 — `held` is reported only outside the pre-answer window.** ⚠️ The store writes `held` in two shapes: on an open gate an arm declined to auto-answer, and as a close backfill on an answered card. `deriveDeliveryReport` returns `held` without comparing `answered_at`, so a card answered a moment ago still reads `held` — reporting it then is the same happy-path false positive AC4 guards against. Report `held` only when the card is **closed**, or when `answered_at` is past the delivery bound; stay silent on an open, unanswered card. — evidence: three table cases — open+unanswered → silent; **closed with `answered_at` inside the bound** → reported; open+answered past the bound → reported. ⚠️ The closed fixture must carry a recent `answered_at`, or an implementation that never reads `state` passes the case and AC7's `state` field goes unused.
- [ ] **AC6 — every answered item is scanned, not just the first.** A recent `retrying` item must not mask an older `failed` one for the same session. — evidence: table test with two items, asserting the `failed` one is reported. ⚠️ The history walk is newest-first and there is no batch attempt endpoint, so this costs one `GET /attempt` per answered item; bound the scan (e.g. the session's most recent N) and say so in the implementation.
- [ ] **AC7 — the read carries what AC1–AC6 need.** The status-aware read exposes `status` (from `GET /attempt`) plus `answered_at` and `state` (both from the history item). `state` is a four-value enum — `open`, `awaiting_evidence`, `answered`, `closed` — not a boolean, so model it as the enum the store emits. `status` and `answered_at` alone cannot satisfy AC5. — evidence: a decode test asserting all three are populated from the wire shapes, covering at least one non-`open`, non-`closed` state.
- [ ] **AC8 — the bound is named and pinned.** The delivery bound is a single named constant with a comment naming its source (`attention-controller`'s `AttentionDeliveryBound`, itself an alias of `AttentionDeliveryRetryBackoff`), and a test asserts its value is 5 minutes so cross-repo drift is caught. — evidence: `grep` finds exactly one declaration; a unit test asserts the value.
- [ ] **AC9 — no reader is not a failure.** With `answerReader == nil`, or on a reader error, `work-on` behaves exactly as today: no delivery warning, `Success` true, and a read failure reported as a warning rather than a failed result — matching the existing call site's "a store outage must never block a resume". — evidence: two unit tests.
- [ ] **AC10 — the interactive path is unchanged, verified against the real reader.** `FindUnconsumed` is untouched and `resumeInteractive` still injects `storedAnswerBlock`. The existing test fakes the reader, so it cannot catch a reader-semantics regression: add cases wiring the **real** `httpStoredAnswerReader` against an `httptest` store, asserting the interactive path still injects for a `never_attempted`-within-bound item and for a `retrying` item. — evidence: the existing test unchanged, plus those two real-reader cases.

## Non-goals

- Injecting `storedAnswerBlock` on the non-interactive path — the watcher's headless arm is the delivery mechanism, and duplicating it inline was the rejected first design.
- The `FindUnconsumed`-only notice (warn whenever anything is unconsumed, no status discrimination, no time bound) — that is the rejected draft at `prompts/ideas/workon-stored-answer-skip-notice.md`.
- Any behaviour change on the interactive path.
- `goal work-on` and `topic work-on` — they carry no `answerReader`, so there is no delivery path to report on.
- Changing where the answer is stored or how it is keyed.
- Changing `--mode` resolution.

## Failure Modes

| Trigger | Expected behavior | Recovery | Guard |
|---|---|---|---|
| Check keys on `FindUnconsumed`'s non-nil result | Warns on the ~2 s happy path | Harmless but noisy; revert the branch | AC4 — `retrying` must be silent |
| No time bound on `never_attempted` | Warns the instant an answer is stored | Same | AC2 — inside-the-bound case |
| `pre_trail_unknown` treated as lost | Warns on every run forever | Same, and it never clears | AC3 |
| `held` treated as uniformly silent | Misses a closed-with-no-delivery answer | The answer stays lost; no signal | AC5 |
| `held` reported on the pre-answer window | False positive on a delivering card | Same as row 1 | AC5 — closed fixture with a recent `answered_at` |
| Only the first answered item read | A recent `retrying` masks an older `failed` | The older answer stays lost | AC6 |
| Check placed only in `resumeInteractive` | Headless runs never reach it; bug unfixed | Bug ships unfixed while every unit test passes | AC1 |
| Reader error treated as failure | A store outage breaks `work-on` | Users lose work-on entirely | AC9 |
| Bound duplicated without a drift guard | vault-cli's value silently diverges | Wrong window; warns early or late | AC8 |

## Verification

`workflow: worktree` masks `.git`, which empties `ROOTDIR`, so pass it explicitly on every `make` call.

Unit gate:

- `ROOTDIR=/workspace make precommit` → exit 0
- `ROOTDIR=/workspace make test` → exit 0
- `grep -cE '^\s*DeliveryBound\s*=' pkg/attention/reader.go` → exactly 1
- `grep -c '^## Unreleased' CHANGELOG.md` → exactly 1 (the section does not exist today; the prompt creates it)

Runtime replay — `docs/bug-workflow.md` requires the reproduction to be replayed, not merely unit-tested:

1. Start an `httptest` store, or point `ATTENTION_STORE_URL` at a stub, that serves `GET /api/1.0/attention/history` with one answered item for the task's `claude_session_id` and `GET /api/1.0/attention/{id}/attempt` returning `{"status":"failed"}`.
2. Build the binary and run `vault-cli task work-on "<task>" --mode headless` from a non-TTY shell.
3. Expected: `⚠️` plus the item id on stdout, exit 0. Repeat with the attempt at `retrying` — expected: no `⚠️`, exit 0.

## Suggested Decomposition

| # | Prompt focus | Covers ACs | Depends on |
|---|---|---|---|
| 1 | Status-aware read: a new method returning the session's answered items with `status`, `answered_at`, `state`; the named bound constant; decode tests. `FindUnconsumed` untouched. | AC7, AC8 | — |
| 2 | Non-interactive call site in `Execute` emitting the warning under the status/time rules | AC1–AC6, AC9 | 1 |
| 3 | Full status matrix, the headless integration test, the two real-reader interactive cases, and a new `## Unreleased` section in `CHANGELOG.md` | AC10, Verification | 1, 2 |

## Constraints

- The check must not block: no polling loop, no wait for delivery. It reads the current status once and reports.
- A store outage must never turn `work-on` into a failure, headless or not.
- `--mode` resolution, the starter path, `sessionPair`, and `resumeInteractive`'s behaviour are unchanged.
- `FindUnconsumed` and its call site in `resumeInteractive` are untouched. The notice uses a **new** status-aware read and lives on the non-interactive branch, so the two paths cannot interfere — and a reader-semantics change cannot silently break inline injection.
- Where the answer is stored and how it is keyed are unchanged.

## Do-Nothing Option

The bug persists: an answer whose delivery arm never ran is lost silently, and the worker re-asks the question the operator already answered. Cost is bounded and recurring — one re-asked decision per lost card — and it is exactly the class `An Answer Always Reaches the Session That Asked` exists to close, so leaving it is a deliberate acceptance of a known hole in that guarantee rather than a deferral.

## Open Questions

1. Does the notice belong on `MutationResult.Warnings` (printed as `⚠️  …` by `formatWorkOnResult`) or as its own `MutationResult` field the caller can distinguish? Default: warnings — smaller, already surfaced.
2. Should a lost answer be reported once per item or every run until acted on? There is no "seen" marker today. Default: every run, consistent with the existing warning channel; note that `failed` items are rare and terminal.
