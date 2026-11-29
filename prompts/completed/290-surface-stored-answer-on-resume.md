---
status: completed
summary: Added pkg/attention to read an undelivered stored answer for a task's session and inject it as a quoted block into the resumed session's first turn on `task work-on`, with the store read best-effort and fully tested.
execution_id: vault-cli-stored-answer-exec-290-surface-stored-answer-on-resume
dark-factory-version: v0.198.17
created: "2026-11-29T12:00:00Z"
queued: "2026-11-29T11:11:13Z"
started: "2026-11-29T11:14:19Z"
completed: "2026-11-29T11:24:02Z"
---

# Surface a Stored Answer When a Task Resumes

<summary>
- A resumed task's first turn quotes an answer that was stored while the worker had exited
- The answer is read from the attention store, matched to the task's session id
- Only an answer that has not yet been delivered is surfaced — a delivered answer is never re-quoted
- When no stored answer exists the resume is unchanged: no block, no error, exit 0
- An answer stored against a different session is never surfaced
- The block is injected into the resumed session's first turn (the `continuation`), not printed to a terminal
- The attention store URL is configurable; it defaults to the local controller
- Unit tests cover the reader cases with the real wire shapes plus a fake session resumer
- After this prompt, `make precommit` passes and the read half is testable end-to-end against a fixture
</summary>

<objective>
When `vault-cli task work-on` resumes a task whose worker previously asked a question and exited, surface the stored answer verbatim in the resumed session's first turn, so the task continues instead of re-asking a question that was already answered.
</objective>

<context>
Read CLAUDE.md for project conventions. Code changes go through dark-factory; `pkg/ops/` is a library layer that returns data and never writes to stdout — the CLI layer formats output.

Read these files before implementing:
- `pkg/ops/workon.go` — `workOnOperation.Execute`, `handleClaudeSession` and `resumeInteractive`. `resumeInteractive` builds `continuation := fmt.Sprintf("%s \"%s\"", vault.GetWorkOnCommand(), task.FilePath)` and passes it to `resumer.ResumeSession(ctx, sessionID, sessionDir, continuation)`. That string is the resumed session's first turn — this is where the block must be appended.
- `pkg/ops/complete.go` — `MutationResult` (the return shape; do not change it).
- `pkg/domain/task_frontmatter.go` — `TaskFrontmatter.ClaudeSessionID()`; `domain.Task` embeds it.
- `pkg/cli/cli.go` — `createWorkOnCommand` constructs `ops.NewWorkOnOperation(...)`.
- `pkg/ops/errors.go` — `ErrStarterUnavailable` / `ErrSessionBusy` sentinels and the `errors.Wrap` style used in `workon.go`.

Coding guides (the container has no `http.Client` usage in `pkg/` today — this is novel surface, so follow the guides):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-http-service-guide.md`
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-context-cancellation-in-loops.md` (the per-item GET loop)
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-error-wrapping-guide.md`
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md`

The attention store is an external HTTP service (attention-controller). Its wire shapes — read from that repo's `pkg/attention-item.go`, `pkg/answer.go`, `pkg/answers.go`, `pkg/delivery-attempt.go` and `pkg/handler/attention-attempt.go` on 2026-11-29 — are the contract. That repo is NOT mounted in this container, so the shapes are inlined here and the test must use these EXACT shapes:

- `GET <base>/api/1.0/attention/history?producer_id=<id>&limit=<n>&offset=<m>` → a bare JSON array, newest-first, paginated (`limit` default 1000, max 10000; `offset` to walk; `producer_id` is repeatable and narrows server-side BEFORE `limit`/`offset`). Each element is an `Item`; the fields this prompt reads are:
  - `item_id` (string)
  - `producer_id` (string; always present — the session that POSTED the card. The worker posts its own cards with its own session id, and the manager re-post path sets `producer_id` to the worker's full session id, so this field identifies the task's session in both cases.)
  - `answer` (object `{kind, value, values, answerer}`, absent on permission/ack items) — the answer text is `answer.value`, or `answer.values` for a multi-pick answer
  - `answers` (array of the same answer objects, present on multi-question items)
  - `state` (string: `open` / `answered` / `closed`)
