#!/usr/bin/env bash
#
# Pins the worker log rule to the four worker-facing artifacts that carry it:
# agents/task-creator.md, agents/task-writer.md, commands/plan-task.md and
# commands/sync-progress.md.
#
# The rule: a worker log entry goes to the task's log file with
# `vault-cli log append`, never to the page's `# Progress` section, and a newly
# created task page carries no `# Progress` section (the `Log: [[<task> Log]]`
# link is added by `log append`). The rule has NO code — it lives in the
# command and agent prose, so the prose IS the implementation and a silent edit
# to it is a behaviour regression. Measured 2026-12-29: 44% of the bytes in
# `25 Tasks/` sat in `# Progress` sections.
#
# The check runs on throwaway copies: strip the log-append marker from ONE
# artifact and require exactly that artifact to be reported, then restore the
# old wording in another copy and require that one to be reported. A check that
# reported everything, or nothing, would satisfy the presence assertions
# without measuring anything.
#
# Run from repo root (Makefile target `test`).

set -uo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
# `|| exit` is load-bearing: this script runs WITHOUT `-e`, so a failed cd would
# otherwise continue and check the wrong tree.
cd "$ROOT" || exit 2

ARTIFACTS=(
	agents/task-creator.md
	agents/task-writer.md
	commands/plan-task.md
	commands/sync-progress.md
)

CHANGED_MARKER='vault-cli log append'
VAULT_MARKER='--vault'
# The superseded wording: an instruction to append the page's `# Progress`.
OLD_PHRASES=(
	'records its necessity verdict in `# Progress`'
	'a dated `# Progress` entry'
	"record it in the task's \`# Progress\`"
	'Find or create `## Results` / `## Progress`'
)

pass=0
fail=0

check() { # check <label> <want> <got>
	local label=$1 want=$2 got=$3
	if [ "$want" = "$got" ]; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "❌ $label: want [$want], got [$got]" >&2
	fi
}

# missing_marker <root> <marker> — artifacts under <root> that do NOT carry <marker>.
missing_marker() {
	local root=$1 marker=$2 f
	for f in "${ARTIFACTS[@]}"; do
		grep -qF -- "$marker" "$root/$f" 2>/dev/null || printf '%s\n' "$f"
	done
}

# old_present <root> — artifacts under <root> that still carry a superseded phrase.
old_present() {
	local root=$1 f p
	for f in "${ARTIFACTS[@]}"; do
		for p in "${OLD_PHRASES[@]}"; do
			if grep -qF -- "$p" "$root/$f" 2>/dev/null; then
				printf '%s\n' "$f"
				break
			fi
		done
	done
}

# --- every artifact names the log-file write
check "every artifact names the log-file write" "" "$(missing_marker "$ROOT" "$CHANGED_MARKER")"

# --- the write names its vault, so a multi-vault config cannot land it elsewhere
check "every artifact passes --vault to the log append" "" "$(missing_marker "$ROOT" "$VAULT_MARKER")"

# --- the superseded wording is gone from every artifact
check "no artifact carries the superseded Progress-append wording" "" "$(old_present "$ROOT")"

# --- self-check: strip the marker from ONE artifact and require exactly that one reported
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
for f in "${ARTIFACTS[@]}"; do
	mkdir -p "$TMP/$(dirname "$f")"
	cp "$ROOT/$f" "$TMP/$f"
done
STRIPPED=agents/task-writer.md
sed "s/vault-cli log append/STRIPPED/g" "$ROOT/$STRIPPED" >"$TMP/$STRIPPED"
check "self-check: only the stripped artifact is reported" "$STRIPPED" \
	"$(missing_marker "$TMP" "$CHANGED_MARKER")"

# --- self-check: the old wording is detected when it is present
printf '\nappend a dated `# Progress` entry\n' >>"$TMP/commands/plan-task.md"
check "self-check: the old wording is reported" "commands/plan-task.md" "$(old_present "$TMP")"

echo "worker-log-rule: $pass passed, $fail failed"
[ "$fail" -eq 0 ] || exit 1
