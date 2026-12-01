package infrastructure

import (
	"net/http"

	"go.uber.org/fx"

	/* "centralize-directory/internal/infrastructure/auth" */
	"centralize-directory/internal/infrastructure/config"
	"centralize-directory/internal/infrastructure/database"
	"centralize-directory/internal/infrastructure/server"
)

// Module provides everything the features depend on: config, database,
// auth client, the shared router, the Huma API and the HTTP server.
var Module = fx.Module("infrastructure",
	fx.Provide(
		config.Load,
		database.NewPostgres,
		database.NewGorm,
		/* auth.NewClient, */
		server.NewMux,
		server.NewHumaAPI,
		server.NewServer,
	),
	// FX only builds what something asks for. This asks for the server,
	// so it gets created and started.
	fx.Invoke(func(*http.Server) {}),
)