- `GET <base>/api/1.0/attention/{item_id}/attempt` → a `DeliveryReport`: `{"item_id": string, "status": string, "carrier"?: string, "attempted_at"?: string}`. `status` is one of `delivered`, `failed`, `held`, `retrying`, `never_attempted`, `pre_trail_unknown`. A 404 means the ITEM does not exist.
- An answer is "unconsumed" when the item was produced by the task's session (`producer_id == sessionID`), carries answer text (`answer.value`, any `answer.values`, or a non-empty `answers`), and the attempt report's `status` is not `delivered` (no attempt yet reads `never_attempted`; a 404 is treated as undelivered). Surfacing repeats on every resume until the answer is delivered — that is intended: an undelivered answer has not reached the session.

Base URL: env `ATTENTION_STORE_URL`, default `http://127.0.0.1:18080`. Use a client with an explicit 5s timeout — never `http.DefaultClient` (no timeout would block the resume forever on a blackholed store).
</context>

<requirements>
1. Add package `pkg/attention` with:
   - `type StoredAnswer struct { ItemID string; Answer string }`
   - `type StoredAnswerReader interface { FindUnconsumed(ctx context.Context, sessionID string) (*StoredAnswer, error) }`
   - `func NewHTTPStoredAnswerReader(baseURL string, client *http.Client) StoredAnswerReader`
   - `FindUnconsumed`: GET `<base>/api/1.0/attention/history?producer_id=<url-escaped sessionID>&limit=1000&offset=<n>` and walk pages (advance `offset` by the page length while a page is full; `producer_id` narrows server-side before `limit`/`offset`, so a healthy store answers in one page and the walk is only a fallback); decode each element into a local `item` struct with `item_id`, `producer_id`, `answer` (struct with `value` and `values`), `answers` (slice of structs with `value` and `values`); keep items where `producer_id == sessionID` and answer text is non-empty (`answer.value`, any `answer.values`, or any `answers[].value` / `answers[].values`); for each, GET `<base>/api/1.0/attention/<item_id>/attempt` and treat it as delivered only when `status == "delivered"`; return the first undelivered one as a `StoredAnswer` whose `Answer` is `answer.value` when non-empty, else `strings.Join(answer.values, ", ")`; for a multi-question item, one line per `answers[]` entry formatted `<question>: <value or joined values>`, joined by "\n". No candidate → `(nil, nil)`. HTTP/decode errors → `errors.Wrap(ctx, err, ...)`. A 404 on the attempt endpoint means the item is gone → treat as undelivered.
   - Use `github.com/bborbe/errors`; never `fmt.Errorf`; never `context.Background()`.

2. Add an `attention.StoredAnswerReader` dependency to `workOnOperation` and `NewWorkOnOperation` (new final parameter). Update EVERY caller of `NewWorkOnOperation` — `pkg/cli/cli.go` and the three `pkg/ops` test files `workon_test.go`, `workon_session_writeback_test.go`, `workon_launcher_test.go` — passing a no-op reader (returns `nil, nil`) where the resume path is irrelevant. Construct the real one in `createWorkOnCommand` from `os.Getenv("ATTENTION_STORE_URL")` (default `http://127.0.0.1:18080`) and `&http.Client{Timeout: 5 * time.Second}`.

3. In `resumeInteractive`, after building `continuation` and before calling `resumer.ResumeSession`: guard `if w.answerReader != nil` (nil = no stored answer, mirroring the existing `w.launcherFactory != nil` guard), then call `w.answerReader.FindUnconsumed(ctx, sessionID)` — key by the `sessionID` parameter, NOT `task.ClaudeSessionID()` (the `task` here is not the refreshed copy `handleClaudeSession` persists). On error, append a warning and continue with the unchanged continuation (a store outage must never block a resume). Add a code comment noting that the attention watcher's delivery arm will also carry the same answered card to the now-live session within ~2s and record `delivered` — that is what bounds the re-surface; a duplicate delivery (once in this continuation, once by the watcher) is accepted. When a `StoredAnswer` is returned, append to `continuation` a block: a blank line, a one-line header naming it as an answer stored for this task, then the answer text with every line prefixed `> `. Do not print to stdout.

