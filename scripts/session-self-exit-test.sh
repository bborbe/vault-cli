#!/usr/bin/env bash
#
# Tests for session-self-exit.py — every branch that decides whether a worker
# may end its own process. The positive case is the only one that may kill a
# pane; each negative pins a condition that must refuse, because a wrong exit
# ends work in flight.
#
# Run from repo root (Makefile target `test`).

set -uo pipefail

ROOT=$(cd "$(dirname "$0")/.." && pwd) || exit 2
cd "$ROOT" || exit 2

SCRIPT=scripts/session-self-exit.py
SID=11111111-2222-3333-4444-555555555555

# Bind an ephemeral port instead of a fixed one. A hardcoded port collides with
# anything else already listening on the host, and the collision is silent: the
# stub server fails to bind, the test then reads whatever *is* on that port, and
# every "clear gate" case reads the 404 as "store unreadable". Observed
# 2026-10-20 — two unrelated processes held 18099 and `make test` was red on the
# host while green in CI.
free_port() {
	python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()'
}
PORT=$(free_port)
STORE_URL="http://127.0.0.1:$PORT"

TMP=$(mktemp -d)
trap 'kill "${SERVER_PID:-}" 2>/dev/null; wait "${SERVER_PID:-}" 2>/dev/null; rm -rf "$TMP"' EXIT

TASKS="$TMP/tasks"
SESSIONS="$TMP/sessions"
STATE="$TMP/attention"
GOALS="$TMP/goals"
TOPICS="$TMP/topics"
mkdir -p "$TASKS" "$SESSIONS" "$STATE" "$GOALS" "$TOPICS" "$TMP/store/api/1.0"

# The park-watch producer and its store. The guard fails OPEN when
# `park-event.py` is absent, so every fixture that must be refused needs a stub
# producer under `CLAUDE_CONFIG_DIR` — the YOLO container has none, and a fixture
# that relied on the host's copy would pass there by fail-open while refusing here.
PLUGROOT="$TMP/plugroot"
PARKSTORE="$TMP/park-events"
NOWATCH="$TMP/park-events-other"
EMPTYSTORE="$TMP/park-events-empty"
BADSTORE="$TMP/park-events-bad"
NOPRODUCER="$TMP/noproducer"
mkdir -p "$PLUGROOT/plugins/cache/claude-supervisor/supervisor/0.0.0/scripts" \
	"$PARKSTORE" "$NOWATCH" "$EMPTYSTORE" "$BADSTORE" "$NOPRODUCER" "$TMP/home"
: > "$PLUGROOT/plugins/cache/claude-supervisor/supervisor/0.0.0/scripts/park-event.py"

park_watch() { # park_watch <file> <session...> — one store record naming these sessions
	local file=$1
	shift
	python3 - "$file" "$@" <<'PY'
import json, sys
path, sessions = sys.argv[1], sys.argv[2:]
with open(path, "w", encoding="utf-8") as handle:
    json.dump({"event": "test-event", "sessions": sessions}, handle)
PY
}

# A watch naming this session (the positive control) and one naming only another
# session (the negative control: an unrelated watch must not satisfy the guard).
# Populated next to $OTHER below, which the second record needs.

# A live tab session: registry pid 4242 runs on ttys777, the tty WezTerm lists
# for pane 777. The tty match, not the registry entry, proves the pane is owned.
cat > "$SESSIONS/4242.json" <<EOF
{"pid": 4242, "sessionId": "$SID", "kind": "interactive"}
EOF
PANES="$TMP/panes.json"
PIDTTY="$TMP/pid-tty.json"
echo '[{"pane_id": 777, "tty_name": "/dev/ttys777"}, {"pane_id": 300, "tty_name": "/dev/ttys300"}]' > "$PANES"
echo '{"4242": "ttys777"}' > "$PIDTTY"

task() { # task <status> <phase> <open-box-count>
	local status=$1 phase=$2 boxes=${3:-0} i
	{
		echo "---"
		echo "status: $status"
		echo "phase: $phase"
		echo "claude_session_id: $SID"
		echo "---"
		echo ""
		echo "# Tasks"
		echo ""
		for ((i = 0; i < boxes; i++)); do echo "- [ ] open"; done
		echo "- [x] done"
	} > "$TASKS/Anchor.md"
}

handed_off_task() { # handed_off_task <status> <phase> <current-owner-sid>
	local status=$1 phase=$2 owner=$3
	{
		echo "---"
		echo "status: $status"
		echo "phase: $phase"
		echo "claude_session_id: $owner"
		echo "metrics_sessions:"
		echo "    - session_id: $SID"
		echo "      started_at: \"2026-10-20T11:51:47.321573+02:00\""
		echo "    - session_id: $owner"
		echo "      started_at: \"2026-10-20T11:52:00.000000+02:00\""
		echo "---"
		echo ""
		echo "# Tasks"
		echo ""
		echo "- [ ] open"
	} > "$TASKS/Anchor.md"
}

other_owner_task() { # other_owner_task <owner-sid> — no handoff record for $SID
	{
		echo "---"
		echo "status: in_progress"
		echo "phase: execution"
		echo "claude_session_id: $1"
		echo "metrics_sessions:"
		echo "    - session_id: $1"
		echo "      started_at: \"2026-10-20T11:52:00.000000+02:00\""
		echo "---"
		echo ""
		echo "# Tasks"
		echo ""
		echo "- [ ] open"
	} > "$TASKS/Anchor.md"
}

