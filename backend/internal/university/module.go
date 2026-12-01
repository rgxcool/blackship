package university

import (
	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	uhttp "centralize-directory/internal/university/adapter/http"
	pg "centralize-directory/internal/university/adapter/postgres"
	"centralize-directory/internal/university/app"
	"centralize-directory/internal/university/port"
)

// Module wires the university feature into the FX container.
// It expects the app to provide a *gorm.DB and a huma.API.
var Module = fx.Module("university",
	fx.Provide(
		fx.Annotate(pg.NewRepo, fx.As(new(port.UniversityRepository))),
		fx.Annotate(app.NewService, fx.As(new(port.UniversityService))),
	),
	fx.Invoke(func(api huma.API, svc port.UniversityService) {
		uhttp.RegisterRoutes(api, svc)
	}),
)
