---
page_type: topic
status: in_progress
phase: planning
created: 2026-12-20
priority: 3
---
Tags: [[Topic]] [[Tooling]]

---
<!-- FIXTURE — not a real topic. Constructed input for the criterion-shape check
     (commands/execute-topic.md § 5 check 5, $(go list -m -f '{{.Dir}}' github.com/bborbe/vault)/docs/task-writing.md § Criterion
     Shape). Both Success Criteria are compliant; Completion Gate item G1
     carries an intent clause but declares NO acceptance class.

     EXPECTED EXECUTE-TOPIC OUTPUT: refused — the fifth check (criterion shape)
     names the rule `acceptance-class` on G1; no phase mutation. Any other
     finding is incidental and out of scope for the check under test. -->

The sample topic page carries every criterion and Completion Gate item with its intent clause and acceptance class, so the topic gate accepts it.

# Impact

The sample topic page is the template new topics are copied from; a criterion without its intent or class sends the reader back to the author.

# Success Criteria

- [ ] SC1: `grep -c 'so that' topic-no-class.md` returns ≥ 3 — so that the criteria name their intent. Class: hard invariant.
- [ ] SC2: `grep -c 'Class:' topic-no-class.md` returns ≥ 3 — so that the criteria declare their acceptance class. Class: hard invariant.

# Completion Gate

- [ ] G1: `grep -c 'so that' topic-no-class.md` returns ≥ 3 — so that the Completion Gate item names its intent.

## Goals

- [[goal-compliant]] — the sample member goal

# Progress

- Fixture created for the criterion-shape check.
