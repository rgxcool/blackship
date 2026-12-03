package main

import (
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"centralize-directory/internal/country"
	"centralize-directory/internal/course"
	"centralize-directory/internal/infrastructure"
	"centralize-directory/internal/university"
)

func main() {
	fx.New(
		infrastructure.Module,
		country.Module,
		university.Module,
		course.Module,

		fx.Invoke(func(
			db *pgxpool.Pool,
			httpServer *http.Server,
		) {
			log.Println("PostgreSQL connected successfully!")
			log.Println("HTTP server initialized:", httpServer.Addr)
		}),
	).Run()
}
