package privatecourse

import (
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	interactor "centralize-directory/apps/app_directory/interactor/course_interactor"
	port "centralize-directory/apps/app_directory/port/course_port"
)

var Module = fx.Module("private_course",
	fx.Provide(func(i *interactor.Interactor) port.CourseUsecase { return i }),
	fx.Invoke(func(api huma.API, mux *nethttp.ServeMux, uc port.CourseUsecase) {
		RegisterRoutes(api, mux, uc)
	}),
)
