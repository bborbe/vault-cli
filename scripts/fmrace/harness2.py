"""Reproduce the 2026-12-12 concurrent-write incidents with the real writers.

Modes (first argument):
  soak [N]         writer A = `task approve`, writer B = `task update` on the same
                   task file, N iterations (default 30). Pre-fix expectation: B's
                   stale snapshot lands over A's approval.
  freeze           SC3 freeze control: writer B (`task update`) is SIGSTOPped the
                   moment it holds the task-file lock; writer A (`task approve`)
                   must block on the lock until B resumes; after both finish the
                   approval must survive.
  goal [N]         SC4 goal-page leg: writer A appends a `# Progress` bullet to a
                   goal page, writer B runs `task update` on a task linked to that
                   goal (syncGoalCheckboxes writes the goal). Both markers must be
                   present afterwards, N iterations.
  goal-freeze      SC4 freeze control: same freeze as `freeze` on the goal-file
                   lock while writer B is in syncGoalCheckboxes.
  lockkey          cross-process lock-key check: two writers launched from two
                   different contexts ($TMPDIR differs, as between a launchd
                   worker and an interactive shell) must both block on the same
                   lock file the harness holds.

The 20 000-checkbox body in `soak` widens the read -> write window so the race is
deterministic. That is a test device, not the production shape: a real task's
window is the parse time of its own boxes.

The lock file path is computed exactly as `pkg/ops/lock.go` does:
$HOME/Library/Caches/vault-cli/locks/<sha256(abs target path)[:16 bytes]>.lock
"""

import fcntl
import hashlib
import os
import shutil
import signal
import subprocess
import sys
import threading
import time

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
GOALS = os.path.join(VAULT, "24 Goals")
TASK = "Probe Task"
PATH = os.path.join(TASKS, TASK + ".md")
GOAL = "Probe Goal"
GOAL_PATH = os.path.join(GOALS, GOAL + ".md")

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

GOAL_BASE = """---
page_type: goal
status: in_progress
phase: execution
---
Tags: [[Goal]]

---

# Success Criteria

- [ ] box 0

# Progress

- 2026-12-01 — baseline entry

# Notes

{pad}
""".format(pad="\n".join(f"- note {i}" for i in range(N_BOXES)))

GOAL_TASK_BASE = """---
page_type: task
status: in_progress
phase: execution
priority: 2
assignee: bborbe
task_identifier: 22222222-2222-2222-2222-222222222222
goals:
  - '[[Probe Goal]]'
---
Tags: [[Task]]

---

Probe task for the goal concurrency harness.

# Success Criteria

- [x] box 0

# Definition of Done

- [ ] y

# Tasks

- [ ] z
"""


def reset():
    with open(PATH, "w", encoding="utf-8") as f:
        f.write(BASE)


def reset_goal():
    with open(GOAL_PATH, "w", encoding="utf-8") as f:
        f.write(GOAL_BASE)
    with open(PATH, "w", encoding="utf-8") as f:
        f.write(GOAL_TASK_BASE)


def run(cmd):
    return subprocess.run([VAULT_CLI] + cmd, capture_output=True, text=True)


def lock_path(target):
    """Mirror pkg/ops/lock.go: user cache dir, sha256(abs path) first 16 bytes."""
    digest = hashlib.sha256(os.path.abspath(target).encode()).hexdigest()[:32]
    return os.path.expanduser(
        os.path.join("~/Library/Caches", "vault-cli", "locks", digest + ".lock")
    )


def try_lock_exclusive(path):
    """Return an fd holding LOCK_EX on path, or None if another process holds it."""
    os.makedirs(os.path.dirname(path), exist_ok=True)
    fd = os.open(path, os.O_CREAT | os.O_RDWR, 0o600)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        os.close(fd)
        return None
    return fd


def release(fd):
    try:
        fcntl.flock(fd, fcntl.LOCK_UN)
    finally:
        os.close(fd)


def wait_for_lock_held(proc, target, deadline_s=10.0):
    """Poll until proc holds target's lock, then SIGSTOP it. Returns True if frozen."""
    lpath = lock_path(target)
    deadline = time.time() + deadline_s
    while time.time() < deadline and proc.poll() is None:
        fd = try_lock_exclusive(lpath)
        if fd is None:
            # proc holds the lock: freeze it inside the critical section.
            os.kill(proc.pid, signal.SIGSTOP)
            return True
        release(fd)
        time.sleep(0.0002)
    return False