deferred_task() { # deferred_task <status> <phase> <defer-date> — the park shape
	local status=$1 phase=$2 defer=$3
	{
		echo "---"
		echo "status: $status"
		echo "phase: $phase"
		echo "claude_session_id: $SID"
		echo "defer_date: \"$defer\""
		echo "---"
		echo ""
		echo "# Tasks"
		echo ""
		echo "- [ ] open"
	} > "$TASKS/Anchor.md"
}

page() { # page <dir> <status> <claude_session_id> [defer-date] — a goal or topic page
	local dir=$1 status=$2 owner=$3 defer=${4:-}
	{
		echo "---"
		echo "status: $status"
		echo "phase: execution"
		echo "claude_session_id: $owner"
		echo "metrics_sessions:"
		echo "    - session_id: $SID"
		echo "      started_at: \"2026-11-04T10:00:00.000000+01:00\""
		[ -n "$defer" ] && echo "defer_date: \"$defer\""
		echo "---"
		echo ""
		echo "# Success Criteria"
		echo ""
		echo "- [ ] open"
	} > "$dir/Anchor Page.md"
}

cards() { # cards <json>
	printf '%s' "$1" > "$TMP/store/api/1.0/attention"
}

# The hook's per-session mint log, which carries the provenance the store drops.
# `mint <item-id> <kind> <event>` writes one `open` line for it.
mint() {
	printf '{"type":"open","item_id":"%s","kind":"%s","event":"%s"}\n' "$1" "$2" "$3" \
		>> "$STATE/$SID.events.jsonl"
}

mint_reset() {
	rm -f "$STATE/$SID.events.jsonl"
}

# `mint_raw` writes a literal line, so a fixture can carry a record captured from
# a real `<sid>.events.jsonl` rather than one this test invented. `mint` above is
# the three-key shorthand; this is the fidelity one.
mint_raw() {
	printf '%s\n' "$1" >> "$STATE/$SID.events.jsonl"
}

# The 18 keys the Stop hook actually writes, captured 2026-11-02 from a live log
# with the values replaced. A record missing any of them would still satisfy
# `mint`, which is exactly the drift this fixture exists to catch.
real_closer() { # real_closer <item-id> <cleared-by-event>
	{
		printf '{"item_id":"%s","session_id":"%s","kind":"question","tool_name":"",' "$1" "$SID"
		printf '"detail":"👤 You: pick — 1. one · 2. two","context":"","options":[{"label":"one"}],'
		printf '"answer_cardinality":"single","questions":[],"pane":777,"cwd":"/tmp",'
		printf '"transcript":"/tmp/t.jsonl","host":"host","agent_id":"","ts":1762000000.0,'
		printf '"event":"Stop","cleared_by":{"event":"%s"},"type":"open"}\n' "$2"
	} >> "$STATE/$SID.events.jsonl"
}

# Park instants are computed, never hardcoded: a literal date is in the future
# when it is written and in the past a month later, which turns the positive
# case red on a calendar boundary with no code change.
FUTURE=$(python3 -c 'from datetime import datetime, timedelta, timezone; print((datetime.now(timezone.utc) + timedelta(hours=1)).isoformat())')
PAST=$(python3 -c 'from datetime import datetime, timedelta, timezone; print((datetime.now(timezone.utc) - timedelta(hours=1)).isoformat())')
TOMORROW=$(python3 -c 'from datetime import date, timedelta; print(date.today() + timedelta(days=1))')
# The same instant without an offset: ambiguous by construction, so it must refuse
# whatever the calendar says. Computed for the same reason as FUTURE/PAST.
NAIVE=$(python3 -c 'from datetime import datetime, timedelta, timezone; print((datetime.now(timezone.utc) + timedelta(hours=1)).strftime("%Y-%m-%dT%H:%M:%S"))')
# The `Z` form is what a vault-cli-rewritten date scalar carries; pin it so a
# regression in the designator handling cannot pass unnoticed.
FUTURE_Z=$(python3 -c 'from datetime import datetime, timedelta, timezone; print((datetime.now(timezone.utc) + timedelta(hours=1)).strftime("%Y-%m-%dT%H:%M:%SZ"))')

pass=0
fail=0

run() { # run <want-exit> <label> [extra env...]
	local want=$1 label=$2
	shift 2
	local got=0
	env -i PATH="$PATH" \
		HOME="$TMP/home" CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$PARKSTORE" \
		SESSION_ID="$SID" SESSIONS_DIR="$SESSIONS" TASKS_ROOTS="$TASKS" GOALS_ROOTS="$GOALS" TOPICS_ROOTS="$TOPICS" \
		WEZTERM_PANE=777 WEZTERM_PANES_FILE="$PANES" PID_TTY_FILE="$PIDTTY" ATTENTION_STORE_URL="$STORE_URL" ATTENTION_STATE_DIR="$STATE" "$@" \
		python3 "$SCRIPT" --dry-run > "$TMP/out" 2>&1 || got=$?
	if [ "$got" -eq "$want" ]; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "❌ $label: want exit $want, got $got — $(cat "$TMP/out")" >&2
	fi
}

