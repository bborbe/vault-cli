---
status: completed
spec: [072-bug-workon-reports-undelivered-stored-answer]
summary: Added a headless integration test proving the delivery notice on stdout and staying silent for retrying, real-reader interactive specs proving stored-answer injection, plus CHANGELOG and README updates; make precommit exits 0.
execution_id: vault-cli-stored-answer-notice-exec-294-spec-072-integration-and-changelog
dark-factory-version: v0.198.17
created: "2026-12-02T23:49:28Z"
queued: "2026-12-03T00:03:39Z"
started: "2026-12-03T00:16:26Z"
completed: "2026-12-03T00:20:09Z"
---

# Prove the notice end-to-end and record it in the changelog (spec 072, prompt 3 of 3)

<summary>
- A real binary run of `task work-on --mode headless` against a stub attention store now shows the warning and the item id on stdout, and still exits 0.
- The same run against a retrying delivery stays silent — the happy path that a naive "anything unconsumed" check would have broken.
- The interactive resume path is proven against the real HTTP reader, not only a fake, so a reader-semantics regression that would stop inline injection is caught.
- The existing interactive specs are left exactly as they are.
- The change is recorded under a new Unreleased heading in the changelog, placed below the preamble and above the newest version.
</summary>

<objective>
Lock the fix with the two pieces the unit tests cannot cover — the real CLI output on the non-interactive path and the interactive path against the real store reader — and record the change in `CHANGELOG.md`.
</objective>

<context>
Read `CLAUDE.md` for project conventions.

Read these files fully before changing anything:

- `integration/cli_test.go` — the helpers and the harness shape: `createTempVaultWithCurrentUser(tasks map[string]string)` returns `(vaultPath, configPath, cleanup)` and writes a config with `current_user` and an uninstalled `claude_script` (so the cached-session path spawns nothing); `Describe("task work-on approval gate")` shows the `gexec.Start(exec.Command(binPath, fullArgs...))` pattern and the task fixture shape. `binPath` comes from `integration/integration_suite_test.go`.
- `pkg/ops/workon_stored_answer_test.go` — the interactive harness (`isInteractive=true`, `mockResumer.ResumeSessionArgsForCall(0)` yields the continuation prompt). Do not modify its existing specs.
- `pkg/ops/attention_reader_fakes_test.go` — the fakes; the new real-reader specs deliberately do not use them.
- `pkg/attention/reader.go` — `NewHTTPStoredAnswerReader(baseURL string, client *http.Client) StoredAnswerReader`; the store paths are `/api/1.0/attention/history` and `/api/1.0/attention/{item_id}/attempt`.
- `pkg/cli/cli.go` — `newAttentionStoredAnswerReader` reads `ATTENTION_STORE_URL` (default `http://127.0.0.1:18080`) and builds the client with a 5s timeout; `formatWorkOnResult` prints each warning as `⚠️  <warning>` on stdout after the success line.
- `CHANGELOG.md` — currently has no `## Unreleased` section; the first section is `## v0.203.1`, below the `# Changelog` title and the `All notable changes…` preamble.
- `specs/in-progress/072-bug-workon-reports-undelivered-stored-answer.md` — § Acceptance Criteria AC1 and AC10, § Verification.

Coding-plugin docs (in-container paths):
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-testing-guide.md` — Ginkgo v2 / Gomega, `Eventually` with an explicit timeout for process exit.
- `/home/node/.claude/plugins/marketplaces/coding/docs/changelog-guide.md` — the `## Unreleased` convention and bullet form.
- `/home/node/.claude/plugins/marketplaces/coding/docs/go-http-service-guide.md` — **do not use this for `httptest` guidance**: it covers admin HTTP services (`/healthz`, ports, k8s wiring), not test servers. No coding-plugin doc covers `httptest`; close every test-owned server with `DeferCleanup(server.Close)` and set `Content-Type: application/json` on the stub responses.
</context>

<requirements>

## 1. Headless integration test — AC1

