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
     Nine well-formed Success Criteria — each carries an intent clause and an
     acceptance class — so the ~7-criteria guidance is a NOTE, never a MAJOR.

     EXPECTED AUDIT OUTPUT: MAJOR: 0 — no criterion-shape finding — plus a note
     citing the ~7 guidance ("Aim for about seven criteria per item"). Any
     other non-MAJOR finding is incidental and out of scope for the check under
     test. -->

The criteria on the sample goal page carry its intent clause and acceptance class, so a reader judges each criterion against the outcome it serves.

# Impact

The sample goal page is the template new goals are copied from; a criterion without its intent or class sends the reader back to the author, which costs a round trip per criterion.

# Status Summary

- **Progress:** 0/9 SC
- **Current:** fixture page awaiting the criterion-shape check
- **Next:** run the check
- **Blockers:** none

# Success Criteria

- [ ] SC1: `grep -c 'so that' goal-nine-criteria-compliant.md` returns ≥ 9 — so that the criteria name their intent. Class: hard invariant.
- [ ] SC2: `grep -c 'Class:' goal-nine-criteria-compliant.md` returns ≥ 9 — so that the criteria declare their acceptance class. Class: hard invariant.
- [ ] SC3: `ls goal-nine-criteria-compliant.md` exits 0 — so that the fixture page exists for the check. Class: hard invariant.
- [ ] SC4: `grep -c '^- \[ \] SC' goal-nine-criteria-compliant.md` returns 9 — so that the fixture carries its nine criteria. Class: hard invariant.
- [ ] SC5: `grep -c 'Stopping rule:' goal-nine-criteria-compliant.md` returns ≥ 1 — so that the optimization target names its stopping rule. Class: hard invariant.
- [ ] SC6: `time ./check.sh` reports at most 60 seconds on three consecutive runs — so that the check fits the planning window. Class: optimization target. Stopping rule: the operator approves "≤ 60 s on 3 consecutive runs" up front.
- [ ] SC7: `grep -c 'Inflow stop:' goal-nine-criteria-compliant.md` returns ≥ 1 — so that a count criterion names its mechanical inflow stop. Class: hard invariant.
- [ ] SC8: `grep -c '^# ' goal-nine-criteria-compliant.md` returns ≥ 6 — so that the required goal sections are present. Class: hard invariant.
- [ ] SC9: `grep -c 'closes SC' goal-nine-criteria-compliant.md` returns ≥ 1 — so that the task entry names the criterion it closes. Class: hard invariant.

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
