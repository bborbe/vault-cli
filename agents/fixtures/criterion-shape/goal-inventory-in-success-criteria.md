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
     SC1 and SC3 are compliant; the `# Success Criteria` section also carries a
     checkbox inventory (a checklist of sample pages inside the gating section).

     EXPECTED AUDIT OUTPUT: a MAJOR finding naming the rule `no-inventory` on
     the checkbox inventory inside `# Success Criteria`, and a `MAJOR: <n>` line
     with n ≥ 1. Any other finding is incidental and out of scope for the check
     under test. -->

The criteria on the sample goal page carry its intent clause and acceptance class, so a reader judges each criterion against the outcome it serves.

# Impact

The sample goal page is the template new goals are copied from; a criterion without its intent or class sends the reader back to the author, which costs a round trip per criterion.

# Status Summary

- **Progress:** 0/3 SC
- **Current:** fixture page awaiting the criterion-shape check
- **Next:** run the check
- **Blockers:** none

# Success Criteria

- [ ] SC1: `grep -c 'so that' goal-inventory-in-success-criteria.md` returns ≥ 3 — so that the criteria name their intent. Class: hard invariant.
- [ ] SC2: `grep -c 'Class:' goal-inventory-in-success-criteria.md` returns ≥ 3 — so that the criteria declare their acceptance class. Class: hard invariant.
- [ ] SC3: `ls sample-page.md` exits 0 — so that the sample page exists for the check. Class: hard invariant.
  - [ ] page-a.md
  - [ ] page-b.md

# Definition of Done

- [ ] DoD1: `gh -R bborbe/vault-cli release list` shows the release tag for the merged change.
- [ ] DoD2: `ls -dt plugins/cache/vault-cli/vault-cli/*/.in_use/* | head -1` resolves the release version directory.

# Non-goals

- Rewriting the sample page's prose — separate concern
- Adding new fixture directories — out of scope
- Changing the release workflow — separate concern

# Tasks

- [ ] [[vault-cli Auditors and Plan Gates Enforce Criterion Class and Reject Closure Boxes]] — closes SC1

# Progress

- Fixture created for the criterion-shape check.
