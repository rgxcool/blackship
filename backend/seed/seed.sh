#!/usr/bin/env bash
# Load the dummy universities and courses into the local Postgres.
#
# Uses psql when DATABASE_URL is set and psql is installed, otherwise falls
# back to the Postgres docker container from docker-compose.yml.
set -euo pipefail

cd "$(dirname "$0")"

seed_file="${1:-seed.sql}"
if [[ ! -f "$seed_file" ]]; then
  echo "error: seed file not found: $seed_file" >&2
  exit 1
fi

container="${DB_CONTAINER:-centralize-directory-db}"
db_user="${DB_USER:-postgres}"
db_name="${DB_NAME:-centralize_directory}"

if command -v psql >/dev/null 2>&1 && [[ -n "${DATABASE_URL:-}" ]]; then
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$seed_file"
elif docker inspect "$container" >/dev/null 2>&1; then
  docker exec -i "$container" psql -v ON_ERROR_STOP=1 -U "$db_user" -d "$db_name" < "$seed_file"
else
  echo "error: found neither psql with DATABASE_URL nor the docker container $container" >&2
  echo "start Postgres with: docker compose up -d" >&2
  exit 1
fi

echo "Seed data loaded."
