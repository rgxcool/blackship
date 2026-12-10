package universityinteractor

import (
	"go.uber.org/fx"

	port "directory/port/university_port"
	applogger "pkg/infrastructure/logger"
)

var Module = fx.Module("university_interactor",
	fx.Provide(
		func(repo port.UniversityStore, logger applogger.Logger) *Interactor {
			return NewInteractor(repo, logger)
		},
	),
)
