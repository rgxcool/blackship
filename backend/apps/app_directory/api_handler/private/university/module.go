package privateuniversity

import (
	"go.uber.org/fx"

	interactor "directory/interactor/university_interactor"
	port "directory/port/university_port"
)

var Module = fx.Module("private_university",
	fx.Provide(
		func(i *interactor.Interactor) port.UniversityUsecase { return i },
		NewController,
	),
	fx.Invoke(RegisterRoute),
)
