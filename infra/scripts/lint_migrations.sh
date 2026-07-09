#!/usr/bin/env bash
# Database migration compatibility linter.
# This script scans *.up.sql migration files for destructive operations
# (e.g. DROP COLUMN, DROP TABLE) to ensure backward compatibility.
#
# Operations can be explicitly allowed using the comment "-- allow-destructive"

set -euo pipefail

# Navigate to project root
cd "$(dirname "$0")/../.."

MIGRATIONS_DIR="backend/migrations"
FAILED=0

echo "Scanning migration scripts in $MIGRATIONS_DIR for non-destructive compliance..."

# Only check .up.sql files as down migrations are destructive by definition
for file in "$MIGRATIONS_DIR"/*.up.sql; do
  # Check if files exist
  [ -e "$file" ] || continue

  line_num=0
  while IFS= read -r line || [ -n "$line" ]; do
    line_num=$((line_num + 1))
    
    # Strip leading/trailing whitespaces and convert to lowercase for comparison
    clean_line=$(echo "$line" | xargs | tr '[:upper:]' '[:lower:]')
    
    # Check if this line is explicitly allowed
    if [[ "$clean_line" == *"-- allow-destructive"* ]]; then
      continue
    fi
    
    # Check for destructive patterns:
    # 1. drop column
    # 2. drop table
    # 3. alter table ... drop
    # 4. drop index (could be fine, but let's check or exclude. The spec specifically says: "Avoid dropping columns.")
    is_destructive=0
    reason=""
    
    if [[ "$clean_line" =~ drop[[:space:]]+column ]]; then
      is_destructive=1
      reason="DROP COLUMN detected"
    elif [[ "$clean_line" =~ drop[[:space:]]+table ]]; then
      is_destructive=1
      reason="DROP TABLE detected"
    elif [[ "$clean_line" =~ alter[[:space:]]+table && "$clean_line" =~ drop ]]; then
      is_destructive=1
      reason="ALTER TABLE ... DROP detected"
    fi
    
    if [ $is_destructive -eq 1 ]; then
      echo "❌ ERROR: Destructive database migration found in $(basename "$file") at line $line_num: $reason"
      echo "   Line: \"$line\""
      echo "   To allow this change, append '-- allow-destructive' to the SQL line."
      FAILED=1
    fi
  done < "$file"
done

if [ $FAILED -ne 0 ]; then
  echo "❌ Migration compatibility lint check failed."
  exit 1
else
  echo "✅ All migrations are backward-compatible (non-destructive)!"
  exit 0
fi
