package infrastructure

import (
	"go.uber.org/fx"

	"centralize-directory/packages/pkg/infrastructure/config"
	"centralize-directory/packages/pkg/infrastructure/database"
	"centralize-directory/packages/pkg/infrastructure/server"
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
