---
status: completed
spec: [072-bug-workon-reports-undelivered-stored-answer]
summary: Non-interactive work-on now reports stored answers no delivery arm will reach, keyed off delivery status and bounded by the injected clock, with the interactive path untouched.
execution_id: vault-cli-stored-answer-notice-exec-293-spec-072-non-interactive-delivery-notice
dark-factory-version: v0.198.17
created: "2026-12-02T23:49:28Z"
queued: "2026-12-03T00:03:39Z"
started: "2026-12-03T00:12:35Z"
completed: "2026-12-03T00:16:18Z"
---

# Report an undeliverable stored answer from non-interactive `work-on` (spec 072, prompt 2 of 3)

<summary>
- A non-interactive `task work-on` now tells the operator when a stored answer will never reach the session that asked, instead of printing success and exiting silently.
- It reports a failed delivery attempt, and a never-attempted or held answer only once the five-minute delivery bound has passed.
- It stays silent for delivered answers, for the ~2s retrying window, for pre-trail unknowns, and for an open held card that has not been answered yet.
- A store outage never fails `work-on`: a read error becomes a warning, and a missing reader is simply skipped.
- The interactive resume path is untouched — it keeps injecting the answer inline exactly as before.
- The check reads the current status once; it never polls or waits for delivery.
</summary>

<objective>
On the branch where `work-on` does not resume a session interactively, surface any stored answer that no delivery arm will reach — keyed off the recorded delivery status and bounded in time — without changing the interactive path, the first-unconsumed read, or `work-on`'s success/failure contract.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read these files fully before changing anything:

- `pkg/ops/workon.go` — the whole file. The change lands in `Execute`'s tail and in two new helpers beside it. Note:
  - `Execute` ends with the interactive branch (`if isInteractive && resumer != nil && sessionID != ""` → `resumeInteractive`) and then `return successResult(task, vaultName, warnings, sessionID), nil`.
  - `resumeInteractive` is the interactive injection path; it must not change.
  - `w.currentDateTime` is the injected clock (`libtime.CurrentDateTime`, `Now() libtime.DateTime`) — use it for the bound, never `time.Now()`.
  - `w.answerReader` is `attention.StoredAnswerReader`, already injected through `NewWorkOnOperation`; no constructor change is needed.
- `pkg/attention/reader.go` — after prompt 1 it carries `DeliveryBound`, `DeliveryStatus`, `ItemState`, `AnsweredItem`, and `FindAnswered(ctx, sessionID) ([]AnsweredItem, error)`. Read those declarations before using them.
- `pkg/ops/attention_reader_fakes_test.go` — `fakeStoredAnswerReader` (extend it here) and `noopStoredAnswerReader`.
- `pkg/ops/workon_stored_answer_test.go` — the harness pattern to copy: mock storage, `libtime.NewCurrentDateTime()` with `SetNow`, `ops.NewWorkOnOperation(...)`, and `Execute(ctx, vaultPath, "my-task", "user@example.com", "test-vault", isInteractive, vaultPath, &testVault)`. Note it drives the interactive path; your new file drives the non-interactive one.
- `pkg/ops/complete.go` — `MutationResult` (the `Warnings []string` field the CLI prints as `⚠️  …`).
- `specs/in-progress/072-bug-workon-reports-undelivered-stored-answer.md` — § Desired Behavior, § Acceptance Criteria AC1–AC6 and AC9, § Failure Modes.

Why the rules are what they are (do not re-derive; these are the spec's):
- `retrying` is the normal state for ~2s before the watcher delivers — warning on it would fire on the happy path.
- `pre_trail_unknown` means unknown fate, not known loss; its `answered_at` always predates the delivery-trail epoch, so warning on it would warn forever.
- `held` is written in two shapes — an open gate an arm declined, and a close backfill on an answered card — and the store derives it without comparing `answered_at`, so an open card answered a moment ago also reads `held`. Hence: report `held` only when the card is closed, or when `answered_at` is past the bound.
- The history walk is newest-first and there is no batch attempt endpoint, so the read is bounded to the session's most recent answered items (prompt 1's `answeredScanLimit`).

