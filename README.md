# centralize-directory


for the branch name 
for backend use:
BE/feature name

## Stack

| Part | Tools |
|---|---|
| Backend | Go, Huma, Gorilla Mux, GORM with pgx, FX |
| Data | PostgreSQL, Atlas migrations |
| Config | Viper |
| Backend tests | Testify, testcontainers |
| Frontend | React, TanStack, Tailwind |
| Dev | Docker, Makefile |

## Folders

```text
backend/    Go workspace (go.work), same layout as asterconsult-backend
  apps/app_directory/            module "directory" (deployable)
    cmd/                         cobra root, fx composition (CommonModules)
    console/commands/            app:serve, seed:run
    api_handler/private/<f>/     <f>_rest_route.go, <f>_rest_controller.go, module.go
    port/<f>_port/               incoming.go (<F>Usecase), outgoing.go (<F>Store)
    interactor/<f>_interactor/   business rules
    service/<f>_service/         implements outgoing ports over persistent repos
    test/integration/
  packages/
    adapter/persistent/          repositories (table-level SQL/GORM)
    common/                      Request/Response generics, envelope; domainerror/
    mapper/rest_mapper/          REST DTOs + model<->DTO mapping
    models/                      shared domain models
    pkg/                         framework, infrastructure (config, db, server)
  schema/                        Atlas SQL files
frontend/   React app
  src/features/university/
  src/features/course/
  e2e/                   Playwright tests
```

The folder names match: `backend/apps/app_directory/*/university` pairs with
`frontend/src/features/university`.

## Run it

Backend:

```bash
cd backend
cp .env.example .env
docker compose up -d        # Postgres and Redis
```

Ensure `DATABASE_URL` in `.env` points to the local Postgres database. `make run`
applies pending Atlas migrations (including the `app_log` table) before starting
the backend. To apply migrations without starting the app, run `make migrate`.

```bash
make run                    # migrate, then start the backend

# make seed / go run ./apps/app_directory/cmd seed:runs
make seed-random   # add a random enterprise, university, and course; prints their IDs


make import-legacy   #  Run the import  data migrate (safe to repeat).

make logs                               # database activity: section, action, actor, and changed fields
make logs TYPE=course ID=course-id      # filter DB activity by section and entity
make log-changes TYPE=university       # focused view of field-level old/new values
make app-logs                           # latest 20 application/system logs
make app-logs LEVEL=ERROR LIMIT=50     # errors only
make app-logs LEVEL=WARN MSG=course    # warn and above, message contains "course"
```

Frontend:

```bash
cd frontend
cp .env.example .env        # set VITE_API_URL to the backend address
npm install
npm run dev
```

## Test it

```bash
cd backend && go test ./...          # needs Docker for testcontainers
cd frontend && npx playwright test
```
