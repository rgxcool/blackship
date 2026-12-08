package infrastructure

import (
	"go.uber.org/fx"

	"pkg/infrastructure/config"
	"pkg/infrastructure/database"
	"pkg/infrastructure/logger"
	"pkg/infrastructure/server"
)

var Module = fx.Module("infrastructure",
	fx.Provide(
		config.Load,
		logger.NewWithDB,
		database.NewPostgres,
		database.NewGorm,
		server.NewMux,
		server.NewHumaAPI,
		server.NewServer,
	),
)
