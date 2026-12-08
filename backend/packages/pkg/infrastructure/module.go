package infrastructure

import (
	"go.uber.org/fx"

	"pkg/infrastructure/config"
	"pkg/infrastructure/database"
	"pkg/infrastructure/server"
)

var Module = fx.Module("infrastructure",
	fx.Provide(
		config.Load,
		database.NewPostgres,
		database.NewGorm,
		server.NewMux,
		server.NewHumaAPI,
		server.NewServer,
	),
)
