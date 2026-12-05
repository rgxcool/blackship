# Local development helpers.
#
# The Postgres container is defined in docker-compose.yml. Override the names
# below if you run Postgres somewhere else.

DB_CONTAINER ?= centralize-directory-db
DB_USER      ?= postgres
DB_NAME      ?= centralize_directory

.PHONY: run build seed seed-reset psql

run:
	go run ./apps/app_directory/cmd app:serve

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server ./apps/app_directory/cmd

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
