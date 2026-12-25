---
description: Interview-driven topic framing — discovery → fan-out exploration with a topic duplicate gate → outcome candidates → sharpen → draft-to-disk with member-goal back-links → parallel verify → audit + status flip. Parallels /launch-goal, one level up: a topic is a cross-cutting container for several goals, so its framing gate asks "when is this finished?" before any file is touched.
argument-hint: "[rough idea]"
allowed-tools: [Task, Read, Write, Edit, Glob, Grep, Bash, AskUserQuestion, mcp__semantic-search__search_related]
---

<objective>
Frame a topic through interview-driven discovery before drafting the page. A topic holds goals, never tasks, and closes on a completion gate rather than a date — so the interview establishes the domain, its member goals and its gate before the file exists, and the write step back-links every member goal so membership is declared from both sides.
</objective>

<references>
- The target vault's `[[Topic Writing Guide]]` — the single source for the topic contract: required sections and their order, the three containment invariants, the `## Goals` entry shape and the Completion Gate rules. This repo carries no `docs/topic-writing.md` (specs 051/052 veto it), so the guide is the source, never a fallback. **Gap-driven:** when the guide is missing from the vault, do not substitute the summary below — report the gap by name (`[[Topic Writing Guide]]` not found in `<vault>/<knowledge_dir>`), list the sections this command needs from it (Summary, Impact, Status Summary, Success Criteria, Completion Gate, Scope → `## Goals` / `## Non-goals`, Current Work, Results, Related), and stop before writing the page.
- `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/goal-writing.md` — borrowed for the sniff tests and the evidence-shape vocabulary the Success Criteria use
- The evidence-shape vocabulary and the Adversarial Laziness Test — borrowed concepts, used below, never re-defined here
- The vault runbook `[[Plan a Topic to Completion]]` — the level-1 checks a written topic must pass
- `$ARGUMENTS` — optional rough idea; if empty, start Phase 1 from scratch
</references>

<design_principles>
- **A topic is not a big goal.** If the answer is one deliverable with ≤8 tasks, the right artifact is a goal — say so and route to `/vault-cli:launch-goal`. Reaching for a topic to escape the goal cap is the anti-pattern this command exists to prevent.
- **Fan-out where parallel branches genuinely produce different signal** (exploration, framing, verification, audit). **Stay linear** where the work is a single user-focused thread (interview, section drafting).
- **No silent advance through gates.** The type check, the outcome sentence, the membership list, the draft approval and the scope check are each explicit user-visible checkpoints.
</design_principles>

<process>

## Phase 1 — Understand (linear, conversational)

Goal: surface the domain, the several deliverables inside it, and the scope-creep candidates for Phase 4 Non-goals.

Ask ONE question per turn (not a list). Keep going until you have enough signal — typically 3-5 turns. Always include the **"when is this finished?" probe** somewhere:

> "What is true when this domain stops needing deliberate attention — and how many separate deliverables does that take?"

Two red flags that stop the interview early:

- **One deliverable.** The answer is one goal, not a topic. Tell the user plainly and route: `/vault-cli:launch-goal "<the outcome>"`. Do not continue framing a topic.
- **No stopping condition.** If nothing would ever make the domain stop needing attention, it is a theme, not a topic. Say the artifact is a theme and stop — there is no launch command for a theme, so the operator writes it by hand or it belongs in the vault's existing theme pages.

Other starter prompts (pick what fits):
- "What is broken or missing today across this domain?"
- "Which existing goals already belong to it — and which look adjacent but do not?"
- "Who feels the change — you, an operator, an agent, a downstream user?"
- Listen for adjacent-but-out-of-scope work — note these as Phase 4 Non-goal candidates.

**Hard gate to Phase 2**: you can state the domain in one sentence and name at least two separate deliverables that close it. If you cannot, ask one more question.

## Phase 2 — Explore (fan-out: 5 parallel searches + two membership checks)

**Fan-out**: in a single message, issue parallel `mcp__semantic-search__search_related` calls:

1. `"<rough idea> topic"` → existing topics with an overlapping domain — the duplicate gate's primary input
2. `"<rough idea> goals"` → existing goals that would become members
3. `"<rough idea> theme"` / `"<rough idea> objective"` → parent theme or objective candidates
4. `"<rough idea> adjacent"` → sibling topics and goals worth linking
5. `"<rough idea> example"` → vault examples worth quoting back during framing

**Fan-in**: build a context bundle:
- Top theme candidate(s) and objective candidate(s) (≤3)
- Existing topics scoring ≥ similarity threshold → **possible duplicates**
- Candidate member goals, each with its `status` / `phase` read from disk
- Example phrasings for Phase 3 framing

### Duplicate gate (hard)

