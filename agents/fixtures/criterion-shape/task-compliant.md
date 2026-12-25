---
page_type: task
status: in_progress
phase: planning
created: 2026-12-20
priority: 3
themes:
  - "[[Tooling]]"
---
Tags: [[Task]] [[Tooling]]

---
<!-- FIXTURE — not a real task. Constructed input for the criterion-shape check
     (agents/task-auditor.md § 6a, $(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md § Criterion Shape).
     Success Criteria carry an intent clause, an acceptance class, and —
     where the class is an optimization target — a stopping rule; no SC or DoD
     box manufactures closure.

     EXPECTED AUDIT OUTPUT: MAJOR: 0 — no criterion-shape finding. Any other
     non-MAJOR finding is incidental and out of scope for the check under test. -->

Rewrite the sample page's checklist so that every entry carries its owner, so a reader routes a missing entry without asking the author.

# Impact

The sample page is the template every new checklist is copied from; an entry without an owner sends the reader back to the author, which costs a round trip per missing entry.

# Success Criteria

- [ ] SC1: `grep -n '^- ' sample-page.md` lists the checklist entries with an `owner:` field — so that a reader routes a missing entry without asking the author. Class: hard invariant.
- [ ] SC2: `time ./build.sh` reports at most 60 seconds on three consecutive runs — so that the check fits inside the precommit window. Class: optimization target. Stopping rule: the operator approves "≤ 60 s on 3 consecutive runs" up front.

# Out of Scope

- Rewriting the sample page's prose
- Adding entries to the checklist

# Tasks

- [ ] Add the missing `owner:` fields to the sample page. — SC1
- [ ] Time `./build.sh` three times and record the seconds in `# Progress`. — SC2

# Progress

- Fixture created for the criterion-shape check.
