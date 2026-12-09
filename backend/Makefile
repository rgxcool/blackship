# Local development helpers.
#
# The Postgres container is defined in docker-compose.yml. Override the names
# below if you run Postgres somewhere else.

DB_CONTAINER ?= centralize-directory-db
DB_USER      ?= postgres
DB_NAME      ?= centralize_directory

MODULES := ./apps/app_directory/... ./packages/adapter/... ./packages/common/... ./packages/mapper/... ./packages/models/... ./packages/pkg/...

.PHONY: run build test lint tidy migrate seed seed-reset import-legacy psql

run: migrate
	go run ./apps/app_directory/cmd app:serve

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server ./apps/app_directory/cmd

test:
	go test $(MODULES)

lint:
	go vet $(MODULES)

tidy:
	for d in apps/app_directory packages/*/; do (cd $$d && go mod tidy); done

# Apply pending Atlas migrations to the local database.
migrate:
	@if [ -z "$$DATABASE_URL" ] && [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	if [ -z "$$DATABASE_URL" ]; then echo "DATABASE_URL must be set in the environment or .env" >&2; exit 1; fi; \
	atlas migrate apply --env local --var "database_url=$$DATABASE_URL"

# Load the dummy universities and courses. Safe to run repeatedly.
seed:
	@DB_CONTAINER=$(DB_CONTAINER) DB_USER=$(DB_USER) DB_NAME=$(DB_NAME) ./seed/seed.sh

# Import the legacy as__universities.sql and as__courses.sql dumps from data/.
# Run the Atlas migrations first. Safe to run repeatedly (ON CONFLICT DO NOTHING).
import-legacy:
	@DB_CONTAINER=$(DB_CONTAINER) DB_USER=$(DB_USER) DB_NAME=$(DB_NAME) ./data/import_as_courses.sh

# Wipe the directory tables, then load the dummy data again.
seed-reset:
	docker exec -i $(DB_CONTAINER) psql -v ON_ERROR_STOP=1 -U $(DB_USER) -d $(DB_NAME) \
		-c "TRUNCATE TABLE course, university_slug_alias, university, enterprise, country CASCADE;"
	$(MAKE) seed

# Open a psql shell in the Postgres container.
psql:
	docker exec -it $(DB_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME)

.PHONY: logs log-changes app-logs
logs:
	@sh logs.sh
log-changes:
	@sh logs.sh changes
# Application logs by level. Example: make app-logs LEVEL=ERROR LIMIT=50
app-logs:
	@sh logs.sh app
