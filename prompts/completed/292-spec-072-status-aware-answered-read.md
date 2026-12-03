---
status: completed
spec: [072-bug-workon-reports-undelivered-stored-answer]
summary: Added status-aware FindAnswered read, DeliveryBound constant, status/state enums, wire fields, and tests to pkg/attention; extended the pkg/ops test doubles.
execution_id: vault-cli-stored-answer-notice-exec-292-spec-072-status-aware-answered-read
dark-factory-version: v0.198.17
created: "2026-12-02T23:49:28Z"
queued: "2026-12-03T00:03:39Z"
started: "2026-12-03T00:06:06Z"
completed: "2026-12-03T00:12:24Z"
---

# Add the status-aware read of a session's answered items (spec 072, prompt 1 of 3)

<summary>
- The attention reader gains a second read: every answered item for a session, together with the delivery status the store recorded for it, when it was answered, and its card state.
- The existing read that finds the first unconsumed answer is untouched, so inline injection on an interactive resume behaves exactly as before.
- The five-minute delivery bound becomes one named constant in the reader package, pinned by a test so a value drifting in the attention-controller cannot silently change what counts as lost.
- The new read is bounded: it looks at the session's most recent answered items only, so one attempt lookup per item cannot grow without limit.
- The status value set is modelled as an enum matching the store's own vocabulary, and the card state as the four-value enum the store emits, not a boolean.
- The test doubles in the work-on package are extended so the whole tree still compiles; nothing about the work-on behaviour changes in this prompt.
</summary>

<objective>
Give the work-on command a status-aware read it can reason about: the session's answered items with their recorded delivery status, answer time, and card state, plus a single pinned constant for the delivery bound. The existing first-unconsumed read and its call site stay untouched.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read these files fully before changing anything:

- `pkg/attention/reader.go` — the whole file. It holds the existing `StoredAnswerReader` interface, `FindUnconsumed`, the `item` wire struct, the `deliveryReport` wire struct, `isDelivered`, and the `answerText` helper. The new read lives beside them; none of the existing functions change.
- `pkg/attention/reader_test.go` — the whole file. Note the `testStore` / `newTestStore` / `historyItem` / `mustJSON` helpers and the existing `DescribeTable("delivery status handling", ...)`; the new specs follow the same shape.
- `pkg/ops/attention_reader_fakes_test.go` — the two hand-written test doubles (`noopStoredAnswerReader`, `fakeStoredAnswerReader`). They implement `attention.StoredAnswerReader`; extending the interface without extending them breaks compilation of `./pkg/ops`.
- `specs/in-progress/072-bug-workon-reports-undelivered-stored-answer.md` — § Assumptions (wire shapes, verified 2026-12-03), § Acceptance Criteria AC7 and AC8, § Constraints.

Wire shapes, already verified against the attention-controller source — do not re-derive them:

- `GET /api/1.0/attention/history?producer_id=<session>&limit=1000&offset=<n>` returns a JSON array, newest first, of items carrying at least `item_id`, `producer_id`, `state`, `answered_at`, `answer`, `answers`.
- `state` is a four-value enum: `open`, `awaiting_evidence`, `answered`, `closed`.
- `answered_at` is an RFC3339 timestamp (`*libtime.DateTime`, `json:"answered_at,omitempty"`).
- `GET /api/1.0/attention/{item_id}/attempt` returns the derived status and does **not** 404 for an item with no attempt; a 404 means the item vanished between the two reads.
- Statuses an arm writes: `delivered`, `failed`, `held`, `retried` (read back as `retrying`). Statuses derived at read time: `never_attempted`, `pre_trail_unknown`.

Coding-plugin docs (in-container paths):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega, external test package `attention_test`.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-enum-type-pattern.md` — the string-enum type with named constants this repo uses.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md` — `errors.Wrap(ctx, ...)` / `errors.Errorf(ctx, ...)` from `github.com/bborbe/errors`; never `fmt.Errorf`.
</context>

<requirements>

## 1. Add the delivery-bound constant to `pkg/attention/reader.go`

Add stdlib `"time"` and `libtime "github.com/bborbe/time"` to the imports.

Below the existing `deliveredStatus` constant, add ONE `const` block holding both bounds:

```go
const (
	// DeliveryBound is how long after an answer was stored a delivery arm is still
	// expected to reach the session. It mirrors attention-controller's
	// AttentionDeliveryBound (itself an alias of AttentionDeliveryRetryBackoff);
	// past it, a never_attempted or held answer is treated as one no arm will reach.
	// Pinned by a test so cross-repo drift is caught.
	DeliveryBound = 5 * time.Minute

	// answeredScanLimit caps how many of a session's most recent answered items the
	// status-aware read inspects. Each answered item costs one GET /attempt and
	// there is no batch endpoint, so the walk is bounded rather than exhaustive.
	answeredScanLimit = 20
)
```

The indented form is load-bearing: a later verification greps `^\s*DeliveryBound\s*=` in this file and requires exactly one match, which a `const DeliveryBound = …` one-liner would NOT satisfy. Do not put `DeliveryBound` in a different file, and do not add a second declaration anywhere. A test asserts the value.

## 2. Model the status and state vocabularies

In `pkg/attention/reader.go` add:

```go
// DeliveryStatus is the derived delivery status of an attention item's attempt,
// as returned by GET /api/1.0/attention/{item_id}/attempt.
type DeliveryStatus string

const (
	// DeliveryStatusDelivered means an arm carried the answer to the session.
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	// DeliveryStatusFailed means an arm ran and gave up: the operator's cue that
	// the answer did not arrive.
	DeliveryStatusFailed DeliveryStatus = "failed"
	// DeliveryStatusHeld means an arm saw the gate and deliberately declined.
	DeliveryStatusHeld DeliveryStatus = "held"
	// DeliveryStatusRetrying means an arm ran and could not reach the session yet
	// but is still trying; it is not a failure.
	DeliveryStatusRetrying DeliveryStatus = "retrying"
	// DeliveryStatusNeverAttempted means no arm ever looked at the item.
	DeliveryStatusNeverAttempted DeliveryStatus = "never_attempted"
	// DeliveryStatusPreTrailUnknown means the item predates the delivery trail, so
	// its fate is unknown — not known lost.
	DeliveryStatusPreTrailUnknown DeliveryStatus = "pre_trail_unknown"
)

// ItemState is the attention item's lifecycle state, as carried by the history wire.
type ItemState string

const (
	// ItemStateOpen is a card awaiting an answer.
	ItemStateOpen ItemState = "open"
	// ItemStateAwaitingEvidence is a card whose answer is still being completed.
	ItemStateAwaitingEvidence ItemState = "awaiting_evidence"
	// ItemStateAnswered is a card carrying an answer.
	ItemStateAnswered ItemState = "answered"
	// ItemStateClosed is a card that was closed.
	ItemStateClosed ItemState = "closed"
)
```

## 3. Add the value type and the interface method

```go
// AnsweredItem is one answered attention item for a session, with the delivery
// status and timing the caller needs to decide whether any delivery arm will
// reach the session that asked.
type AnsweredItem struct {
	// ItemID identifies the attention item.
	ItemID string
	// Answer is the answer text, already formatted for display. It is used to
	// skip answerless cards; callers need not print it.
	Answer string
	// Status is the delivery status the store derives for the item.
	Status DeliveryStatus
	// AnsweredAt is when the answer was recorded. Nil when the store carries no
	// answered_at.
	AnsweredAt *libtime.DateTime
	// State is the item's card state.
	State ItemState
}
```

Extend the `StoredAnswerReader` interface with one method, and document why it exists beside `FindUnconsumed`:

```go
// FindAnswered returns the session's most recent answered items (up to
// answeredScanLimit), each with its delivery status, answer time and card state.
//
// It is deliberately not FindUnconsumed: that read answers "is there an answer to
// inject", which must stay untouched, while this one answers "will any delivery
// arm reach this answer". Items that carry no answer text are skipped, matching
// FindUnconsumed.
FindAnswered(ctx context.Context, sessionID string) ([]AnsweredItem, error)
```

## 4. Implement `FindAnswered` on `*httpStoredAnswerReader`

Behaviour, precisely:

1. Walk history pages exactly as `FindUnconsumed` does, by calling the existing `fetchHistory(ctx, sessionID, offset)` — do not add a second history client — and honour `ctx.Done()` at the top of each loop.
2. For each item in document order (newest first): skip when `it.ProducerID != sessionID`; skip when `it.answerText() == ""`.
3. For each remaining item, read its attempt via a new helper (see below). On a 404, skip the item — it vanished between the reads, which is not an error. On any other non-200, return the wrapped error.
4. Append `AnsweredItem{ItemID: it.ItemID, Answer: it.answerText(), Status: status, AnsweredAt: it.AnsweredAt, State: it.State}`.
5. Stop as soon as `len(result) >= answeredScanLimit`, and stop when a page is shorter than `pageLimit`. Return `nil, nil` when nothing matched — a nil slice, not an error.
6. Do not call the attempt endpoint for a skipped item.

