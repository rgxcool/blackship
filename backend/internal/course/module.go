package course

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	chttp "centralize-directory/internal/course/adapter/http"
	pg "centralize-directory/internal/course/adapter/postgres"
	"centralize-directory/internal/course/app"
	"centralize-directory/internal/course/port"
)

// Module wires the course feature into the FX container.
// It expects the app to provide a *pgxpool.Pool and a huma.API.
var Module = fx.Module("course",
	fx.Provide(
		fx.Annotate(pg.NewRepo, fx.As(new(port.Repository))),
		fx.Annotate(app.NewService, fx.As(new(port.CourseService))),
	),
	fx.Invoke(func(api huma.API, mux *nethttp.ServeMux, svc port.CourseService) {
		chttp.RegisterRoutes(api, mux, svc)
	}),
)