Coding-plugin docs (in-container paths):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega, external test package `ops_test`, `DescribeTable`.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — never `fmt.Errorf`; this change adds no new error return.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-precommit.md` — funlen / nestif / gocognit limits; keep `Execute` from growing past them by putting the logic in helpers.
</context>

<requirements>

## 1. Wire the notice into the non-interactive branch of `Execute`

In `pkg/ops/workon.go`, between the interactive branch and the existing final `return successResult(task, vaultName, warnings, sessionID), nil`, insert only:

```go
if !isInteractive {
	warnings = w.appendDeliveryNotices(ctx, sessionID, warnings)
}
```

Leave the existing `return successResult(...)` line in place and unchanged — do not add a second return. Do not move, alter, or wrap the interactive branch. Do not call the notice when `isInteractive` is true — including the `isInteractive && (resumer == nil || sessionID == "")` case that falls through to `successResult`.

## 2. Add the best-effort reader call

```go
// appendDeliveryNotices reports any stored answer that no delivery arm will reach.
//
// Best-effort on purpose: a store outage must never turn work-on into a failure, so
// a read error is recorded as a warning and the run continues. The check reads the
// current status once — it never polls or waits for delivery.
func (w *workOnOperation) appendDeliveryNotices(
	ctx context.Context,
	sessionID string,
	warnings []string,
) []string {
	if w.answerReader == nil || sessionID == "" {
		return warnings
	}
	items, err := w.answerReader.FindAnswered(ctx, sessionID)
	if err != nil {
		warning := fmt.Sprintf("failed to read stored answer: %v", err)
		slog.Warn("workon warning", "warning", warning)
		return append(warnings, warning)
	}
	for _, notice := range deliveryNotices(items, w.currentDateTime.Now()) {
		slog.Warn("workon warning", "warning", notice)
		warnings = append(warnings, notice)
	}
	return warnings
}
```

The error wording `failed to read stored answer: %v` matches the existing interactive call site's warning; keep it identical.

## 3. Add the pure decision functions

```go
// deliveryNotices returns one warning per answered item that no delivery arm will
// reach: a failed attempt, or a never_attempted / held item past the delivery bound.
// Delivered, retrying and pre_trail_unknown items are silent — retrying is the
// normal state for ~2s before the watcher delivers, and pre_trail_unknown is
// unknown fate, not known loss.
func deliveryNotices(items []attention.AnsweredItem, now libtime.DateTime) []string {
	notices := make([]string, 0, len(items))
	for _, item := range items {
		if !answerWillBeLost(item, now) {
			continue
		}
		notices = append(notices, fmt.Sprintf(
			"stored answer %s was not delivered (delivery status %s): the session that asked will not see it — the task may re-ask the question",
			item.ItemID, item.Status,
		))
	}
	return notices
}

// answerWillBeLost reports whether the item's stored delivery state says no arm
// will reach the session.
//
// held is reported only outside the pre-answer window: the store writes held both
// on an open gate an arm declined and as a close backfill on an answered card, and
// deriveDeliveryReport does not compare answered_at, so a card answered a moment
// ago also reads held.
func answerWillBeLost(item attention.AnsweredItem, now libtime.DateTime) bool {
	switch item.Status {
	case attention.DeliveryStatusFailed:
		return true
	case attention.DeliveryStatusNeverAttempted:
		return answeredPastBound(item.AnsweredAt, now)
	case attention.DeliveryStatusHeld:
		return item.State == attention.ItemStateClosed ||
			answeredPastBound(item.AnsweredAt, now)
	default:
		return false
	}
}

