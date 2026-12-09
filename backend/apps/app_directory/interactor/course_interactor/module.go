package courseinteractor

import (
	"go.uber.org/fx"

	port "directory/port/course_port"
	applogger "pkg/infrastructure/logger"
)

var Module = fx.Module("course_interactor",
	fx.Provide(
		func(repo port.CourseStore, logger applogger.Logger) *Interactor {
			return NewInteractor(repo, logger)
		},
	),
)
