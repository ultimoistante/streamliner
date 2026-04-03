#!/usr/bin/env bash
# reset.sh — Factory-reset Streamliner by removing the database and uploaded files.
# After running this script, restart the binary and you will be prompted to
# create a fresh set of login credentials on the first visit.

set -euo pipefail

DB_PATH="${DATABASE_PATH:-streamliner.db}"
UPLOADS_DIR="uploads"

echo ""
echo "╔══════════════════════════════════════════════╗"
echo "║   Streamliner — Factory Reset                ║"
echo "╚══════════════════════════════════════════════╝"
echo ""
echo "  This will permanently delete:"
echo "    • Database  : $DB_PATH"
echo "    • Uploads   : $UPLOADS_DIR/"
echo ""
echo "  All channels, streams, sources and credentials"
echo "  will be removed and cannot be recovered."
echo ""

read -r -p "  Type 'yes' to confirm: " confirm
echo ""

if [[ "$confirm" != "yes" ]]; then
    echo "  Aborted — nothing was changed."
    exit 0
fi

removed=0

if [[ -f "$DB_PATH" ]]; then
    rm -f "$DB_PATH"
    echo "  ✓ Removed database: $DB_PATH"
    removed=1
else
    echo "  – Database not found (already clean): $DB_PATH"
fi

if [[ -d "$UPLOADS_DIR" ]]; then
    rm -rf "$UPLOADS_DIR"
    echo "  ✓ Removed uploads directory: $UPLOADS_DIR/"
    removed=1
else
    echo "  – Uploads directory not found (already clean): $UPLOADS_DIR/"
fi

echo ""
if [[ $removed -eq 1 ]]; then
    echo "  Factory reset complete."
    echo "  Restart Streamliner — you will be prompted to create a new account."
else
    echo "  Nothing to remove — already at factory state."
fi
echo ""
