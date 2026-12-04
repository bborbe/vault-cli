---
status: completed
spec: [071-bug-work-on-trailing-bytes]
summary: Verified the trailing-bytes fix is fully implemented — single-value JSON decode with sentinel, exported sentinel, all six fixtures, docs, and changelog bullet — with make precommit passing
execution_id: a590a725-fec3-5901-9c1e-7d5cb5ba4668-exec-297-spec-071-accept-suffixed-turn-result
dark-factory-version: dev
created: "2026-12-04T21:13:34Z"
queued: "2026-12-04T21:20:33Z"
started: "2026-12-04T21:20:36Z"
completed: "2026-12-04T21:27:00Z"
branch: dark-factory/bug-work-on-trailing-bytes
---

# Accept a headless turn whose captured stdout carries trailing bytes

<summary>
- A completed headless turn is currently thrown away whenever anything follows its JSON result in the captured output, because the whole buffer is parsed as one document.
- Observed 2026-11-22: a headless work-on run completed a 182-line turn, then failed with a JSON trailing-data error; the compensating clear removed the session id, so the task looked untouched.
- Fix: accept a turn whose captured output begins with a valid turn result and ignore whatever follows it.
- A blob with no valid JSON at its start still fails as unparseable, so the existing failure handling and compensating clear are unchanged.
- The three rejection checks, the read-after-exit ordering, and the compensating clear stay exactly as they are.
- The behavior is locked by fixtures a naive trim-at-a-brace cannot pass: a nested turn object plus a separator, and a brace-bearing suffix.
- The unparseable sentinel is exposed to the test package so empty, truncated, scalar and null blobs can assert it.
- The session-lifecycle doc and the changelog record the new rule.
</summary>

<objective>
A completed headless turn is accepted whenever its captured output begins with a valid turn result, whatever follows it, while every existing rejection path stays intact and the behavior is locked by fixtures a naive trim-at-a-brace cannot pass. If the working tree already implements this end state, verify it and fill only genuine gaps; do not rewrite correct code.
</objective>

<context>
Read these files fully before changing anything:

- `specs/in-progress/071-bug-work-on-trailing-bytes.md` — § Goal, § Desired Behavior, § Acceptance Criteria, § Failure Modes, § Constraints.
- `pkg/ops/claude_session.go`:
  - `errClaudeOutputUnparseable` — the sentinel. Its identity is load-bearing.
  - `validateSessionTurn(ctx context.Context, output []byte) error` — the function under change. The correct end state decodes exactly one JSON value from the start of `output`; if a branch still parses the whole buffer with `json.Unmarshal(output, &result)`, that is the bug.
  - `runDetachedTurn` — reads the temp file only inside the `case exitErr := <-done` branch, then calls `validateSessionTurn`. It branches on `errors.Is(validateErr, errClaudeOutputUnparseable)` to decide whether the child's exit status may lead the message.
- `pkg/ops/claude_session_test.go` (external package `ops_test`) — the `Context("non-interactive branch", ...)` block. Note:
  - `const validTurnJSON` is a flat one-line turn object.
  - The fake detached runner signature is `func(args []string, dir string, stdout *os.File) (<-chan error, error)`; it writes into the caller-owned `stdout` file and returns a channel carrying the child exit result.
  - The waiter must BLOCK on success paths (the `blockWaiter` pattern) or the `select` in `runDetachedTurn` races and the spec flips between success and a spurious turn-timeout error.
  - The file already imports stdlib `"errors"` and uses `ops.ErrClaudeOutputUnparseable` in some fixtures.
- `pkg/ops/export_test.go` — the established pattern for exporting unexported symbols to the external test package.
- `docs/work-on-session-lifecycle.md` § The fate of `--output-format json` — states the contract this fix changes.
- `docs/dod.md` — changelog placement rule.

