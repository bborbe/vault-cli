#!/usr/bin/env bash
#
# Tests for gating-box-count.sh, plus a guard for the bug that moved it out of
# the command body: a command that takes arguments must not contain a shell
# positional, because the harness replaces it with the argument text.
#
# Run from repo root (Makefile target `test`).

set -uo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT" || exit 2

SCRIPT=scripts/gating-box-count.sh
TMP=$(mktemp -d) || exit 2
trap 'rm -rf "$TMP"' EXIT

pass=0
fail=0

ok() { pass=$((pass + 1)); }
bad() {
	fail=$((fail + 1))
	echo "❌ $1" >&2
}

expect() { # expect <label> <want-output>, page on stdin
	local got
	cat >"$TMP/page.md"
	got=$(bash "$SCRIPT" "$TMP/page.md")
	if [ "$got" = "$2" ]; then ok; else bad "$1: want '$2', got '$got'"; fi
}

expect "all markers and bullets" "complete=2 in-progress=1 pending=2" <<'PAGE'
# Success Criteria
- [x] a
* [X] b
+ [/] c
  - [ ] nested
# Definition of Done
- [?] unknown marker
PAGE

expect "other sections are not counted" "complete=1 in-progress=0 pending=0" <<'PAGE'
# Success Criteria
- [x] a
# Tasks
- [ ] open row
# Success Criteria Notes
- [ ] not a gating section
PAGE

expect "a fence neither counts nor ends a section" "complete=0 in-progress=0 pending=1" <<'PAGE'
# Definition of Done
```bash
# a comment
- [ ] example
```
~~~
- [ ] example
~~~
- [ ] real
PAGE

expect "no gating section" "complete=0 in-progress=0 pending=0" <<'PAGE'
# Tasks
- [ ] a
PAGE

bash "$SCRIPT" "$TMP/missing.md" >/dev/null 2>&1
if [ $? -eq 2 ]; then ok; else bad "missing file must exit 2"; fi
bash "$SCRIPT" >/dev/null 2>&1
if [ $? -eq 2 ]; then ok; else bad "missing argument must exit 2"; fi

if grep -qF "$(basename "$SCRIPT")" commands/complete-task.md; then ok; else bad "complete-task.md does not call $SCRIPT"; fi

checked=0
for f in commands/*.md; do
	grep -q '^argument-hint:' "$f" || continue
	checked=$((checked + 1))
	if hits=$(grep -nE '\$[0-9]' "$f"); then
		bad "$f takes arguments and contains a shell positional: $hits"
	fi
done
if [ "$checked" -gt 0 ]; then ok; else bad "no command with an argument-hint found, so the guard checked nothing"; fi

if [ "$fail" -gt 0 ]; then
	echo "gating-box-count: $fail failed, $pass passed" >&2
	exit 1
fi
echo "✅ gating-box-count: $pass passed"