// answeredPastBound reports whether the answer was recorded longer than
// attention.DeliveryBound ago. A missing or zero timestamp is not "past": with no
// time to bound against, staying silent is the safe answer.
func answeredPastBound(answeredAt *libtime.DateTime, now libtime.DateTime) bool {
	if answeredAt == nil || answeredAt.Time().IsZero() {
		return false
	}
	return now.Sub(*answeredAt).Duration() > attention.DeliveryBound
}
```

`now.Sub(*answeredAt)` returns `libtime.Duration` (the `DateTime.Sub(HasTime)` method); `.Duration()` yields the stdlib `time.Duration` that `DeliveryBound` is. Do not hand-roll the subtraction with `time.Since` or `time.Now()`.

## 4. Extend the test double

In `pkg/ops/attention_reader_fakes_test.go`, extend `fakeStoredAnswerReader` with:

```go
answered          []attention.AnsweredItem
answeredErr       error
answeredSessionID string
```

and implement:

```go
func (f *fakeStoredAnswerReader) FindAnswered(
	_ context.Context,
	sessionID string,
) ([]attention.AnsweredItem, error) {
	f.answeredSessionID = sessionID
	return f.answered, f.answeredErr
}
```

Keep the existing `FindUnconsumed` implementation and its `answer` / `err` fields untouched — the interactive specs depend on them, and `err` must not leak into `FindAnswered`.

## 5. New test file `pkg/ops/workon_delivery_notice_test.go`

Package `ops_test`, Ginkgo v2. Do not modify `workon_stored_answer_test.go` in this prompt.

Harness:

- `now := time.Date(2026, 3, 3, 12, 0, 0, 0, time.UTC)`; `currentDateTime := libtime.NewCurrentDateTime()`; `currentDateTime.SetNow(libtime.DateTime(now))`.
- Mock `TaskStorage`, `DailyNoteStorage`, `ClaudeSessionStarter`, `ClaudeResumer` exactly as `workon_stored_answer_test.go` does; the task is `domain.NewTask(map[string]any{"status": "in_progress"}, domain.FileMetadata{Name: "my-task", FilePath: "/vault/tasks/my-task.md"}, domain.Content(""))` — no `phase` key, so the approval gate does not refuse it.
- A closure `executeWorkOn(reader attention.StoredAnswerReader) (ops.MutationResult, error)` that builds `ops.NewWorkOnOperation(mockTaskStorage, mockDailyNoteStorage, nil, currentDateTime, func() string { return pinnedSessionID }, mockStarter, mockResumer, nil, reader)` and calls `Execute(ctx, "/vault", "my-task", "user@example.com", "test-vault", false, "/vault", &testVault)`.
- Build items with small helpers, e.g.:
  - `itemAt(id string, status attention.DeliveryStatus, state attention.ItemState, offset time.Duration) attention.AnsweredItem` returning `attention.AnsweredItem{ItemID: id, Status: status, State: state, AnsweredAt: libtime.DateTime(now.Add(offset)).Ptr()}`;
  - `itemNoTime(id string, status attention.DeliveryStatus, state attention.ItemState) attention.AnsweredItem` with `AnsweredAt: nil`.

`DescribeTable("delivery notice decision", ...)` with `items []attention.AnsweredItem`, `want []string`, `unwanted []string`; the body asserts `err` nil, `result.Success` true, then every `want` substring is in `strings.Join(result.Warnings, "\n")` and every `unwanted` is not.

Entries (each maps to a spec AC — keep the labels):

1. `failed is reported` — one item, status `failed`, state `answered`, answered 1m ago → want `"was not delivered"` and the item id. (AC1)
2. `never_attempted past the bound is reported` — answered 10m ago → want the id. (AC2 outside)
3. `never_attempted inside the bound is silent` — answered 1m ago → unwanted `"was not delivered"`. (AC2 inside)
4. `never_attempted with no answered_at is silent` — nil `AnsweredAt` → unwanted `"was not delivered"`.
5. `pre_trail_unknown is silent` — answered 100 days ago → unwanted `"was not delivered"`. (AC3)
6. `retrying is silent` — answered 1m ago → unwanted `"was not delivered"`. (AC4)
7. `delivered is silent` — answered 1m ago → unwanted `"was not delivered"`. (AC4)
8. `held open and unanswered is silent` — state `open`, nil `AnsweredAt` → unwanted `"was not delivered"`. (AC5)
9. `held closed inside the bound is reported` — state `closed`, answered 1m ago → want the id. (AC5; this is the fixture that fails if the implementation ignores `state`)
10. `held open past the bound is reported` — state `open`, answered 10m ago → want the id. (AC5)
11. `a recent retrying item does not mask an older failed one` — two items, `item-retrying` (status `retrying`, answered 1m ago) then `item-failed` (status `failed`, answered 30m ago) → want `"item-failed"`, unwanted `"item-retrying"`. (AC6)

Separate `It`s (not table entries):

- `with a reader error`: `reader = &fakeStoredAnswerReader{answeredErr: stderrors.New("store down")}`; assert `err` nil, `result.Success` true, warnings contain `"failed to read stored answer"` and `"store down"`, and do **not** contain `"was not delivered"`. (AC9)
- `with a nil reader`: `executeWorkOn(nil)`; assert `err` nil, `result.Success` true, `result.Warnings` empty. (AC9)
- `keys the read by the session id`: build `fake := &fakeStoredAnswerReader{answered: []attention.AnsweredItem{itemAt("item-1", attention.DeliveryStatusFailed, attention.ItemStateAnswered, -time.Minute)}}`, pass `fake` to `executeWorkOn`, then assert `fake.answeredSessionID == pinnedSessionID`.

Do not assert on `slog` output; warnings on the result are the contract.

## 6. Do not touch

- `resumeInteractive`, `storedAnswerBlock`, `FindUnconsumed`, `pkg/attention/reader.go`.
- `pkg/cli/cli.go` — `formatWorkOnResult` already prints each `Warnings` entry as `⚠️  …`; no CLI change is needed.
- `goal work-on` / `topic work-on` (`goal_workon.go`, `topic_workon.go`) — they carry no answer reader and are out of scope.
- `CHANGELOG.md` — do not add an entry here even though the project DoD (`docs/dod.md`) asks for one. Prompt 3 owns the single `## Unreleased` section; creating it early makes prompt 3's `grep -c '^## Unreleased' → 1` read `2`.
</requirements>