Create `integration/workon_delivery_notice_test.go`, package `integration_test`, with:

```go
var _ = Describe("task work-on stored answer delivery notice", func() {
```

Constants: `const taskSessionID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"`.

Fixture and store per case:

- Task content:
  ```
  ---
  page_type: task
  phase: planning
  priority: 1
  status: in_progress
  task_identifier: 22222222-2222-4222-8222-222222222222
  claude_session_id: <taskSessionID>
  ---
  body line
  ```
  Use `createTempVaultWithCurrentUser(map[string]string{"Alpha": content})` and `DeferCleanup(cleanup)`.
- Stub store: `httptest.NewServer` with a mux serving
  - `/api/1.0/attention/history` → a JSON array with one item:
    `{"item_id":"item-lost","producer_id":"<taskSessionID>","state":"answered","answered_at":"2020-01-01T00:00:00Z","answer":{"kind":"question","value":"Use the blue option"}}`
  - `/api/1.0/attention/item-lost/attempt` → `{"item_id":"item-lost","status":"<status>"}`.
  Set `Content-Type: application/json`; `DeferCleanup(server.Close)`.
- Runner:
  ```go
  runWithStore := func(storeURL string) *gexec.Session {
      cmd := exec.Command(binPath, "--config", configPath, "--vault", "test",
          "task", "work-on", "Alpha", "--mode", "headless")
      cmd.Env = append(os.Environ(), "ATTENTION_STORE_URL="+storeURL)
      session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
      Expect(err).NotTo(HaveOccurred())
      return session
  }
  ```

Specs:

1. `It("reports a failed delivery attempt and still exits 0")` — attempt status `failed`. `Eventually(session, 30*time.Second).Should(gexec.Exit(0))`; `Expect(string(session.Out.Contents())).To(ContainSubstring("⚠️"))`; `Expect(string(session.Out.Contents())).To(ContainSubstring("item-lost"))`.
2. `It("stays silent for a retrying delivery")` — attempt status `retrying`. Exit 0; output does **not** contain `"was not delivered"` and does **not** contain `"item-lost"`.

Do not assert on `session.Err` for either case: other warnings (daily note, launcher) may legitimately appear there, and the delivery notice is a stdout contract.

## 2. Interactive path against the real reader — AC10

Create `pkg/ops/workon_stored_answer_realreader_test.go`, package `ops_test`, opening with:

```go
var _ = Describe("WorkOnOperation stored answer surfacing with the real reader", func() {
```

This proves `resumeInteractive` still injects when the reader is the real HTTP client, which the existing fake-based specs cannot catch.

Harness: copy the interactive setup from `workon_stored_answer_test.go` (mock task/daily-note storage, `mockResumer`, `libtime.NewCurrentDateTime()` pinned to `2026-03-03T12:00:00Z`, task `domain.NewTask(map[string]any{"status": "todo"}, …)` with no `phase` key, `Execute(..., true, ...)`). Instead of a fake, start an `httptest` store and wire `attention.NewHTTPStoredAnswerReader(server.URL, &http.Client{Timeout: time.Second})`.

The store serves `/api/1.0/attention/history` with one item for `pinnedSessionID` carrying `state: "answered"`, a recent `answered_at` (`2026-03-03T11:59:00Z`), and answer `{"kind":"question","value":"Use the blue option"}`, and `/api/1.0/attention/item-1/attempt` returning the case's status.

Two specs:

1. `never_attempted` → the continuation prompt contains `"An answer was stored for this task"` and `"> Use the blue option"`; `result.Warnings` is empty; `err` nil.
2. `retrying` → same assertions.

Read the prompt from `mockResumer.ResumeSessionArgsForCall(0)` exactly as the existing file does. Do not change the existing `workon_stored_answer_test.go` specs — AC10 requires them unchanged and still green.

## 3. CHANGELOG

Add a new section directly below the preamble block (the `All notable changes…` line and the three `* MAJOR / MINOR / PATCH` bullets) and directly above the newest versioned heading, which is currently `## v0.203.1` — resolve it at run time from the file, do not hardcode the version beyond this hint:

