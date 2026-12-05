package privatecourse

import (
	"go.uber.org/fx"

	interactor "directory/interactor/course_interactor"
	port "directory/port/course_port"
)

var Module = fx.Module("private_course",
	fx.Provide(
		func(i *interactor.Interactor) port.CourseUsecase { return i },
		NewController,
	),
	fx.Invoke(RegisterRoute),
)