run_msg() { # run_msg <want-exit> <label> <expected-substring> [extra env...]
	local want=$1 label=$2 want_msg=$3
	shift 3
	local got=0
	env -i PATH="$PATH" \
		HOME="$TMP/home" CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$PARKSTORE" \
		SESSION_ID="$SID" SESSIONS_DIR="$SESSIONS" TASKS_ROOTS="$TASKS" GOALS_ROOTS="$GOALS" TOPICS_ROOTS="$TOPICS" \
		WEZTERM_PANE=777 WEZTERM_PANES_FILE="$PANES" PID_TTY_FILE="$PIDTTY" ATTENTION_STORE_URL="$STORE_URL" ATTENTION_STATE_DIR="$STATE" "$@" \
		python3 "$SCRIPT" --dry-run > "$TMP/out" 2>&1 || got=$?
	if [ "$got" -eq "$want" ] && grep -qF "$want_msg" "$TMP/out"; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "❌ $label: want exit $want and '$want_msg', got $got — $(cat "$TMP/out")" >&2
	fi
}

run_live() { # run_live <want-exit> <label> [extra env...] — exercises the kill path, no --dry-run
	local want=$1 label=$2
	shift 2
	local got=0
	env -i PATH="$TMP/bin:$PATH" \
		HOME="$TMP/home" CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$PARKSTORE" \
		SESSION_ID="$SID" SESSIONS_DIR="$SESSIONS" TASKS_ROOTS="$TASKS" GOALS_ROOTS="$GOALS" TOPICS_ROOTS="$TOPICS" \
		WEZTERM_PANE=777 WEZTERM_PANES_FILE="$PANES" PID_TTY_FILE="$PIDTTY" ATTENTION_STORE_URL="$STORE_URL" ATTENTION_STATE_DIR="$STATE" "$@" \
		python3 "$SCRIPT" > "$TMP/out" 2>&1 || got=$?
	if [ "$got" -eq "$want" ]; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "❌ $label: want exit $want, got $got — $(cat "$TMP/out")" >&2
	fi
}

# A failing `wezterm` proves the kill path reports a refusal rather than claiming success.
mkdir -p "$TMP/bin"
printf '#!/bin/sh\nexit 1\n' > "$TMP/bin/wezterm"
chmod +x "$TMP/bin/wezterm"

cards '[]'
python3 -m http.server "$PORT" --bind 127.0.0.1 --directory "$TMP/store" >/dev/null 2>&1 &
SERVER_PID=$!
server_up=0
for _ in $(seq 1 50); do
	if curl -sf "$STORE_URL/api/1.0/attention" >/dev/null 2>&1; then
		server_up=1
		break
	fi
	sleep 0.1
done
if [ "$server_up" -ne 1 ]; then
	echo "❌ stub attention store never answered on $STORE_URL" >&2
	exit 2
fi

# --- positive path
task completed done 0
run 0 "completed + phase done + zero boxes exits"

task aborted planning 3
run 0 "aborted exits even with open boxes"

# --- positive path: handed off to another session
OTHER=99999999-8888-7777-6666-555555555555

# The park-watch store records. A watch naming this session (the positive
# control) and one naming only another session (the negative control: an
# unrelated watch must not satisfy the guard). Plus a malformed record, a
# schema-drift record and three lock files beside a valid one — the valid record
# must still be found, and each bad file warned about exactly once.
park_watch "$PARKSTORE/watched.json" "$SID"
park_watch "$NOWATCH/other.json" "$OTHER"
printf '{"sessions": [\n' > "$BADSTORE/broken.json"
printf '{"event": "drifted"}\n' > "$BADSTORE/drifted.json"
: > "$BADSTORE/watched.json.lock"
: > "$BADSTORE/broken.json.lock"
: > "$BADSTORE/other.json.lock"
park_watch "$BADSTORE/watched.json" "$SID"
handed_off_task in_progress execution "$OTHER"
run_msg 0 "handed-off session exits while the task is still in progress" "SELF-EXIT: exit — handed off to $OTHER"

handed_off_task completed done "$OTHER"
run_msg 0 "handed-off session exits after the task goes terminal" "SELF-EXIT: exit — handed off to $OTHER"

# --- negative path: handed off but holding an open card
cards "[{\"item_id\":\"abc\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
handed_off_task in_progress execution "$OTHER"
run 10 "handed-off session with an open attention card refuses"
cards '[]'

# --- negative path: another owner and no handoff record for this session
other_owner_task "$OTHER"
run 10 "a task owned elsewhere with no handoff record refuses"

# --- negative path: the id appears only in the task body, never in frontmatter
{
	echo "---"
	echo "status: completed"
	echo "phase: done"
	echo "claude_session_id: $OTHER"
	echo "---"
	echo ""
	echo "# Tasks"
	echo ""
	echo "- [x] done"
	echo ""
	echo "Session $SID reviewed this task."
} > "$TASKS/Anchor.md"
run 10 "an id present only in the task body refuses"

# --- negative paths: the task is not terminal
task completed planning 0
run 10 "completed but phase is not done"

task completed done 2
run 10 "completed but open boxes remain"

task hold done 0
run 10 "hold is parked, not finished"

task in_progress execution 1
run_msg 10 "in_progress refuses" "task status is in_progress, not completed or aborted"

# --- positive path: the park shape — in_progress with a future defer_date
deferred_task in_progress execution "$FUTURE"
run_msg 0 "in_progress with a future defer_date exits" "SELF-EXIT: exit — Anchor.md is parked until $FUTURE"

