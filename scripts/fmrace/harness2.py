"""Reproduce incident 1 with the real writers.

Writer A: `vault-cli task approve` — fresh read, writes phase=planning + approved_at.
Writer B: `vault-cli task update` — pkg/ops/update.go reads at :54, computes
          statusFromProgress at :131 (returns `next` when no box is ticked), then
          writes the whole file from that snapshot at :92.

Expected on the current build: B's snapshot (phase todo, no approved_at) lands over
A's, so the row ends at the snapshot's phase with `status: next` and approved_at
absent — incident 1 verbatim.

The 20 000-checkbox body widens the read -> write window so the race is
deterministic. That is a test device, not the production shape: a real task's
window is the parse time of its own boxes.
"""

import hashlib
import os
import shutil
import subprocess
import sys
import threading

HERE = os.path.dirname(os.path.abspath(__file__))
# Self-contained: both paths default next to this script, so the harness runs from
# the repo after scripts/fmrace/setup.sh has created the scratch vault.
VAULT = os.environ.get("FMRACE_VAULT", os.path.join(HERE, "vault"))
CFG = os.environ.get("FMRACE_CONFIG", os.path.join(HERE, "config.yaml"))
# The binary under test is pinned by the caller, so a run cannot silently execute a
# different build than the one the log claims. Set VAULT_CLI to the path; the run
# prints the resolved path and its sha256 into the log.
VAULT_CLI = os.environ.get("VAULT_CLI", "vault-cli")
TASKS = os.path.join(VAULT, "25 Tasks")
TASK = "Probe Task"
PATH = os.path.join(TASKS, TASK + ".md")

N_BOXES = 20000

BASE = """---
page_type: task
status: next
phase: todo
priority: 2
assignee: bborbe
task_identifier: 11111111-1111-1111-1111-111111111111
---
Tags: [[Task]]

---

Probe task for the frontmatter concurrency harness.

# Success Criteria

{boxes}

# Definition of Done

- [ ] y

# Tasks

- [ ] z
""".format(boxes="\n".join(f"- [ ] box {i}" for i in range(N_BOXES)))


def reset():
    with open(PATH, "w", encoding="utf-8") as f:
        f.write(BASE)


def run(cmd):
    return subprocess.run([VAULT_CLI] + cmd, capture_output=True, text=True)


def main():
    os.makedirs(TASKS, exist_ok=True)
    resolved = shutil.which(VAULT_CLI) or VAULT_CLI
    with open(resolved, "rb") as f:
        sha = hashlib.sha256(f.read()).hexdigest()
    print(f"binary: {resolved} sha256={sha}")
    head = subprocess.run(
        ["git", "-C", os.path.dirname(HERE), "rev-parse", "--short", "HEAD"],
        capture_output=True,
        text=True,
    ).stdout.strip()
    print(f"repo head: {head or 'unknown'}")
    n = int(sys.argv[1]) if len(sys.argv) > 1 else 30
    fails = 0
    counted = 0
    for i in range(n):
        reset()
        results = {}

        def writer(name, args):
            results[name] = run(["--config", CFG, "--vault", "fmrace"] + args)

        tb = threading.Thread(target=writer, args=("update", ["task", "update", TASK]))
        ta = threading.Thread(target=writer, args=("approve", ["task", "approve", TASK]))
        tb.start()
        ta.start()
        tb.join()
        ta.join()

        with open(PATH, encoding="utf-8") as f:
            content = f.read()
        approved = "approved_at:" in content
        planning = "phase: planning" in content
        update_ok = results["update"].returncode == 0
        approve_ok = results["approve"].returncode == 0
        # Both writers must have succeeded. An iteration where either errored proves
        # nothing — a failed approve leaves no approved_at to lose — so it is never
        # counted as a pass or a revert.
        valid = update_ok and approve_ok
        ok = approved and planning and valid
        print(
            f"iter {i + 1:2d}: update_rc={results['update'].returncode} "
            f"approve_rc={results['approve'].returncode} "
            f"approved_at={approved} planning={planning} "
            f"-> {'OK' if ok else 'FAIL: reverted' if valid else 'INVALID: a writer failed'}"
        )
        if valid:
            counted += 1
            if not ok:
                fails += 1
    invalid = n - counted
    print(f"\n{fails} of {counted} valid iterations reverted the approval")
    if invalid:
        print(f"{invalid} iteration(s) excluded: a writer exited non-zero")
    return 1 if fails or invalid else 0


if __name__ == "__main__":
    sys.exit(main())
