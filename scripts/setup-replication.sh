#!/bin/bash
set -e

CONFIG_FILE="${1:-$(dirname "$0")/replication-config.json}"

[ ! -f "$CONFIG_FILE" ] && echo "Config not found: $CONFIG_FILE" && exit 1
command -v jq &>/dev/null || { echo "jq is required"; exit 1; }

read_config() { jq -r "$1" "$CONFIG_FILE"; }

LEGACY_HOST=$(read_config '.legacy.host')
LEGACY_PORT=$(read_config '.legacy.port')
LEGACY_DB=$(read_config '.legacy.database')
LEGACY_USER=$(read_config '.legacy.user')
LEGACY_PASS=$(read_config '.legacy.password')
LEGACY_DOCKER=$(read_config '.legacy.docker_host')

HARMONY_HOST=$(read_config '.harmony.host')
HARMONY_PORT=$(read_config '.harmony.port')
HARMONY_DB=$(read_config '.harmony.database')
HARMONY_USER=$(read_config '.harmony.user')
HARMONY_PASS=$(read_config '.harmony.password')
HARMONY_DOCKER=$(read_config '.harmony.docker_host')

legacy_psql() { PGPASSWORD="$LEGACY_PASS" psql -h "$LEGACY_HOST" -p "$LEGACY_PORT" -U "$LEGACY_USER" -d "$LEGACY_DB" "$@"; }
harmony_psql() { PGPASSWORD="$HARMONY_PASS" psql -h "$HARMONY_HOST" -p "$HARMONY_PORT" -U "$HARMONY_USER" -d "$HARMONY_DB" "$@"; }

echo "Setting up replication: legacy <-> harmony"

# Verify wal_level
for db in "legacy" "harmony"; do
    if [ "$db" = "legacy" ]; then WAL=$(legacy_psql -t -c "SHOW wal_level;" | xargs); else WAL=$(harmony_psql -t -c "SHOW wal_level;" | xargs); fi
    [ "$WAL" != "logical" ] && echo "Error: wal_level must be 'logical' on $db" && exit 1
done

# Legacy -> Harmony (copy existing data from legacy)
LEGACY_CONN="host=$LEGACY_DOCKER port=5432 user=$LEGACY_USER password=$LEGACY_PASS dbname=$LEGACY_DB"
legacy_psql -c "CREATE PUBLICATION pub_to_harmony FOR ALL TABLES;" 2>/dev/null || echo "Publication 'pub_to_harmony' exists"
harmony_psql -c "CREATE SUBSCRIPTION sub_from_legacy CONNECTION '$LEGACY_CONN' PUBLICATION pub_to_harmony WITH (copy_data = true, origin = none);" || echo "Subscription 'sub_from_legacy' failed or exists"

# Harmony -> Legacy (don't copy data back - would cause duplicates)
HARMONY_CONN="host=$HARMONY_DOCKER port=5432 user=$HARMONY_USER password=$HARMONY_PASS dbname=$HARMONY_DB"
harmony_psql -c "CREATE PUBLICATION pub_to_legacy FOR ALL TABLES;" 2>/dev/null || echo "Publication 'pub_to_legacy' exists"
legacy_psql -c "CREATE SUBSCRIPTION sub_from_harmony CONNECTION '$HARMONY_CONN' PUBLICATION pub_to_legacy WITH (copy_data = false, origin = none);" || echo "Subscription 'sub_from_harmony' failed or exists"

echo "Done"
