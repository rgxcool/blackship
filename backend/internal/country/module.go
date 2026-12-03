package country

import (
	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"
)

var Module = fx.Module("country",
	fx.Provide(NewService),
	fx.Invoke(func(api huma.API, service *Service) {
		RegisterRoutes(api, service)
	}),
)
