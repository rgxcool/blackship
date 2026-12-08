#!/usr/bin/env bash
# Import the legacy as__universities / as__courses dumps into the current schema.
#
# Usage:
#   ./import_as_courses.sh [universities-dump] [courses-dump]
#
# Safety:
#   * The dumps are loaded into the isolated `legacy_import` schema, never into
#     `public`, so no application table is replaced.
#   * Application tables are only INSERTed into (ON CONFLICT DO NOTHING).
#   * The transform runs in a transaction and verifies the result before commit.
#   * `03_verify.sql` checks source/target counts, associations, JSON shapes and
#     that every pre-existing row is untouched.
#
# It uses psql when DATABASE_URL is set and psql is installed, otherwise it
# falls back to the Postgres container from docker-compose.yml (the same
# behaviour as seed/seed.sh).
#
# Staging stays in place after the run so the report can be inspected. Remove
# it with: psql ... -f data/04_cleanup.sql
set -euo pipefail

cd "$(dirname "$0")"

container="${DB_CONTAINER:-centralize-directory-db}"
db_user="${DB_USER:-postgres}"
db_name="${DB_NAME:-centralize_directory}"
universities_dump="${1:-as__universities.sql}"
courses_dump="${2:-as__courses.sql}"

for file in "$universities_dump" "$courses_dump"; do
  if [[ ! -f "$file" ]]; then
    echo "error: dump not found: $file" >&2
    exit 1
  fi
done

# run_file <file> [search_path]
run_file() {
  local file="$1"
  local search_path="${2:-}"

  if command -v psql >/dev/null 2>&1 && [[ -n "${DATABASE_URL:-}" ]]; then
    if [[ -n "$search_path" ]]; then
      PGOPTIONS="-c search_path=$search_path" \
        psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$file"
    else
      psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$file"
    fi
  elif docker inspect "$container" >/dev/null 2>&1; then
    if [[ -n "$search_path" ]]; then
      docker exec -e "PGOPTIONS=-c search_path=$search_path" -i "$container" \
        psql -v ON_ERROR_STOP=1 -U "$db_user" -d "$db_name" < "$file"
    else
      docker exec -i "$container" \
        psql -v ON_ERROR_STOP=1 -U "$db_user" -d "$db_name" < "$file"
    fi
  else
    echo "error: found neither psql with DATABASE_URL nor the docker container $container" >&2
    echo "start Postgres with: docker compose up -d" >&2
    exit 1
  fi
}

echo "1/5 creating isolated staging schema (legacy_import)"
run_file 01_create_staging.sql

echo "2/5 loading universities into legacy_import: $universities_dump"
run_file "$universities_dump" "legacy_import,public"

echo "3/5 loading courses into legacy_import: $courses_dump"
run_file "$courses_dump" "legacy_import,public"

echo "4/5 transforming into university/course (single transaction)"
run_file 02_transform_courses.sql

echo "5/5 verifying import and pre-existing data"
run_file 03_verify.sql

echo "Import finished. Staging is still in legacy_import; remove it with data/04_cleanup.sql."
