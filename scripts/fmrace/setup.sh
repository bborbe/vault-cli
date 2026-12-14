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
YAML

echo "scratch vault: $VAULT"
echo "config:        $CFG"
