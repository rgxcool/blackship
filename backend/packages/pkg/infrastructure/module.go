package infrastructure

import (
	"net/http"

	"go.uber.org/fx"

	"centralize-directory/packages/pkg/infrastructure/config"
	"centralize-directory/packages/pkg/infrastructure/database"
	"centralize-directory/packages/pkg/infrastructure/server"
)

// Module provides everything the features depend on: config, database,
// the shared router, the Huma API and the HTTP server.
var Module = fx.Module("infrastructure",
	fx.Provide(
		config.Load,
		database.NewPostgres,
		database.NewGorm,
		server.NewMux,
		server.NewHumaAPI,
		server.NewServer,
	),
	// FX only builds what something asks for. This asks for the server,
	// so it gets created and started.
	fx.Invoke(func(*http.Server) {}),
)