# --- the guard: a park with no registered watch is refused, at both accept points
# SC3. Without this the session exits into silence and nothing ever wakes it.
deferred_task in_progress execution "$FUTURE"
run_msg 10 "an unwatched task park refuses" "no registered park watch names session $SID" \
	CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$EMPTYSTORE"

# An absent store is "no watch", never "fail open" — a fresh install creates the
# directory on the first register, so conflating the two would bypass the guard.
deferred_task in_progress execution "$FUTURE"
run_msg 10 "a missing store directory refuses, never fails open" "no registered park watch names session $SID" \
	CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$TMP/no-such-store"

# SC3's negative control: a valid watch naming a DIFFERENT session does not count.
deferred_task in_progress execution "$FUTURE"
run_msg 10 "a watch for another session does not count" "no registered park watch names session $SID" \
	CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$NOWATCH"

# SC2's positive control, and the tolerance rule: one malformed record, one
# schema-drift record and three lock files beside the valid one must neither
# break the guard nor hide the watch that names this session.
deferred_task in_progress execution "$FUTURE"
run_msg 0 "a watch naming the session survives malformed records and lock files" "parked until $FUTURE" \
	CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$BADSTORE"
for bad in broken.json drifted.json; do
	if [ "$(grep -c "$bad" "$TMP/out")" -eq 1 ]; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		echo "❌ a malformed store file is warned about exactly once: $bad — $(cat "$TMP/out")" >&2
	fi
done
if grep -q 'lock' "$TMP/out"; then
	fail=$((fail + 1))
	echo "❌ lock files are ignored silently — $(cat "$TMP/out")" >&2
else
	pass=$((pass + 1))
fi

# The guard is on the decision path, not the --dry-run branch: the real exit
# (no --dry-run, kill-pane reachable) must refuse identically. run_live asserts
# only the exit code, so the message check has to be that explicit grep.
deferred_task in_progress execution "$FUTURE"
run_live 10 "the live exit path is guarded too" \
	CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$EMPTYSTORE"
if grep -qF 'SELF-EXIT: stay' "$TMP/out"; then
	pass=$((pass + 1))
else
	fail=$((fail + 1))
	echo "❌ the live exit path prints the refusal — $(cat "$TMP/out")" >&2
fi

# --- fail-open is keyed on the PRODUCER's presence, never the store's readability
# (a) CLAUDE_CONFIG_DIR resolves to a root whose plugin cache has no park-event.py
deferred_task in_progress execution "$FUTURE"
run_msg 0 "no producer under CLAUDE_CONFIG_DIR fails open" "park guard fails open" \
	CLAUDE_CONFIG_DIR="$NOPRODUCER" PARK_EVENT_STATE_DIR="$PARKSTORE"
# (b) the container's shape: CLAUDE_CONFIG_DIR unset, the root derived from HOME
mkdir -p "$TMP/emptyhome"
deferred_task in_progress execution "$FUTURE"
run_msg 0 "no producer under a HOME-only root fails open" "park guard fails open" \
	HOME="$TMP/emptyhome" CLAUDE_CONFIG_DIR=

# --- negative path: a headless SDK query has no pane of its own
# It inherits its spawner's $WEZTERM_PANE, so the park branch must not accept it
# even though a registry entry exists — exiting would close the spawner's tab.
printf '{"pid": 4242, "sessionId": "%s", "kind": "interactive", "entrypoint": "sdk-cli"}\n' "$SID" > "$SESSIONS/4242.json"
deferred_task in_progress execution "$FUTURE"
run_msg 10 "a headless SDK query with a parked task refuses" "no pane of its own"
printf '{"pid": 4242, "sessionId": "%s", "kind": "interactive"}\n' "$SID" > "$SESSIONS/4242.json"

# --- negative paths: a defer_date that is not a future instant
deferred_task in_progress execution "$PAST"
run_msg 10 "in_progress with an elapsed defer_date refuses" "has already elapsed"

deferred_task in_progress execution "$TOMORROW"
run_msg 10 "in_progress with a date-only defer_date refuses" "is not a future instant"

deferred_task in_progress execution "not-a-date"
run_msg 10 "in_progress with an unparseable defer_date refuses" "is not a future instant"

deferred_task in_progress execution "$NAIVE"
run_msg 10 "in_progress with an offset-less defer_date refuses" "is not a future instant"

deferred_task in_progress execution "$FUTURE_Z"
run_msg 0 "a Z-suffixed future defer_date exits" "is parked until $FUTURE_Z"

# --- a deferred task still cannot exit through an open gate
deferred_task in_progress execution "$FUTURE"
cards "[{\"item_id\":\"abc\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a parked task with an open attention card refuses"
cards '[]'

# --- negative path: an open gate
task completed done 0
cards "[{\"item_id\":\"abc\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "open attention card for this session refuses"

cards "[{\"item_id\":\"abc\",\"producer_id\":\"someone-else\",\"state\":\"open\"}]"
run 0 "another session's card does not block"

# --- the closer-report carve-out
#
# A `Stop` closer is minted as a `question` with `cleared_by: {"event": "SessionEnd"}`,
# so only the session's own end clears it — refusing on it is a deadlock. The store
# cannot tell it from an ask (the watcher forwards neither `event` nor `cleared_by`),
# so the gate joins on `dedup_key` → the hook's own log.
task completed done 0

