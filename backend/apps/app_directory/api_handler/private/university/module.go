package privateuniversity

import (
	"go.uber.org/fx"

	interactor "centralize-directory/apps/app_directory/interactor/university_interactor"
	port "centralize-directory/apps/app_directory/port/university_port"
)

var Module = fx.Module("private_university",
	fx.Provide(func(i *interactor.Interactor) port.UniversityUsecase { return i }),
	fx.Invoke(RegisterRoutes),
)
