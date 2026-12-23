#!/usr/bin/env bash
#
# Count the checkboxes in a task page's two gating sections, `# Success Criteria`
# and `# Definition of Done`. Used by /vault-cli:complete-task step 2a.
#
# Usage:   gating-box-count.sh <task-file>
# Prints:  complete=N in-progress=N pending=N
# Exits:   0 = counted
#          2 = usage or input error (file missing) — NOT the same as "zero open"
#
# Why a script and not an inline snippet: the harness replaces shell positionals
# in a command body with the command's arguments before the session reads it, so
# an inline awk whose line variable is `$0` arrives with the task name in its
# place and cannot run.
#
# Counting rules, matching the CLI gate:
#   - Fenced code blocks are skipped, so a `# ` line inside a fence neither
#     counts nor ends a section.
#   - Any bullet (`-`, `*`, `+`) counts. `[x]`/`[X]` is complete, `[/]` is
#     in-progress, any other marker is pending.

set -euo pipefail

if [ "$#" -ne 1 ]; then
	echo "usage: $(basename "$0") <task-file>" >&2
	exit 2
fi
if [ ! -f "$1" ]; then
	echo "file not found: $1" >&2
	exit 2
fi

awk '
	{
		trimmed = $0
		sub(/^[[:space:]]+/, "", trimmed)
		if (fence == "") {
			if (trimmed ~ /^```/) { fence = "`"; next }
			if (trimmed ~ /^~~~/) { fence = "~"; next }
		} else {
			if (index(trimmed, fence fence fence) == 1) { fence = "" }
			next
		}
		if ($0 ~ /^# /) {
			gating = ($0 == "# Success Criteria" || $0 == "# Definition of Done")
			next
		}
		if (gating && $0 ~ /^[[:space:]]*[-*+][[:space:]]+\[.\]/) {
			marker = substr($0, index($0, "[") + 1, 1)
			if (marker == "x" || marker == "X") complete++
			else if (marker == "/") inprogress++
			else pending++
		}
	}
	END { printf "complete=%d in-progress=%d pending=%d\n", complete, inprogress, pending }
' "$1"