mint_reset
mint hookcloser question Stop
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"hookcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "a Stop closer report does not block the exit" "1 closer report(s) ignored"

mint hookask question PreToolUse
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"hookcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"},
       {\"item_id\":\"store2\",\"dedup_key\":\"hookask\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a real AskUserQuestion card still refuses alongside a closer"

mint_reset
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"hookcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an unreadable mint log refuses (fail-closed)"

# A closer line must not excuse an item the log does not know about.
mint hookcloser question Stop
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"unknown-id\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an item with no mint record refuses"

# --- fixture fidelity: the full captured record shape, and the older mint form
#
# `mint` writes only the three keys the implementation reads, so it agrees with
# the implementation by construction. These carry the whole captured key set.
mint_reset
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "a full captured closer record does not block the exit" "1 closer report(s) ignored"

# Older mints in the same append-only log declare `UserPromptSubmit`, not
# `SessionEnd`. The predicate keys on `event`, so both must be skipped.
mint_reset
real_closer oldcloser UserPromptSubmit
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"oldcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "an older UserPromptSubmit closer record does not block either" "1 closer report(s) ignored"

# --- corruption: the gate must refuse by name, never die with a traceback
mint_reset
mint_raw 'not json at all'
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "a malformed line is skipped, not fatal" "1 closer report(s) ignored"

mint_reset
mint_raw 'null'
mint_raw '123'
mint_raw '[1,2]'
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "valid-JSON non-object lines are skipped, not fatal" "1 closer report(s) ignored"

# A hook killed mid-write leaves a truncated multi-byte sequence.
mint_reset
printf '\xe2\x82\n' >> "$STATE/$SID.events.jsonl"
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "a truncated UTF-8 line is skipped, not fatal" "1 closer report(s) ignored"

mint_reset
mint_raw 'null'
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"store1\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a log with no usable record still refuses"

# The store is the other unguarded input: an object or array `dedup_key` is
# unhashable, and an uncaught TypeError would be a traceback, not a refusal.
mint_reset
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"dedup_key\":{\"a\":1},\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an unhashable dedup_key refuses by name, not with a traceback"

cards "[{\"item_id\":\"store1\",\"dedup_key\":[\"a\"],\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an array dedup_key refuses by name, not with a traceback"

# The same class on the log side: a non-scalar `item_id` is unhashable as a dict key.
mint_reset
mint_raw '{"type":"open","item_id":["x"]}'
mint_raw '{"type":"open","item_id":{"a":1}}'
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "an unhashable log item_id is skipped, not fatal" "1 closer report(s) ignored"

# And on the store side: `null` is legal JSON with no `.get`.
mint_reset
real_closer realcloser SessionEnd
cards "[null,
       {\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 0 "a null store element is skipped, not fatal" "1 closer report(s) ignored"

# Duplicate item_id: an id is a closer only if every record under it is one, so
# a later Stop mint sharing an id with a real ask cannot skip a live card.
mint_reset
mint dupe question PreToolUse
mint dupe question Stop
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"dupe\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an ask then a closer on one item_id still refuses"

mint_reset
mint dupe question Stop
mint dupe question PreToolUse
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"dupe\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a closer then an ask on one item_id still refuses"

# A Stop record that is not a question is not a closer.
mint_reset
mint stopidle idle Stop
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"stopidle\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a non-question Stop record refuses"

# A numeric dedup_key must not be coerced into matching a string item_id: `123`
# and `"123"` are different values, and only the latter can be a hook id.
mint_reset
mint 123 question Stop
cards "[{\"item_id\":\"store1\",\"dedup_key\":123,\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a numeric dedup_key does not coerce into a match"

# An absent or empty dedup_key cannot join, so it must refuse.
mint_reset
real_closer realcloser SessionEnd
cards "[{\"item_id\":\"store1\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an absent dedup_key refuses"

cards "[{\"item_id\":\"store1\",\"dedup_key\":\"\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "an empty dedup_key refuses"

# The OSError branch, faithfully: a directory where the log should be.
mint_reset
mkdir -p "$STATE/$SID.events.jsonl"
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run 10 "a directory in place of the mint log refuses"
rmdir "$STATE/$SID.events.jsonl"

# The production default path, never otherwise exercised: with ATTENTION_STATE_DIR
# empty and a HOME carrying no attention state, the gate must still fail closed.
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"realcloser\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
mkdir -p "$TMP/home"
run 10 "the default state dir with no mint log refuses" ATTENTION_STATE_DIR= HOME="$TMP/home"

mint_reset
cards '[]'

# --- negative path: the pane id is not a number
task completed done 0
run 10 "non-numeric pane id refuses" WEZTERM_PANE=abc

# --- negative path: kill-pane fails on a live run (no --dry-run)
task completed done 0
run_live 10 "a failing kill-pane reports a refusal, not success"

# --- the answered-question carve-out
#
# An AskUserQuestion card the store holds an answer for (`answered_at`) is over once
# the log shows a later main-thread `Stop`: the modal blocks its turn. The records
# carry the hook's own fields; `cleared_by` is present on every open record because
# it only names the event that WOULD clear the card.
ask() { # ask <item-id> [event] [agent-id]
	mint_raw "{\"type\":\"open\",\"item_id\":\"$1\",\"session_id\":\"$SID\",\"kind\":\"question\",\"tool_name\":\"AskUserQuestion\",\"event\":\"${2:-PreToolUse}\",\"agent_id\":\"${3:-}\",\"cleared_by\":{\"event\":\"PostToolUse\",\"tool\":\"AskUserQuestion\"}}"
}
turn_end() { # turn_end [agent-id]
	mint_raw "{\"type\":\"open\",\"item_id\":\"idle1\",\"session_id\":\"$SID\",\"kind\":\"idle\",\"tool_name\":\"\",\"event\":\"Stop\",\"agent_id\":\"${1:-}\",\"cleared_by\":{\"event\":\"UserPromptSubmit\"}}"
}
ask_card() { # ask_card <answered_at-json>
	cards "[{\"item_id\":\"store1\",\"dedup_key\":\"ask1\",\"producer_id\":\"$SID\",\"state\":\"open\",\"answered_at\":$1}]"
}
ANSWERED='"2026-12-20T21:18:52.79058Z"'

# The measured shape: both hook events open it, a notification follows, no close.
mint_reset
ask ask1 PermissionRequest
ask ask1 PreToolUse
mint notif permission Notification
turn_end
ask_card "$ANSWERED"
run_msg 0 "an answered question whose turn ended does not block the exit" "1 answered question(s) ignored"

ask_card null
run_msg 10 "an unanswered question still refuses after its turn ended" "open attention card store1"

mint_reset
ask ask1
ask_card "$ANSWERED"
run_msg 10 "an answered question whose turn has not ended refuses (cleared_by is not proof)" "open attention card store1"

mint_reset
ask ask1
turn_end
ask ask1
ask_card "$ANSWERED"
run_msg 10 "the same question asked again after a Stop is live again" "open attention card store1"

mint_reset
ask ask1
turn_end agent-7
ask_card "$ANSWERED"
run_msg 10 "a subagent's Stop does not prove the main thread's question ended" "open attention card store1"

mint_reset
ask ask1
mint ask1 permission PermissionRequest
turn_end
ask_card "$ANSWERED"
run_msg 10 "an id shared with a permission gate still refuses" "open attention card store1"

mint_reset
mint ask1 permission PermissionRequest
turn_end
ask_card "$ANSWERED"
run_msg 10 "an answered permission card still refuses" "open attention card store1"

mint_reset
ask_card "$ANSWERED"
run_msg 10 "an answered card with no log refuses" "open attention card store1"

mint_reset
ask ask1
turn_end
cards "[{\"item_id\":\"store1\",\"dedup_key\":\"ask1\",\"producer_id\":\"$SID\",\"state\":\"open\",\"answered_at\":$ANSWERED},
       {\"item_id\":\"store2\",\"dedup_key\":\"other\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
run_msg 10 "an answered question does not hide another open card" "open attention card store2"
mint_reset
cards '[]'

# --- negative path: the store cannot be read
task completed done 0
run 10 "unreachable attention store refuses" ATTENTION_STORE_URL="http://127.0.0.1:1"

# --- negative path: headless (no registry entry)
task completed done 0
mv "$SESSIONS/4242.json" "$TMP/4242.json.bak"
run 10 "headless session (no registry entry) refuses"
mv "$TMP/4242.json.bak" "$SESSIONS/4242.json"

# --- negative path: an inherited pane. A headless worker HAS a registry entry and
# a pid, but no controlling tty, and its $WEZTERM_PANE is its spawner's. The
# record says `entrypoint: cli` on purpose: no entrypoint read can refuse it, so
# only the tty match can.
task completed done 0
printf '{"pid": 4242, "sessionId": "%s", "kind": "interactive", "entrypoint": "cli"}\n' "$SID" > "$SESSIONS/4242.json"
echo '{"4242": "??"}' > "$PIDTTY"
run_msg 10 "an inherited pane (pid has no tty) refuses" "pane 777 is not owned by this session"
echo '{"4242": "ttys300"}' > "$PIDTTY"
run_msg 10 "a pane on another session's tty refuses" "pane 777 is not owned by this session"
echo '{"4242": "ttys777"}' > "$PIDTTY"
run_msg 10 "a pane wezterm does not list refuses" "pane 555 is not owned by this session" WEZTERM_PANE=555
run_msg 10 "an unreadable pane listing refuses" "wezterm lists no tty" WEZTERM_PANES_FILE="$TMP/missing.json"
run_msg 0 "the owning tab session (tty match) still exits" "pane 777"

# owns_pane() itself, in-process: same fixture, entrypoint `cli`, no tty for the pid.
echo '{"4242": "??"}' > "$TMP/inherited.json"
got=$(env -i PATH="$PATH" SESSIONS_DIR="$SESSIONS" WEZTERM_PANES_FILE="$PANES" \
	PID_TTY_FILE="$TMP/inherited.json" python3 -I -c '
import importlib.util, sys
spec = importlib.util.spec_from_file_location("sse", sys.argv[1])
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)
print(m.owns_pane(sys.argv[2], "777")[0])' "$ROOT/$SCRIPT" "$SID" 2>&1)
if [ "$got" = "False" ]; then
	pass=$((pass + 1))
else
	fail=$((fail + 1))
	echo "❌ owns_pane() on an inherited pane with entrypoint cli: want False, got $got" >&2
fi
printf '{"pid": 4242, "sessionId": "%s", "kind": "interactive"}\n' "$SID" > "$SESSIONS/4242.json"

# --- dtach-wrapped tab session. The pid runs on dtach's pty (ttys040); the
# dtach client ancestor carries the pane's tty (ttys777). Ownership is proven
# against that client's tty — the pid's own tty differs, which is the regression.
task completed done 0
echo '{"4242": "ttys040"}' > "$PIDTTY"
cat > "$TMP/dtach-chain.json" <<'EOF'
{"4242": {"ppid": 5000, "tty": "ttys040", "comm": "claude"},
 "5000": {"ppid": 5001, "tty": "??", "comm": "dtach"},
 "5001": {"ppid": 5002, "tty": "ttys777", "comm": "dtach"},
 "5002": {"ppid": 1, "tty": "ttys777", "comm": "-zsh"}}
EOF
run_msg 0 "a dtach-wrapped tab session exits via its dtach client's tty" "SELF-EXIT: exit" PROC_TREE_FILE="$TMP/dtach-chain.json"

# A dtach client attached to another pane must refuse — an over-broad "any dtach
# ancestor" accept would kill the wrong tab.
cat > "$TMP/dtach-other-pane.json" <<'EOF'
{"4242": {"ppid": 5000, "tty": "ttys040", "comm": "claude"},
 "5000": {"ppid": 5001, "tty": "??", "comm": "dtach"},
 "5001": {"ppid": 5002, "tty": "ttys300", "comm": "dtach"},
 "5002": {"ppid": 1, "tty": "ttys300", "comm": "-zsh"}}
EOF
run_msg 10 "a dtach client attached to another pane refuses" "dtach client pid 5001 tty /dev/ttys300" PROC_TREE_FILE="$TMP/dtach-other-pane.json"

# A detached dtach session (server with no attached client tty) refuses.
cat > "$TMP/dtach-detached.json" <<'EOF'
{"4242": {"ppid": 5000, "tty": "ttys040", "comm": "claude"},
 "5000": {"ppid": 1, "tty": "??", "comm": "dtach"}}
EOF
run_msg 10 "a detached dtach session refuses" "pane tty /dev/ttys777, pid 4242 tty /dev/ttys040" PROC_TREE_FILE="$TMP/dtach-detached.json"

# A non-dtach ancestor on the pane's tty is not an ownership proof: the pane tty
# must belong to a dtach client process itself.
cat > "$TMP/not-dtach-chain.json" <<'EOF'
{"4242": {"ppid": 5000, "tty": "ttys040", "comm": "claude"},
 "5000": {"ppid": 5001, "tty": "??", "comm": "claude-wrapper"},
 "5001": {"ppid": 5002, "tty": "ttys777", "comm": "-zsh"},
 "5002": {"ppid": 1, "tty": "ttys777", "comm": "-zsh"}}
EOF
run_msg 10 "an ancestor on the pane tty that is not dtach refuses" "pane tty /dev/ttys777, pid 4242 tty /dev/ttys040" PROC_TREE_FILE="$TMP/not-dtach-chain.json"

# Pane derivation with $WEZTERM_PANE unset follows the dtach client's tty too.
run_msg 0 "a dtach session with WEZTERM_PANE unset derives its pane from the client tty" "SELF-EXIT: exit" WEZTERM_PANE= PROC_TREE_FILE="$TMP/dtach-chain.json"
echo '{"4242": "ttys777"}' > "$PIDTTY"

# --- negative path: no anchor task
rm -f "$TASKS/Anchor.md"
run_msg 10 "no task, goal or topic carrying the session id refuses" "no task, goal or topic carries claude_session_id $SID"

# --- goal / topic anchor: consulted only when no task resolves the session
for kind in goal topic; do
	if [ "$kind" = goal ]; then dir=$GOALS; else dir=$TOPICS; fi
	page "$dir" in_progress "$SID"
	run_msg 10 "$kind: still the holder of an in_progress $kind refuses" "this session still holds the $kind"
	page "$dir" hold "$SID"
	run_msg 10 "$kind: hold is parked, not finished" "its status is hold"
	page "$dir" completed "$SID"
	run_msg 0 "$kind: a completed $kind exits, open boxes notwithstanding" "SELF-EXIT: exit — $kind $dir/Anchor Page.md is completed (session $SID)"
	page "$dir" aborted "$SID"
	run_msg 0 "$kind: an aborted $kind exits" "is aborted"
	page "$dir" in_progress "$OTHER"
	run_msg 0 "$kind: a handed-over $kind exits while still in_progress" "SELF-EXIT: exit — $kind $dir/Anchor Page.md handed off to $OTHER (session $SID)"
	page "$dir" in_progress "$SID" "$FUTURE"
	run_msg 0 "$kind: a $kind parked on a future defer_date exits" "parked until $FUTURE"
	page "$dir" in_progress "$SID" "$FUTURE"
	run_msg 10 "$kind: an unwatched park refuses" "no registered park watch names session $SID" \
		CLAUDE_CONFIG_DIR="$PLUGROOT" PARK_EVENT_STATE_DIR="$EMPTYSTORE"
	page "$dir" in_progress "$SID" "$PAST"
	run_msg 10 "$kind: an elapsed defer_date refuses" "has already elapsed"
	page "$dir" in_progress "$SID" "$TOMORROW"
	run_msg 10 "$kind: a date-only defer_date refuses" "is not a future instant"
	page "$dir" completed "$SID"
	cards "[{\"item_id\":\"abc\",\"producer_id\":\"$SID\",\"state\":\"open\"}]"
	run 10 "$kind: a completed $kind with an open attention card refuses"
	cards '[]'
	rm -f "$dir/Anchor Page.md"
done

# A task anchor wins over a goal anchor: a finished goal must not free a session
# whose own task is still open.
page "$GOALS" completed "$SID"
task in_progress execution 1
run_msg 10 "a live task anchor wins over a completed goal" "task status is in_progress"
rm -f "$GOALS/Anchor Page.md" "$TASKS/Anchor.md"

# Review finding 1: a task matched only by handover must not outrank a page the
# session still holds.
handed_off_task in_progress execution "$OTHER"
page "$GOALS" in_progress "$SID"
run_msg 10 "a handed-off task does not free a session that still holds a live goal" "this session still holds the goal"
rm -f "$GOALS/Anchor Page.md" "$TASKS/Anchor.md"

# Review finding 2: every held page must pass, not the first one found.
page "$GOALS" completed "$SID"
page "$TOPICS" in_progress "$SID"
run_msg 10 "a completed goal does not free a session that still holds a live topic" "this session still holds the topic"
page "$TOPICS" completed "$SID"
run_msg 0 "two held pages that are both completed exit" "goal $GOALS/Anchor Page.md is completed; topic $TOPICS/Anchor Page.md is completed"
rm -f "$GOALS/Anchor Page.md" "$TOPICS/Anchor Page.md"

# Review finding 3: an unreadable file refuses — it could be the live claim.
# A directory named `*.md`, not `chmod 000`: root reads a mode-000 file, so that
# shape would pass on a uid-0 runner for the wrong reason. `open()` on a directory
# raises IsADirectoryError for every uid.
page "$GOALS" completed "$SID"
mkdir "$TASKS/Unreadable.md"
run_msg 10 "an unreadable task file refuses before the goal fallback" "unreadable task file"
rmdir "$TASKS/Unreadable.md"
mkdir "$TOPICS/Unreadable.md"
run_msg 10 "an unreadable topic page refuses" "unreadable goal/topic page"
rmdir "$TOPICS/Unreadable.md"
rm -f "$GOALS/Anchor Page.md"

# A headless SDK query must not exit on ANY goal/topic anchor — completed, parked
# or handed over — because it would close its spawner's tab.
printf '{"pid": 4242, "sessionId": "%s", "kind": "interactive", "entrypoint": "sdk-cli"}\n' "$SID" > "$SESSIONS/4242.json"
page "$GOALS" in_progress "$SID" "$FUTURE"
run_msg 10 "a headless SDK query with a parked goal refuses" "no pane of its own"
page "$GOALS" completed "$SID"
run_msg 10 "a headless SDK query with a completed goal refuses" "no pane of its own"
page "$TOPICS" aborted "$SID"
rm -f "$GOALS/Anchor Page.md"
run_msg 10 "a headless SDK query with an aborted topic refuses" "no pane of its own"
rm -f "$TOPICS/Anchor Page.md"
page "$GOALS" in_progress "$OTHER"
run_msg 10 "a headless SDK query handed off a goal refuses" "no pane of its own"
printf '{"pid": 4242, "sessionId": "%s", "kind": "interactive"}\n' "$SID" > "$SESSIONS/4242.json"
rm -f "$GOALS/Anchor Page.md"

# The default-dir path: `config list --output json` omits an unset goals_dir /
# topics_dir, so the script must apply vault-cli's own defaults (`Goals`,
# `23 Topics`). Driven through a stub `vault-cli` with the roots overrides empty,
# so `vault_configs()` is the code under test.
mkdir -p "$TMP/stubbin" "$TMP/vault/Goals" "$TMP/vault/23 Topics"
printf '#!/bin/sh\nprintf %s\n' "'[{\"name\": \"v\", \"path\": \"$TMP/vault\", \"tasks_dir\": \"25 Tasks\"}]'" > "$TMP/stubbin/vault-cli"
chmod +x "$TMP/stubbin/vault-cli"
page "$TMP/vault/Goals" completed "$SID"
run_msg 0 "a vault with no goals_dir key resolves the default Goals dir" \
	"goal $TMP/vault/Goals/Anchor Page.md is completed" \
	PATH="$TMP/stubbin:$PATH" GOALS_ROOTS= TOPICS_ROOTS=
rm -f "$TMP/vault/Goals/Anchor Page.md"
page "$TMP/vault/23 Topics" in_progress "$SID"
run_msg 10 "a vault with no topics_dir key resolves the default 23 Topics dir" \
	"topic $TMP/vault/23 Topics/Anchor Page.md: this session still holds the topic" \
	PATH="$TMP/stubbin:$PATH" GOALS_ROOTS= TOPICS_ROOTS=
rm -f "$TMP/vault/23 Topics/Anchor Page.md"

# The id only in a goal's body is not a claim.
{
	echo "---"
	echo "status: completed"
	echo "claude_session_id: $OTHER"
	echo "---"
	echo ""
	echo "Session $SID once looked at this."
} > "$GOALS/Anchor Page.md"
run 10 "an id present only in a goal body refuses"
rm -f "$GOALS/Anchor Page.md"

if [ "$fail" -ne 0 ]; then
	echo "session-self-exit: $pass passed, $fail failed" >&2
	exit 1
fi
echo "session-self-exit: $pass passed"