Coding-plugin docs (in-container paths):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega, external test package.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-precommit.md` — funlen, nestif, golines limits.
</context>

<requirements>

## 1. `validateSessionTurn` accepts a suffixed turn result (`pkg/ops/claude_session.go`)

The end state: `validateSessionTurn` decodes exactly **one** JSON value from the start of the `output` buffer into the turn-result struct and ignores any suffix.

- If the function still parses the whole buffer with `json.Unmarshal(output, &result)`, replace that call with a single-value decode:

```go
dec := json.NewDecoder(bytes.NewReader(output))
if err := dec.Decode(&result); err != nil {
    return errors.Wrapf(ctx, errClaudeOutputUnparseable, "parse claude output: %v", err)
}
```

- Add `"bytes"` to the imports if it is missing.
- If the function already decodes one value (e.g. `json.NewDecoder(...).Decode`), leave that code in place — verify the end state rather than rewriting it.

Keep exactly as they are:
- the sentinel as the **wrapped cause** — `errors.Wrapf(ctx, errClaudeOutputUnparseable, ...)`. Do NOT change it to `errors.Wrap(ctx, err, ...)`; `runDetachedTurn` branches on `errors.Is(validateErr, errClaudeOutputUnparseable)`, and wrapping the raw decode error would silently restore the old behavior of reporting a bare exit status for output that parsed.
- the three predicates (`empty session_id`, `num_turns == 0`, `is_error`) and `rejectTurn`.
- the read-after-exit ordering in `runDetachedTurn` and its comments. The output file must not be read before the child exits.

## 2. Export the sentinel for the external test package (`pkg/ops/export_test.go`)

Add, following the file's existing declaration style, unless it is already present:

```go
// ErrClaudeOutputUnparseable exposes errClaudeOutputUnparseable for the external
// ops_test package.
var ErrClaudeOutputUnparseable = errClaudeOutputUnparseable
```

## 3. Fixtures in `pkg/ops/claude_session_test.go`

Place them in the existing `Context("non-interactive branch", ...)` block, following the file's fake-runner and blocking-waiter pattern. Each fake writes its blob to the provided `stdout` file and reports the stated child exit code. **If a fixture with the same behavior already exists, verify its assertions instead of adding a duplicate spec.**

1. **Nested turn object with a trailing separator** — write `{"session_id":"s","num_turns":1,"is_error":false,"result":"done","usage":{"input_tokens":5}}` followed by `"\n---\n"`, child exit 0. `StartSession` must return nil. The nested `usage` object is required: a flat fixture lets a cut-at-the-first-`}` implementation pass while truncating real nested claude output.
2. **Brace-bearing suffix** — append `"\n---\n{}"` to a valid turn object, child exit 0. `StartSession` must return nil. This defeats a last-`}` trim.
3. **No JSON at the start** — an empty blob, child exit 0. Assert `err.Error()` contains `parse claude output` and `errors.Is(err, ops.ErrClaudeOutputUnparseable)` is true. A non-zero child exit would return the exit-status error instead of the sentinel, so the child must exit 0.
4. **Truncated prefix** — write `{"session_id":"s","num_turns":1` (no closing brace), child exit 0. Assert `errors.Is(err, ops.ErrClaudeOutputUnparseable)` and that `err.Error()` contains `parse claude output`.
5. **JSON scalar** — write `true`, child exit 0. A scalar cannot decode into the result struct, so the decode error must route through the sentinel: same sentinel assertion as fixture 4.
6. **JSON `null`** — write `null`, child exit 0. `null` decodes without error into a zero result, so the empty-`session_id` predicate must reject it: assert an error, assert it contains `empty session_id`, and assert `errors.Is(err, ops.ErrClaudeOutputUnparseable)` is **false** (it parsed, so it must not be reported as unparseable).

Do not weaken or delete any existing spec in that file. In particular, the three predicate cases that lead with the child's own `result` text must keep their `HavePrefix` assertions.

## 4. Update the docs (`docs/work-on-session-lifecycle.md`)

In § The fate of `--output-format json`, the contract must state the new rule. The end state reads:

> The validation verdict, not the process exit status, is what decides: a turn whose result is `num_turns: 0` or `is_error: true` is an error, and so is one whose output carries no valid turn result at its start — no id is persisted in any of those cases. Trailing bytes after the result are ignored: the first JSON value in the captured output is the turn result, whatever follows it.

If the section already states this, leave it. Keep the rest of the section unchanged.

## 5. Changelog (`CHANGELOG.md`)

Ensure `CHANGELOG.md` carries a `- fix:` bullet that names trailing bytes, for example:

```
- fix: accept a headless turn whose captured stdout carries trailing bytes after the JSON result
```

Place it per `docs/dod.md`: under `## Unreleased` (create that section below the preamble and above the newest `## vX.Y.Z` if absent). If the bullet already exists — including under a released `## vX.Y.Z` section on a branch where the release already cut — leave it where it is; the spec's acceptance evidence accepts the newest section that contains it. Do not add a duplicate bullet, do not bump `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, and do not create a tag.

## 6. Do not touch anything else

No change to the turn timeout, the detached-child lifecycle, the supervisor wrapper, `runDetachedTurn`'s control flow, or the compensating clear. The compensating-clear case in `pkg/ops/workon_session_writeback_test.go` must stay green — `make precommit` covers it; the focused run does not.

## 7. Self-check before finishing

Re-run the `<verification>` commands and confirm they pass. Walk each acceptance criterion in the spec against the change: suffixed nested turn accepted; brace-bearing suffix accepted; empty/truncated/scalar blobs return the sentinel; `null` rejected by the predicate, not the sentinel; the three predicate cases lead with the child's `result` text; the compensating clear still fires on a genuinely failed turn.
</requirements>

<constraints>
- `git` is masked in this container (`.git` is an empty directory; `workflow: worktree`). Do not run `git` commands; use file reads and `make` targets.
- The unparseable sentinel must remain the **wrapped cause**, because `runDetachedTurn` branches on `errors.Is(validateErr, errClaudeOutputUnparseable)`. Wrapping the raw decode error instead silently restores the old behavior.
- The output file must not be read before the child exits — the existing ordering comment in `runDetachedTurn` is load-bearing and stays.
- `pkg/ops/claude_session_test.go` already imports stdlib `"errors"`. Use that `errors.Is` for the sentinel assertions; do NOT add `github.com/bborbe/errors` — a second `errors` import will not compile, and the stdlib `Is` matches the same chain.
- `pkg/ops` stays a library layer: no `fmt.Print*`, no `os.Stdout` writes.
- No new third-party dependencies — `encoding/json` and `bytes` are stdlib.
- Do not "fix" a failing fixture by relaxing it — if a fixture fails, the implementation is wrong.
- Do NOT commit — dark-factory handles git.
- Existing tests must still pass.
- `make precommit` must pass; it is the repo's preflight.
- Never run `go mod vendor`; use `-mod=mod` for any direct `go test` invocation.
</constraints>

<verification>

FOCUSED RUN — the new fixtures plus the extended sentinel case and the existing predicate cases must pass:

```
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus='ClaudeSessionStarter' -ginkgo.v
```

The output must contain the new fixture names and the existing rejection cases.

IMPLEMENTATION SHAPE — confirm the whole-buffer parse is gone:

```
grep -n 'json.Unmarshal' pkg/ops/claude_session.go          # must print nothing
grep -n 'json.NewDecoder' pkg/ops/claude_session.go         # must print the single-value decode
```

FORMAT:

```
gofmt -e -l pkg/ops/claude_session.go pkg/ops/claude_session_test.go pkg/ops/export_test.go   # must list NO files
```

CHANGELOG PLACEMENT:

```
awk '/^## /{sec=$0} /trailing/{print sec}' CHANGELOG.md
```

must print the section that carries the bullet — `## Unreleased` if it was added there, or the newest released `## vX.Y.Z` section on a branch where the release already cut.

FULL GATE — `make precommit` at the repo root must exit 0. If it fails, fix the failing target named in the output (`make ensure`, `make format`, `make generate`, `make test`, `make lint`, `make vet`, `make vulncheck`, `make osv-scanner`, `make trivy`, `make check-changelog`, or `make addlicense`) and re-run only that target, then run `make precommit` once more. A non-zero `make precommit` must be reported as `"status":"failed"` — never rationalised as success.

</verification>

<!--
Open questions surfaced for the reviewer (resolved here, not asked):

1. The spec's Suggested Decomposition names one prompt; this is it. No second
   prompt is expected.

2. At the current checkout (ae59554, newest changelog v0.203.3) the fix appears
   ALREADY SHIPPED: `validateSessionTurn` uses
   `json.NewDecoder(bytes.NewReader(output)).Decode(&result)` with `"bytes"`
   imported; `pkg/ops/export_test.go` exports `ErrClaudeOutputUnparseable`;
   `pkg/ops/claude_session_test.go` already carries the nested+separator, brace-
   suffix, empty-sentinel, truncated, scalar and null fixtures;
   `docs/work-on-session-lifecycle.md` already states the new rule; and the
   changelog bullet lives under the released `## v0.200.2` section. The spec was
   re-set to `status: generating` on 2026-12-04 while still in
   `specs/in-progress/`. The requirements above are written as an end-state
   contract so the agent verifies rather than rewrites, and fills only a genuine
   fixture/doc/changelog gap. Confirm at audit time whether this regeneration is
   intended or whether spec 071 should instead be closed out.

3. The trailing-byte producer is out of scope by design — the fix is on the
   reading side, so no requirement identifies or removes it.
-->
