#!/bin/sh
# Saves all four databases in backups/, and removes backups that are older than 30 days.
#   sh backup.sh
# How to run it every night and how to restore: docs/guides/server.md
set -eu
cd "$(dirname "$0")"
umask 077 # they contain everything about your money

mkdir -p backups
now=$(date +%Y-%m-%d_%H%M)
for name in user ledger budget report; do
  file="backups/$now-$name.dump"
  # First under another name, so that a broken backup never looks like a good one.
  docker compose exec -T postgres pg_dump -U postgres -Fc "${name}_db" > "$file.part"
  mv "$file.part" "$file"
done
find backups -name '*.dump' -mtime +30 -delete
echo "Saved backups/$now-*.dump"
