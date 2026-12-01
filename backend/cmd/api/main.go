package main

import (
	"log"
	"net/http"

	// "centralize-directory/internal/infrastructure/auth"
	"centralize-directory/internal/infrastructure/config"
	"centralize-directory/internal/infrastructure/database"
	"centralize-directory/internal/infrastructure/server"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"centralize-directory/internal/infrastructure"
	"centralize-directory/internal/university"
)

func main() {
	fx.New(
		infrastructure.Module,
		university.Module,

		fx.Provide(
			config.Load,
			database.NewPostgres,
			// auth.NewClient,
			server.NewServer,
		),

		fx.Invoke(func(
			db *pgxpool.Pool,
			httpServer *http.Server,
		) {
			log.Println("PostgreSQL connected successfully!")
			log.Println("HTTP server initialized:", httpServer.Addr)
		}),
	).Run()
}