<constraints>
- `.git` is masked in this container (`workflow: worktree`). Do not run any `git` command.
- Pass `ROOTDIR=/workspace` on every `make` invocation — repo convention, matching every sibling prompt. (The `Makefile` does not currently read it; keep the form rather than "simplifying" it away.)
- The check must not block: no polling loop, no wait for delivery, one status read per item at most.
- A store outage must never turn `work-on` into a failure, headless or not: reader error → warning, `Success` true, `err` nil.
- `--mode` resolution, the starter path, `sessionPair`, and `resumeInteractive`'s behaviour are unchanged.
- The delivery notice must be a `Warnings` entry, not a new `MutationResult` field and not a new `Success: false` path.
- `FindUnconsumed` and its call site are untouched; the notice uses the new `FindAnswered` only.
- No new dependencies. `fmt`, `log/slog`, `strings` are already imported in `workon.go`; do not add an unused import.
- Do not use `time.Now()` for the bound — use `w.currentDateTime.Now()` so the tests' pinned clock controls the window.
</constraints>

<verification>

FOCUSED RUN — the whole decision matrix must pass:

```
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus='delivery notice' -ginkgo.v
```

⚠️ **A focus that matches only part of the block exits 0 and reads as a pass.** Wrap the table *and* every standalone `It` (reader error, nil reader, session-id keying, interactive fall-through) in a single `Describe("WorkOnOperation delivery notice", …)` so the focus reaches all of them, then assert the run did not silently skip any: the output must contain a `Ran N of M Specs` line with **N equal to M**. A smaller N means the focus matched some nodes and skipped others, which is a failure, not a pass. The output must also name every entry listed above and each of the standalone `It`s.

INTERACTIVE PATH UNCHANGED — the existing stored-answer specs still pass:

```
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus='stored answer surfacing' -ginkgo.v
```

WIRING PRESENT:

```
grep -c 'appendDeliveryNotices' pkg/ops/workon.go
```

must print a non-zero count.

FULL GATE:

```
ROOTDIR=/workspace make precommit
```

must exit 0. If it fails, fix the failing target named in the output (`ensure`, `format`, `generate`, `test`, `lint`, `vet`, `vulncheck`, `osv-scanner`, `trivy`, `check-changelog`, `addlicense`) and re-run only that target, then `make precommit` once more. A non-zero `make precommit` is a failure, never a pass.

</verification>

<!--
Reviewer notes (resolved here, not asked):

1. The spec's Suggested Decomposition puts the full status matrix in prompt 3. It is placed here instead, with the implementation it exercises: shipping the decision logic untested until a later prompt is the failure mode AC4 exists to prevent, and prompt 3 then carries the integration test (AC1) and the real-reader interactive cases (AC10) without duplicating the matrix.
2. The notice is a `Warnings` entry (spec Open Question 1's default): `formatWorkOnResult` already prints each warning as `⚠️  …`, so no CLI change is needed and the caller cannot mistake it for success.
3. Reported every run until acted on (spec Open Question 2's default): there is no "seen" marker, `failed` items are rare and terminal, and a per-run notice is consistent with the existing warning channel.
-->
