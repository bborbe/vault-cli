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
     declares its class as an optimization target but carries NO stopping rule.

     EXPECTED EXECUTE-TOPIC OUTPUT: refused — the fifth check (criterion shape)
     names the rule `stopping-rule` on G1; no phase mutation. Any other finding
     is incidental and out of scope for the check under test. -->

The sample topic page carries every criterion and Completion Gate item with its intent clause and acceptance class, so the topic gate accepts it.

# Impact

The sample topic page is the template new topics are copied from; a criterion without its intent or class sends the reader back to the author.

# Success Criteria

- [ ] SC1: `grep -c 'so that' topic-target-no-stopping-rule.md` returns ≥ 3 — so that the criteria name their intent. Class: hard invariant.
- [ ] SC2: `grep -c 'Class:' topic-target-no-stopping-rule.md` returns ≥ 3 — so that the criteria declare their acceptance class. Class: hard invariant.

# Completion Gate

- [ ] G1: `time ./check.sh` reports at most 60 seconds on three consecutive runs — so that the check fits the planning window. Class: optimization target.

## Goals

- [[goal-compliant]] — the sample member goal

# Progress

- Fixture created for the criterion-shape check.