Add the helper beside `isDelivered`:

```go
// deliveryStatusOf reads one item's derived delivery status. The second return is
// false when the item vanished (404); that is not an error.
func (r *httpStoredAnswerReader) deliveryStatusOf(
	ctx context.Context,
	itemID string,
) (DeliveryStatus, bool, error)
```

Reuse the existing `deliveryReport` wire struct and the existing URL/escape/client pattern from `isDelivered`; do not duplicate the HTTP boilerplate a third time. Rewrite `isDelivered` to delegate to `deliveryStatusOf`, preserving its observable behaviour exactly:

```go
func (r *httpStoredAnswerReader) isDelivered(ctx context.Context, itemID string) (bool, error) {
	status, found, err := r.deliveryStatusOf(ctx, itemID)
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}
	return status == DeliveryStatusDelivered, nil
}
```

404 → not delivered, non-200 → error, `delivered` → true. The existing `DescribeTable("delivery status handling", ...)` specs must stay green.

## 5. Extend the wire struct

In the existing `item` struct add two fields:

```go
State      ItemState         `json:"state"`
AnsweredAt *libtime.DateTime `json:"answered_at,omitempty"`
```

Leave `ItemID`, `ProducerID`, `Answer`, `Answers` as they are.

## 6. Extend the test doubles so the tree compiles

In `pkg/ops/attention_reader_fakes_test.go` add a `FindAnswered` method to both doubles:

- `noopStoredAnswerReader` → `return nil, nil`.
- `fakeStoredAnswerReader` → `return nil, nil` for now (prompt 2 adds configurable fields).

No other test file needs changing for compilation.

## 7. Tests in `pkg/attention/reader_test.go`

Add a `Context("FindAnswered", ...)` block, reusing `newTestStore` / `newReader` / `mustJSON`. Build history elements with an inline `map[string]any` so `state` and `answered_at` are explicit; do not change the signature of the existing `historyItem` helper (many specs use it).

Required specs:

1. **Decode of all three fields.** One item with `state: "awaiting_evidence"`, `answered_at: "2026-03-03T11:55:00Z"`, answer `{"value":"Use the blue option"}`, attempt `{"status":"failed"}`. Assert one result, `ItemID`, `Answer`, `Status == attention.DeliveryStatusFailed`, `State == attention.ItemStateAwaitingEvidence`, `AnsweredAt` non-nil and `AnsweredAt.Time()` equal to `time.Date(2026, 3, 3, 11, 55, 0, 0, time.UTC)`. This covers AC7, including a non-`open`, non-`closed` state.
2. **Empty history** → empty result, no attempt calls.
3. **Answerless item** (no `answer`, no `answers`) → not returned and no attempt call recorded.
4. **Another session's item** → not returned and no attempt call recorded.
5. **404 on the attempt** → item skipped, no error, empty result.
6. **Status table.** `DescribeTable` over all six statuses asserting the mapped constant: `delivered`, `failed`, `held`, `retrying`, `never_attempted`, `pre_trail_unknown`.
7. **Scan bound.** 25 answered items for the session, distinct ids, attempt `never_attempted` → exactly **20** results (hardcode the literal: `reader_test.go` is `package attention_test`, so it cannot reference the unexported `answeredScanLimit`), and the first item's id is the first in the history array (newest-first order preserved).
8. **History 500** → wrapped error mentioning `attention history returned status 500`.
9. **The bound is pinned.** `It("pins the delivery bound")` asserting `Expect(attention.DeliveryBound).To(Equal(5 * time.Minute))`. This covers AC8's drift guard.
10. **State table — pins the `ItemState` constants to the wire.** `DescribeTable` over all four card states, each case supplying the raw `state` string as the store emits it, asserting the mapped constant: `open` → `attention.ItemStateOpen`, `awaiting_evidence` → `attention.ItemStateAwaitingEvidence`, `answered` → `attention.ItemStateAnswered`, `closed` → `attention.ItemStateClosed`. ⚠️ **Do not delete this table as redundant with the constants it checks.** The constants are correct today, but nothing else pins them to the strings the store actually emits: the consumer builds `State` from the *constants*, so a one-character typo added later (`"closd"`) compiles, passes every test in prompts 1 and 2, and silently disables the closed-card rule in prompt 2 — the store emits `"closed"` and the comparison never matches. This table is the only thing that turns that typo into a failing test. Mirror it on the status table above, which exists for exactly the same reason.