4. Add unit tests:
   - `pkg/attention/reader_test.go` (Ginkgo/Gomega) with an `httptest.Server` returning the EXACT shapes above (`producer_id`, `answer.value`, attempt `status`):
     - item with `producer_id == S`, answer, attempt `status: never_attempted` → returned;
     - item present in the history page but the attempt endpoint returns 404 (the item vanished between the two reads) → treated as undelivered → returned;
     - the item removed → `(nil, nil)`;
     - item with `producer_id == other` only → `(nil, nil)`;
     - item with `producer_id == S` whose attempt `status == "delivered"` → `(nil, nil)`;
     - a multi-pick item (`answer.values`) and a multi-question item (`answers[]`) → the joined text above is surfaced (pins the formatting);
     - a table test over every `status` the attempt endpoint can return (`delivered`, `failed`, `held`, `retrying`, `never_attempted`, `pre_trail_unknown`) asserting only `delivered` is treated as consumed, with a comment naming `pkg/delivery-attempt.go` as the source of the value set and reminding future authors to extend the table;
     - a two-page fixture (page 1 full at `limit=1000`, page 2 short) asserting the reader advances `offset` and finds an item on page 2, and asserting the request path is `/api/1.0/attention/history` with `producer_id` (the session id), `limit` and `offset` query params; also assert the attempt request path is `/api/1.0/attention/<item_id>/attempt`.
     Use the captured wire shapes, not a shape authored from this prompt — otherwise the test pins the author's assumption and passes while production fails.
   - In `pkg/ops` (extend the existing work-on tests): a fake `StoredAnswerReader` returning an answer → assert the `continuation` handed to a fake `ClaudeResumer` contains the answer inside the quoted block; reader returning nil → continuation is exactly the previous command string, no error; nil reader → unchanged, no panic; reader returning an error → continuation is exactly the previous command string, a warning is appended to `MutationResult.Warnings`, and `ResumeSession` is still called (no hard failure).

5. Keep `MutationResult` and the CLI output unchanged apart from the optional warning.

6. Document the new env var in `README.md` (or the relevant usage/config doc) and add a `## Unreleased` CHANGELOG bullet describing the change.

7. Before finishing, re-run `<verification>` and confirm it passes; walk each summary bullet against the change.
</requirements>

<constraints>
- Do NOT commit — dark-factory handles git.
- `pkg/ops` and `pkg/attention` return data; never write to stdout from either.
- Existing tests must still pass.
- Error wrapping via `github.com/bborbe/errors` with `ctx`; no `fmt.Errorf`, no `context.Background()` in `pkg/`.
- The store read is best-effort: any failure is a warning, never a hard failure of `work-on`.
- The block is injected into the `continuation` string (the resumed session's first turn); do not print it to the terminal.
- Only an unconsumed answer (not delivered) is surfaced; a delivered answer must never be re-quoted.
- Match strictly to the task's session id (`producer_id`); never surface another task's answer.
- Goal and topic resume (`pkg/ops/goal_workon.go`, `pkg/ops/topic_workon.go`) pass an empty continuation and have no turn-1 to inject into — out of scope, do not change them.
</constraints>

<verification>
Run `ROOTDIR=/workspace make precommit` — must pass.
Run `ROOTDIR=/workspace go test ./pkg/attention/... ./pkg/ops/...` — must pass.
Run `ROOTDIR=/workspace go test -coverprofile=/tmp/attention.cover ./pkg/attention/... && ROOTDIR=/workspace go tool cover -func=/tmp/attention.cover | awk '/^total:/ { if ($3+0 < 80) { print "coverage below 80%: " $3; exit 1 } }'` — statement coverage ≥ 80%, asserted (a bare `go test -cover` prints the number but exits 0).
Run `test -d pkg/attention && ! grep -rq "fmt.Errorf" pkg/attention pkg/ops/workon.go` — the package exists and adds no `fmt.Errorf` (the `test -d` makes a missing package a real failure, not a vacuous pass).
</verification>
