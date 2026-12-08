# Local development helpers.
#
# The Postgres container is defined in docker-compose.yml. Override the names
# below if you run Postgres somewhere else.

DB_CONTAINER ?= centralize-directory-db
DB_USER      ?= postgres
DB_NAME      ?= centralize_directory

MODULES := ./apps/app_directory/... ./packages/adapter/... ./packages/common/... ./packages/mapper/... ./packages/models/... ./packages/pkg/...

.PHONY: run build test lint tidy seed seed-reset psql

run:
	go run ./apps/app_directory/cmd app:serve

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server ./apps/app_directory/cmd

test:
	go test $(MODULES)

lint:
	go vet $(MODULES)

tidy:
	for d in apps/app_directory packages/*/; do (cd $$d && go mod tidy); done

# Load the dummy universities and courses. Safe to run repeatedly.
seed:
	@DB_CONTAINER=$(DB_CONTAINER) DB_USER=$(DB_USER) DB_NAME=$(DB_NAME) ./seed/seed.sh

# Wipe the directory tables, then load the dummy data again.
seed-reset:
	docker exec -i $(DB_CONTAINER) psql -v ON_ERROR_STOP=1 -U $(DB_USER) -d $(DB_NAME) \
		-c "TRUNCATE TABLE course, university_slug_alias, university, enterprise, country CASCADE;"
	$(MAKE) seed

# Open a psql shell in the Postgres container.
psql:
	docker exec -it $(DB_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME)
