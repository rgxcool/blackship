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
# apply the schema with Atlas (see atlas.hcl)

make run                    # go run ./apps/app_directory/cmd app:serve

# make seed / go run ./apps/app_directory/cmd seed:runs 


make import-legacy   #  Run the import  data migrate (safe to repeat).

make logs     # for  the db operation log 
make app-logs                          # latest 20  for the  system log 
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