If any **existing topic** has an overlapping domain, STOP and present via AskUserQuestion:

- **1 (Recommended on close match)** — Extend the existing topic `[[<title>]]` instead of creating a new one (open it, suggest which member goals and gate items to add)
- **2** — Create a separate topic (the existing one is adjacent but distinct; explain in one sentence why)
- **3** — Abort (the existing topic already covers this)

Do NOT advance past this gate silently. On 2, mention the adjacent topic in `# Related` automatically.

### Membership checks (hard)

Both are silent defects in the vault, so neither can be left to the audit:

- **Double declaration.** For every candidate member goal, grep the other topic pages for that goal's title. A goal already declared by a second topic makes two managers sweep one set with no arbitration — flag it in the bundle and resolve it in Phase 4 (drop the goal, or extend the existing topic per the gate above).
- **Goal, never task.** A candidate entry that is a task, not a goal, is inadmissible: topics contain goals. Either promote the work to a goal first (`/vault-cli:create-goal`) or drop it from the list.

## Phase 3 — Frame (fan-out: 3 lens subagents → fan-in: top-3 candidates)

**Fan-out**: spawn 3 parallel `Task` calls (general-purpose agent), each with a different framing lens. Each returns ONE outcome sentence and a one-line rationale.

- **Lens A — domain-impact**: "Frame this topic as the state of a domain, from the perspective of who feels it. Name the actor and what stops needing attention. No mechanism. ≤1 sentence."
- **Lens B — containment**: "Frame this topic as the set of deliverables it holds — name the several outcomes that together close it, without listing tasks. No mechanism. ≤1 sentence."
- **Lens C — theme-alignment**: "Given parent theme `<top candidate>`, frame this topic as the specific delta on that theme it delivers. No mechanism. ≤1 sentence."

Pass each subagent: the Phase 1 transcript + the Phase 2 context bundle + the outcome-vs-mechanism sniff-test rules from `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/goal-writing.md` § Summary.

**Fan-in** (main loop):
- Discard any candidate that fails the sniff test (mechanism leak: "via", "by", "through", verb-first activity opening like "Build / Refactor / Set up / Migrate")
- Dedupe semantic overlap (keep the strongest phrasing)
- If <3 distinct sniff-test-passing candidates survive, run one more Phase 1 probe and retry — do NOT show weak options
- Rank: prefer the lens most aligned with the user's "when is this finished?" answer from Phase 1

Present top 3 via AskUserQuestion (single-select), #1 recommended, with "Other (counter-propose)" implicit.

- "Other" with a counter-proposal → run through the sniff test → if it passes, lock; if it fails, rewrite and re-confirm
- **Tooling-category exception**: when the user counter-proposes a domain-shaped framing ("I have a fleet that …" / "I have a pipeline that …"), accept it as a tooling topic (the container IS the outcome), tighten phrasing if needed, and lock.

**Hard gate to Phase 4**: user confirmed the domain sentence. **No silent advance.**

## Phase 4 — Sharpen (linear)

Derive from the locked domain sentence + Phase 1 transcript + Phase 2 context bundle.

