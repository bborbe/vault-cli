#!/usr/bin/env bash
#
# Pins the topic-update log rule to the two artifacts that carry it:
# commands/update-topic.md and agents/topic-manager-agent.md.
#
# The rule: a /vault-cli:update-topic run that changed something writes ONE
# entry to the topic's log file with `vault-cli log append` and never appends
# to the page's `# Progress` section; a run that changed nothing writes nothing
# at all, so the page stays byte-identical. The rule has NO code — it lives in
# the command and agent prose, so the prose IS the implementation and a silent
# edit to it is a behaviour regression. Measured 2026-12-29: the command said
# "append a dated `# Progress` entry", and 485 round entries (730,812 of
# 802,694 bytes) accumulated on one topic page.
#
# Both directions are pinned — the changed direction (`vault-cli log append`)
# and the unchanged direction (`byte-identical`, no page write) — plus the
# absence of the superseded append wording in both artifacts. The self-checks
# run on throwaway copies: strip the log-append marker from ONE artifact and
# require exactly that artifact to be reported, then restore the old wording in
# another copy and require that one to be reported. A check that reported
# everything, or nothing, would satisfy the presence assertions without
# measuring anything.
#
# Run from repo root (Makefile target `test`).

set -uo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
# `|| exit` is load-bearing: this script runs WITHOUT `-e`, so a failed cd would
# otherwise continue and check the wrong tree.
cd "$ROOT" || exit 2

ARTIFACTS=(
	commands/update-topic.md
	agents/topic-manager-agent.md
)

CHANGED_MARKER='vault-cli log append'
VAULT_MARKER='--vault'
UNCHANGED_MARKER='byte-identical'
# The superseded wording: an instruction to append the page's `# Progress`.
OLD_PHRASES=(
	'append a dated `# Progress` entry'
	'Append `# Progress`'
	'appends the `# Progress` entry'
	'appends its own dated `# Progress` line'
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

# --- changed direction: both artifacts name the log-file write
check "every artifact names the changed-direction write" "" "$(missing_marker "$ROOT" "$CHANGED_MARKER")"

# --- the write names its vault, so a multi-vault config cannot land it elsewhere
check "every artifact passes --vault to the log append" "" "$(missing_marker "$ROOT" "$VAULT_MARKER")"

# --- unchanged direction: both artifacts state that an unchanged run writes nothing
check "every artifact states the unchanged run writes nothing" "" "$(missing_marker "$ROOT" "$UNCHANGED_MARKER")"

# --- the superseded wording is gone from both artifacts
check "no artifact carries the superseded Progress-append wording" "" "$(old_present "$ROOT")"

# --- self-check: strip the marker from ONE artifact and require exactly that one reported
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
for f in "${ARTIFACTS[@]}"; do
	mkdir -p "$TMP/$(dirname "$f")"
	cp "$ROOT/$f" "$TMP/$f"
done
STRIPPED=agents/topic-manager-agent.md
sed "s/vault-cli log append/STRIPPED/g" "$ROOT/$STRIPPED" >"$TMP/$STRIPPED"
check "self-check: only the stripped artifact is reported" "$STRIPPED" \
	"$(missing_marker "$TMP" "$CHANGED_MARKER")"

# --- self-check: the old wording is detected when it is present
printf '\nappend a dated `# Progress` entry\n' >>"$TMP/commands/update-topic.md"
check "self-check: the old wording is reported" "commands/update-topic.md" "$(old_present "$TMP")"

echo "update-topic-log-rule: $pass passed, $fail failed"
[ "$fail" -eq 0 ] || exit 1