## 8. Do not touch

- `FindUnconsumed`, `firstUnconsumed`, `isDelivered`'s contract, `StoredAnswer`, `storedAnswerBlock`, `resumeInteractive`, and every call site in `pkg/ops`.
- `pkg/cli/cli.go` — the reader is constructed the same way; no new wiring is needed.
- `go.mod` / `go.sum` — `github.com/bborbe/time` is already a dependency.
- `CHANGELOG.md` — do not add an entry here even though the project DoD (`docs/dod.md`) asks for one. Prompt 3 owns the single `## Unreleased` section; creating it early makes prompt 3's `grep -c '^## Unreleased' → 1` read `2`. `make precommit`'s changelog check verifies structure only, so the tree stays green without a bullet here.
</requirements>

<constraints>
- `.git` is masked in this container (`workflow: worktree`). Do not run any `git` command.
- Pass `ROOTDIR=/workspace` on every `make` invocation — this repo's convention and what every sibling prompt does. (Honest note: the `Makefile` does not currently read `ROOTDIR` and `VERSION` falls back to `dev` when `git describe` fails, so a bare `make` would probably survive the masked `.git`. Keep the form anyway; do not "simplify" it away.)
- No new third-party dependencies; only stdlib `time` and the already-present `github.com/bborbe/time`.
- `pkg/attention` is a read-only HTTP client package: no `fmt.Printf`, no `os.Stdout`, no logging of answer text.
- The status and state value sets come from the attention-controller; do not invent values and do not collapse them into a boolean.
- Do not change the existing `DescribeTable("delivery status handling", ...)` in `reader_test.go` — it pins `FindUnconsumed`'s behaviour, which must stay as is.
- The two new wire fields are added to the shared `item` struct, which `FindUnconsumed` also decodes: if `answered_at` fails to decode the whole history read fails. Use `*libtime.DateTime` (the same type the store marshals), and do not add custom parsing.
- Do not make the new read fail when the attempt endpoint returns 404 — a vanished item is skipped, not an error.
- Do not return an error when nothing matched; return a nil slice.
</constraints>

<verification>

BOUND CONSTANT — exactly one declaration, and it is the named one:

```
grep -cE '^\s*DeliveryBound\s*=' pkg/attention/reader.go
```

must print `1`.

NEW READ PRESENT:

```
grep -c 'FindAnswered' pkg/attention/reader.go
```

must print a non-zero count.

FOCUSED RUN — the new read's specs must pass:

```
go test -mod=mod ./pkg/attention -run TestSuite -ginkgo.focus='FindAnswered|pins the delivery bound' -ginkgo.v
```

The output must name the new contexts and the pinning spec.

COMPILATION OF THE CONSUMER PACKAGE:

```
go test -mod=mod ./pkg/ops -run '^$'
```

must exit 0 (the test package compiles with the extended interface and the extended test doubles; no spec runs).

FULL GATE:

```
ROOTDIR=/workspace make precommit
```

must exit 0. If it fails, fix the failing target named in the output (`ensure`, `format`, `generate`, `test`, `lint`, `vet`, `vulncheck`, `osv-scanner`, `trivy`, `check-changelog`, `addlicense`) and re-run only that target, then `make precommit` once more. A non-zero `make precommit` is a failure, never a pass.

</verification>

<!--
Reviewer notes (resolved here, not asked):

1. The interface is extended rather than introducing a second interface. The reader is injected through one constructor parameter (`NewWorkOnOperation`'s `answerReader`); a second interface would need either a second parameter (touching every `NewWorkOnOperation` call site and the goal/topic operations) or a runtime type assertion. Extending the interface costs two one-line test doubles and keeps one injection point.
2. `Answer` is kept on the value type although the notice prints only the item id: the read must skip answerless cards (spec Assumptions), and carrying the text keeps the type honest and lets the decode test assert the real wire mapping.
3. The scan bound is 20 answered items, not a page bound. AC6 only requires that a recent `retrying` item cannot mask an older `failed` one for the same session; 20 comfortably covers a session's recent decisions while bounding the per-run `GET /attempt` cost.
-->
