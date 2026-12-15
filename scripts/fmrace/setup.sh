#!/bin/sh
# Create the scratch vault and vault-cli config that harness2.py drives.
#
# Self-contained by design: everything lands beside this script, so the harness
# runs from a fresh clone without any uncommitted setup. The scratch vault is
# disposable — re-run this any time to reset it.
set -eu

HERE=$(cd "$(dirname "$0")" && pwd)
VAULT="$HERE/vault"
CFG="$HERE/config.yaml"

mkdir -p "$VAULT/25 Tasks" "$VAULT/24 Goals" "$VAULT/60 Periodic Notes/Daily" "$VAULT/50 Knowledge Base"

# A stub claude so `task work-on` / `goal work-on` freeze pairs can exercise the
# workon writer families without launching a real session.
cat > "$HERE/fake-claude.sh" <<'SH'
#!/bin/sh
echo '{"session_id":"stub-session","num_turns":1,"is_error":false,"result":"ok"}'
SH
chmod +x "$HERE/fake-claude.sh"

cat > "$CFG" <<YAML
current_user: bborbe
default_vault: fmrace
vaults:
    fmrace:
        path: $VAULT
        name: fmrace
        tasks_dir: 25 Tasks
        goals_dir: 24 Goals
        daily_dir: 60 Periodic Notes/Daily
        knowledge_dir: 50 Knowledge Base
        claude_script: $HERE/fake-claude.sh
YAML

echo "scratch vault: $VAULT"
echo "config:        $CFG"
