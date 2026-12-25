---
page_type: goal
status: in_progress
phase: planning
created: 2026-12-20
priority: 3
themes:
  - "[[Tooling]]"
---
Tags: [[Goal]] [[Tooling]]

---
<!-- FIXTURE — not a real goal. Constructed input for the criterion-shape check
     (agents/goal-auditor.md § 7a, $(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/goal-writing.md § Criterion Shape).
     Every Success Criterion is compliant; DoD2 requires the goal's tasks to be
     completed (a child-required box).

     EXPECTED AUDIT OUTPUT: a MAJOR finding naming the rule `child-required` on
     DoD2, and a `MAJOR: <n>` line with n ≥ 1. Any other finding is incidental
     and out of scope for the check under test. -->

The criteria on the sample goal page carry its intent clause and acceptance class, so a reader judges each criterion against the outcome it serves.

# Impact

The sample goal page is the template new goals are copied from; a criterion without its intent or class sends the reader back to the author, which costs a round trip per criterion.

# Status Summary

- **Progress:** 0/3 SC
- **Current:** fixture page awaiting the criterion-shape check
- **Next:** run the check
- **Blockers:** none

# Success Criteria

- [ ] SC1: `grep -c 'so that' goal-dod-requires-tasks.md` returns ≥ 3 — so that the criteria name their intent. Class: hard invariant.
- [ ] SC2: `time ./check.sh` reports at most 60 seconds on three consecutive runs — so that the check fits the planning window. Class: optimization target. Stopping rule: the operator approves "≤ 60 s on 3 consecutive runs" up front.
- [ ] SC3: `grep -c 'Class:' goal-dod-requires-tasks.md` returns ≥ 3 — so that the criteria declare their acceptance class. Class: hard invariant.

# Definition of Done

- [ ] DoD1: `gh -R bborbe/vault-cli release list` shows the release tag for the merged change.
- [ ] DoD2: Every task under this goal is completed

# Non-goals

- Rewriting the sample page's prose — separate concern
- Adding new fixture directories — out of scope
- Changing the release workflow — separate concern

# Tasks

- [ ] [[vault-cli Auditors and Plan Gates Enforce Criterion Class and Reject Closure Boxes]] — closes SC1

# Progress

- Fixture created for the criterion-shape check.