- **Title** — the domain, named for the end state and covering every symptom (see the vault's `[[Naming Guide]]`). A topic title is a domain, never a work item.

- **Success Criteria** — 2-5 binary checkboxes for the domain as a whole, each declaring an **evidence shape** (vocab from `$(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/goal-writing.md` § Evidence Shape per Success Criterion: exit code, log line, file content, HTTP response, state transition, metric delta, negative evidence, file artifact). These are the topic's own outcomes — never a restatement of a member goal's criteria; a copy adds a second place to keep in sync.

- **Completion Gate** — numbered `G1`, `G2`, … Each condition binary and observable, verified against disk facts and read-only live probes, never against the domain's narrative. This is the block a topic closes on, and it is a floor: an item nobody can verify keeps the topic open.

- **Scope → `## Goals`** — the membership declaration. Every entry is a goal, and names the gate item it closes:

  ```markdown
  - [[Member Goal A]] — closes G1: <the gate item this goal discharges>
  - [[Member Goal B]] — closes G2: <clause>
  ```

  Rules to encode in the page and check before writing it:
  - **No checkbox on a `## Goals` entry.** `- [ ] [[X]]` makes the list invisible to the sweep gate's parser, which renders 0 tracked tasks with no error and a complete-looking frame. Always `- [[X]] — closes G<n>: <clause>`.
  - **Every entry is a goal**, and every goal exists on disk; a missing goal is created first (`/vault-cli:create-goal`), never listed as a promise.
  - **No goal is declared by a second topic** (Phase 2 check).
  - **Membership is whole-goal**: listing a goal admits every task whose `goals:` names it. If a goal straddles domains, prefer splitting it over listing it.

- **Scope → `## Non-goals`** — surface the Phase 1 scope-creep candidates via AskUserQuestion (multiSelect): *"Which of these are OUT of scope?"* Target 3-7 concrete deferrals, each naming where the work lives instead.

- **Non-goals must include** "work that belongs to a member goal rather than the topic" when the interview surfaced any — a topic carries no `# Tasks` section, ever (containment invariant 3), so wanting one means a member goal is missing.

- **Parent theme or objective** — pre-fill from Phase 2 top candidates; confirm via AskUserQuestion if multiple plausible matches. Both optional: a standalone topic carries neither.

- **Impact** (one paragraph) — why this domain needs deliberate attention, quantified where possible. **Lead with the user's verbatim "when is this finished?" answer** if it is memorable; do not rewrite it for tone.

- **Status Summary** — hand-written `Progress` / `Current` / `Next` / `Blockers`, one line each. Never computed, never a dataview block.

- **Current Work** / **Results** — seeded empty (`none yet` / `nothing yet`), never invented.

### Write draft to disk + show Obsidian link

**Do NOT render the full draft in chat.** Write the file and let the user review in Obsidian's native rendering.

1. **Resolve target vault** via `vault-cli config list --output json` (never hardcode paths); resolve `topics_dir` from the same config, fallback `23 Topics`
2. **Check for filename collision** via Glob `<vault.path>/<topics_dir>/<Title>.md`. If the file already exists, NEVER silently overwrite — present via AskUserQuestion:
   - **1 (Recommended)** — Pick a different title (loops back to title generation)
   - **2** — Append a disambiguating suffix (`- v2`, `- <year>`) and retry
   - **3** — Open the existing topic (likely the one the duplicate gate should have caught)
   - **4** — Abort
3. **Write `<topics_dir>/<Title>.md`** with the Phase 4 content, frontmatter `status: backlog` and `page_type: topic` (the only required field), optional `themes:` / `objective:`, `created: <today>`. Canonical section order (from the vault's Topic Writing Guide):
   - `Tags: [[Topic]]` (+ theme tags)
   - Summary paragraph (the locked domain sentence + one optional quantification sentence)
   - `# Impact`
   - `# Status Summary`
   - `# Success Criteria`
   - `# Completion Gate`
   - `# Scope` with `## Goals` and `## Non-goals`
   - `# Current Work`
   - `# Results`
   - `# Related`
   - **No `# Tasks` section.**
4. **Back-link every member goal** — one call per goal. Both arguments are user-supplied text, so pass each as a single-quoted shell argument and refuse a name containing a single quote (`'`) rather than interpolating it:
   ```bash
   vault-cli goal add '<Member Goal>' topics '[[<Title>]]'
   ```
   A title carrying `'` is reported as a gap ("title contains a quote — rename it before writing") and the write stops; never build the call by pasting the title into a double-quoted string.
   The write is not done until every `## Goals` entry resolves from both directions: the topic lists it, and the goal's `topics:` names the topic. If `goal add` refuses the field, STOP and report — do not hand-edit frontmatter, and do not claim the write completed.
5. **Show the link inline** (single message, no chat-render of file content):

   ```
   Draft written: [<Title>](obsidian://open?vault=<vault>&file=<encoded-path>)
   Member goals back-linked: <n>/<n>
   Review in Obsidian — edit any section directly. Say "go" to advance to verify + audit.
   ```

6. **Wait for user "go"** before advancing.

**Hard gate to Phase 5**: file written with `status: backlog`, every member goal back-linked, and the user said "go" (the file may have been edited in Obsidian — Phase 6 re-reads before audit).

## Phase 5 — Verify (fan-out: 3 parallel forcing tests → fan-in: PASS or fix-list)

**Fan-out**: in a single message, run 3 parallel forcing tests as `Task` calls (or inline if simpler):

1. **Adversarial Laziness Test** — *"If the operator ticked every Success Criterion and gate item tomorrow without doing the work, would the domain feel done?"* If yes → list which criteria are under-specified.
2. **Membership traceability** — *"Does every `## Goals` entry name a gate item that exists, and does every gate item have a member goal that closes it?"* An unowned gate item, or an entry closing a gate item that is not numbered, is a fix.
3. **Hedge-word grep** — scan Summary + SCs + Gate + Non-goals for `should / appropriate / reasonable / as needed / if necessary / proper / correct`. Distinguish deferral from descriptive use — flag only deferrals.

**Fan-in**: consolidate into one of:
- **PASS** — all three clean → advance
- **FIX** — list specific edits needed → loop back to Phase 4 draft (re-show, re-approve)

### Scope check (linear, follows verify)

- Goals count 2-8 (a topic with one goal is a goal; above 8, the domain is probably two topics)
- Every member goal exists on disk and is not `completed`/`aborted` unless the page says why
- Title names a domain, not a work item; Summary names several deliverables
- No `# Tasks` section, and no `## Goals` entry carries a checkbox

If 3+ signals fail → the artifact is over-scoped or mis-typed. Use AskUserQuestion (KISS bias: collapse before split):

- **1 (Recommended)** — Collapse to fewer member goals, or demote to a goal via `/vault-cli:launch-goal`
- **2** — Split into two topics, one domain each (loop Phase 4 per split; Phase 1-3 stay reusable)
- **3** — Keep as is, recording why the signals are acceptable

## Phase 6 — Audit + status flip

### Re-read draft + audit + flip status on PASS

1. **Re-read** `<topics_dir>/<Title>.md` to capture any in-Obsidian edits
2. **Run the audit fan-out** on the disk content, not the original draft
3. **On audit PASS** (0 MAJOR): `vault-cli topic set "<Title>" status in_progress` — the status write only. `vault-cli topic work-on` is the operator's step (it assigns the topic and starts a manager session), so this command never runs it.
4. **On audit FAIL** (≥1 MAJOR): leave `status: backlog`; surface MAJOR findings; the user fixes in Obsidian (or via chat) and says "re-audit" — loop back to step 1

### Audit (fan-out: parallel auditors)

In a single message, run in parallel:

- `Task(subagent_type: "vault-cli:topic-manager-agent", ...)` — the topic tier's page-consistency check (required sections, `## Goals` shape, gate numbering, membership declared from both sides)
- `Task(subagent_type: "vault-cli:graph-auditor", ...)` — broken wikilinks, orphan page, theme/objective backlink integrity
- `mcp__semantic-search__search_related` against the locked domain sentence → final duplicate check (catches the topic the rough-idea search missed once the domain is locked)

Do **not** route this audit to `/supervisor:topic-verify`: it is manager-tier, and a worker session may not run it. The two agents above are worker-runnable and check the same page facts.

**Fan-in**: consolidate MAJOR (must-fix) and WARN (note) findings into one block.

### Print closing summary — rich launchpad

```
✅ Topic: [<Title>](obsidian://open?vault=<vault>&file=<encoded-path>)

Audit: MAJOR <n> / WARN <n><one-line WARN summary if non-trivial>
Membership: <n> goals listed, <n>/<n> back-linked · gate items G1–G<n>

📋 Member goals (existing — click to navigate):
  - [<Goal 1>](obsidian://...) — closes G1 (<status>/<phase>)
  - ...

Next:
  → /vault-cli:work-on-goal "<first member goal>" (or /supervisor:open "<Title>" for a topic manager)
  → or /vault-cli:create-goal "<missing goal>" when the interview named a member with no page
  → /supervisor:open "<Title>" when the operator wants a manager session
  (if MAJOR > 0: fix in Obsidian + say "re-audit" — the status flip gates on a clean audit)
```

**URL encoding rules**: `%20` for spaces, `%2F` for `/`, strip `.md`, vault name exactly as `vault-cli config list` prints it.

Skip the member-goal block if there are none (an empty namespace) — empty sections are noise.

</process>

<success_criteria>
- The type check ran in Phase 1: a one-deliverable answer routes to `/vault-cli:launch-goal`, never to a topic
- The duplicate gate ran in Phase 2 and stopped on an overlapping existing topic — extend / separate / abort, never silent
- The double-declaration check ran for every candidate member goal
- User explicitly confirmed the domain sentence in Phase 3 (no silent advance)
- Topic file exists with every required section, in order, and **no `# Tasks` section**
- Every `## Goals` entry reads `- [[Goal]] — closes G<n>: <clause>` with no checkbox, and every named `G<n>` exists in `# Completion Gate`
- Every member goal was back-linked with `vault-cli goal add <goal> topics "[[<Title>]]"`, and the count printed
- Phase 5 forcing tests (laziness + membership traceability + hedge) all PASS before audit
- Final audit (Phase 6) returns 0 MAJOR; on PASS, `status` flips `backlog` → `in_progress` via `vault-cli topic set`
</success_criteria>

<notes>
- **Mirrors `/launch-goal`** in shape (interview → explore → frame → sharpen → write → verify → audit), one level up in the hierarchy.
- **Position vs `create-goal`**: `create-goal` is the template fast-path; `launch-topic` is the rigorous front door for a domain. There is no `create-topic` — a topic page is written by this command or by hand.
- **Containment invariants are non-negotiable** (Topic Writing Guide): goals cannot contain goals, topics contain goals, topics carry no `# Tasks` section.
- **Voice:** stay terse during the interview. One question per turn, no preambles. Sharp questions, not a form.
</notes>