def print_header():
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


def soak(n):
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


def freeze_task():
    reset()
    b = subprocess.Popen(
        [VAULT_CLI, "--config", CFG, "--vault", "fmrace", "task", "update", TASK],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    if not wait_for_lock_held(b, PATH):
        b.wait()
        print("FAIL: could not catch writer B holding the task lock (too fast?)")
        return 1
    # Confirm B is stopped while holding the lock.
    fd = try_lock_exclusive(lock_path(PATH))
    if fd is not None:
        release(fd)
        os.kill(b.pid, signal.SIGCONT)
        b.wait()
        print("FAIL: writer B was not holding the lock while stopped")
        return 1
    print(f"writer B (pid {b.pid}) frozen holding the task lock")
    a = subprocess.Popen(
        [VAULT_CLI, "--config", CFG, "--vault", "fmrace", "task", "approve", TASK],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    time.sleep(1.0)
    blocked = a.poll() is None
    print(f"writer A blocked on the lock for 1.0s: {blocked}")
    if not blocked:
        os.kill(b.pid, signal.SIGCONT)
        b.wait()
        a.wait()
        print("FAIL: writer A was not blocked by the lock")
        return 1
    os.kill(b.pid, signal.SIGCONT)
    b.wait()
    a.wait()
    with open(PATH, encoding="utf-8") as f:
        content = f.read()
    approved = "approved_at:" in content
    planning = "phase: planning" in content
    ok = approved and planning and b.returncode == 0 and a.returncode == 0
    print(
        f"writer B rc={b.returncode} writer A rc={a.returncode} "
        f"approved_at={approved} planning={planning} -> {'OK' if ok else 'FAIL'}"
    )
    return 0 if ok else 1


def goal_iteration(i, lock_writer_a):
    reset_goal()
    marker_a = f"marker-a-{i}-{time.time_ns()}"
    marker_b = "- [x] box 0"

    def writer_b():
        return run(["--config", CFG, "--vault", "fmrace", "task", "update", TASK])

    def writer_a():
        # A session appending a Progress bullet: read the page, append the bullet,
        # write the whole file back. With lock_writer_a it takes the same file lock
        # vault-cli writers take (a cooperating writer); without it, it models the
        # non-locking session write.
        if lock_writer_a:
            fd = None
            while fd is None:
                fd = try_lock_exclusive(lock_path(GOAL_PATH))
                if fd is None:
                    time.sleep(0.0002)
            try:
                return append_progress(marker_a)
            finally:
                release(fd)
        return append_progress(marker_a)

    def append_progress(marker):
        with open(GOAL_PATH, encoding="utf-8") as f:
            content = f.read()
        content = content.rstrip("\n") + f"\n- 2026-12-15 — {marker}\n"
        with open(GOAL_PATH, "w", encoding="utf-8") as f:
            f.write(content)
        return subprocess.CompletedProcess([], 0, "", "")

    tb = threading.Thread(target=writer_b)
    ta = threading.Thread(target=writer_a)
    tb.start()
    ta.start()
    tb.join()
    ta.join()
    with open(GOAL_PATH, encoding="utf-8") as f:
        content = f.read()
    a_present = marker_a in content
    b_present = marker_b in content
    ok = a_present and b_present
    print(
        f"iter {i + 1:2d}: progress_bullet={a_present} checkbox_flip={b_present} "
        f"-> {'OK' if ok else 'FAIL: marker lost'}"
    )
    return ok


def goal_soak(n, lock_writer_a):
    fails = 0
    for i in range(n):
        if not goal_iteration(i, lock_writer_a):
            fails += 1
    print(f"\n{fails} of {n} iterations lost a marker")
    return 1 if fails else 0


def goal_freeze():
    reset_goal()
    b = subprocess.Popen(
        [VAULT_CLI, "--config", CFG, "--vault", "fmrace", "task", "update", TASK],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
    )
    if not wait_for_lock_held(b, GOAL_PATH):
        b.wait()
        print("FAIL: could not catch writer B holding the goal lock (too fast?)")
        return 1
    fd = try_lock_exclusive(lock_path(GOAL_PATH))
    if fd is not None:
        release(fd)
        os.kill(b.pid, signal.SIGCONT)
        b.wait()
        print("FAIL: writer B was not holding the goal lock while stopped")
        return 1
    print(f"writer B (pid {b.pid}) frozen holding the goal lock")
    # Writer A appends a Progress bullet while B is frozen; it takes the same lock,
    # so it must block until B resumes.
    marker_a = f"marker-a-{time.time_ns()}"
    a_done = threading.Event()

    def writer_a():
        fd2 = None
        while fd2 is None:
            fd2 = try_lock_exclusive(lock_path(GOAL_PATH))
            if fd2 is None:
                time.sleep(0.0002)
        try:
            with open(GOAL_PATH, encoding="utf-8") as f:
                content = f.read()
            content = content.rstrip("\n") + f"\n- 2026-12-15 — {marker_a}\n"
            with open(GOAL_PATH, "w", encoding="utf-8") as f:
                f.write(content)
        finally:
            release(fd2)
            a_done.set()

    ta = threading.Thread(target=writer_a)
    ta.start()
    time.sleep(1.0)
    blocked = not a_done.is_set()
    print(f"writer A blocked on the goal lock for 1.0s: {blocked}")
    os.kill(b.pid, signal.SIGCONT)
    b.wait()
    ta.join(timeout=10)
    with open(GOAL_PATH, encoding="utf-8") as f:
        content = f.read()
    a_present = marker_a in content
    b_present = "- [x] box 0" in content
    ok = blocked and a_present and b_present and b.returncode == 0
    print(
        f"writer B rc={b.returncode} progress_bullet={a_present} "
        f"checkbox_flip={b_present} -> {'OK' if ok else 'FAIL'}"
    )
    return 0 if ok else 1


def lockkey_check():
    """Two writers from different $TMPDIR contexts must both block on the lock the
    harness holds — proving they resolve the same lock path (UserCacheDir, not
    os.TempDir)."""
    reset()
    lpath = lock_path(PATH)
    fd = try_lock_exclusive(lpath)
    if fd is None:
        print(f"FAIL: harness could not acquire lock {lpath}")
        return 1
    base_env = dict(os.environ)
    env_worker = dict(base_env, TMPDIR="/tmp/fmrace-worker-tmp")
    env_shell = dict(base_env, TMPDIR="/var/tmp/fmrace-shell-tmp")
    os.makedirs("/tmp/fmrace-worker-tmp", exist_ok=True)
    os.makedirs("/var/tmp/fmrace-shell-tmp", exist_ok=True)
    b = subprocess.Popen(
        [VAULT_CLI, "--config", CFG, "--vault", "fmrace", "task", "update", TASK],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        env=env_worker,
    )
    a = subprocess.Popen(
        [VAULT_CLI, "--config", CFG, "--vault", "fmrace", "task", "approve", TASK],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        env=env_shell,
    )
    time.sleep(1.0)
    b_blocked = b.poll() is None
    a_blocked = a.poll() is None
    print(f"lock: {lpath}")
    print(f"worker-context writer blocked: {b_blocked}")
    print(f"shell-context writer blocked: {a_blocked}")
    release(fd)
    b.wait()
    a.wait()
    ok = b_blocked and a_blocked and b.returncode == 0 and a.returncode == 0
    print(f"-> {'OK' if ok else 'FAIL: writers did not share the lock key'}")
    return 0 if ok else 1


def main():
    os.makedirs(TASKS, exist_ok=True)
    os.makedirs(GOALS, exist_ok=True)
    print_header()
    mode = sys.argv[1] if len(sys.argv) > 1 else "soak"
    if mode == "freeze":
        return freeze_task()
    if mode == "goal-freeze":
        return goal_freeze()
    if mode == "lockkey":
        return lockkey_check()
    if mode == "goal":
        n = int(sys.argv[2]) if len(sys.argv) > 2 else 20
        return goal_soak(n, lock_writer_a=True)
    if mode == "goal-unlocked":
        n = int(sys.argv[2]) if len(sys.argv) > 2 else 20
        return goal_soak(n, lock_writer_a=False)
    if mode == "soak":
        n = int(sys.argv[2]) if len(sys.argv) > 2 else 30
        return soak(n)
    n = int(sys.argv[1]) if len(sys.argv) > 1 else 30
    return soak(n)


if __name__ == "__main__":
    sys.exit(main())
