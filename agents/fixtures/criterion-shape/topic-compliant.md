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
     (commands/execute-topic.md § 5 check 5, docs/task-writing.md § Criterion
     Shape). Every Success Criterion and Completion Gate item carries an intent
     clause and an acceptance class; the ## Goals entry resolves to
     goal-compliant.md when the fixture is copied into a scratch vault.

     EXPECTED EXECUTE-TOPIC OUTPUT: all five structural checks pass. Any other
     finding is incidental and out of scope for the check under test. -->

The sample topic page carries every criterion and Completion Gate item with its intent clause and acceptance class, so the topic gate accepts it.

# Impact

The sample topic page is the template new topics are copied from; a criterion without its intent or class sends the reader back to the author.

# Success Criteria

- [ ] SC1: `grep -c 'so that' topic-compliant.md` returns ≥ 3 — so that every criterion names its intent. Class: hard invariant.
- [ ] SC2: `grep -c 'Class:' topic-compliant.md` returns ≥ 3 — so that every criterion declares its acceptance class. Class: hard invariant.

# Completion Gate

- [ ] G1: `grep -c 'so that' topic-compliant.md` returns ≥ 3 — so that every Completion Gate item names its intent. Class: hard invariant.

## Goals

- [[goal-compliant]] — the sample member goal

# Progress

- Fixture created for the criterion-shape check.