```markdown
## Unreleased

- fix: report a stored answer that no delivery arm will reach when `task work-on` runs non-interactively — a failed delivery attempt, a never-attempted answer past the five-minute delivery bound, or a held card that is closed or past the bound
```

Keep the blank line between the heading and the bullet, and one blank line before the next `## ` heading. Do not bump `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, and do not create a tag.

**Also update `README.md` § "Attention store (optional)"** — the paragraph beginning "When `vault-cli task work-on` resumes a task interactively". It currently implies the store is consulted only on an interactive resume, which this change makes false. Add that a non-interactive (`--mode headless`) run also reports a stored answer that no delivery arm will reach — a `failed` attempt, a `never_attempted` answer past the five-minute delivery bound, or a `held` card that is closed or past the bound — as a `⚠️` warning on stdout, and still exits 0. `docs/dod.md` requires README updates when usage changes.

## 4. Do not touch

- Any existing spec in `integration/cli_test.go` or `pkg/ops/workon_stored_answer_test.go`.
- `pkg/attention/reader.go`, `pkg/ops/workon.go` — prompts 1 and 2 already carry the implementation.
- `go.mod` / `go.sum`.
</requirements>

<constraints>
- `.git` is masked in this container (`workflow: worktree`). Do not run any `git` command.
- Pass `ROOTDIR=/workspace` on every `make` invocation — repo convention, matching every sibling prompt. (The `Makefile` does not currently read it; keep the form rather than "simplifying" it away.)
- The integration specs must use `Eventually(session, 30*time.Second)` — Gomega's 1s default flakes under load.
- The child binary reaches the stub over `127.0.0.1`; pass `ATTENTION_STORE_URL` through `cmd.Env` built from `os.Environ()` so `NO_PROXY` survives.
- Do not weaken an assertion to make a flaky run pass; a failure here is a real failure.
- The delivery notice is a stdout warning, not stderr and not a non-zero exit.
- `CHANGELOG.md` order is fixed: `# Changelog` → preamble → `## Unreleased` → `## vX.Y.Z` (newest first).
</constraints>

<verification>

CHANGELOG STRUCTURE — exactly one Unreleased section, and it is above the newest version:

```
grep -c '^## Unreleased' CHANGELOG.md
```

must print `1`.

```
awk '/^## /{sec=$0} /delivery bound/{print sec}' CHANGELOG.md
```

must print `## Unreleased`.

```
ROOTDIR=/workspace make check-changelog
```

must exit 0.

FOCUSED RUN — the headless integration specs:

```
go test -mod=mod ./integration -run TestIntegration -ginkgo.focus='delivery notice' -ginkgo.v
```

must pass and name both specs.

FOCUSED RUN — the real-reader interactive specs:

```
go test -mod=mod ./pkg/ops -run TestSuite -ginkgo.focus='real reader' -ginkgo.v
```

must pass and name both specs.

FULL GATE:

```
ROOTDIR=/workspace make precommit
```

must exit 0. If it fails, fix the failing target named in the output (`ensure`, `format`, `generate`, `test`, `lint`, `vet`, `vulncheck`, `osv-scanner`, `trivy`, `check-changelog`, `addlicense`) and re-run only that target, then `make precommit` once more. A non-zero `make precommit` is a failure, never a pass.

</verification>

<!--
Reviewer notes (resolved here, not asked):

1. The matrix tests (AC2–AC6, AC9) live in prompt 2 with the implementation, so this prompt carries only what the unit tests cannot reach: the real CLI output (AC1) and the interactive path against the real reader (AC10).
2. The spec's runtime replay (`docs/bug-workflow.md`) is satisfied by the headless integration spec: it starts an httptest store serving the two endpoints and runs the real binary from a non-TTY shell — the same path a hand-run replay takes, and it runs in CI.
3. The `retrying` negative case asserts the delivery wording rather than the absence of `⚠️`, because unrelated warnings can legitimately print the glyph.
-->
