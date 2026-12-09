package activityloginteractor

import (
	"go.uber.org/fx"

	port "directory/port/activity_log_port"
)

var Module = fx.Module("activity_log_interactor",
	fx.Provide(
		func(store port.ActivityLogStore) *Interactor { return NewInteractor(store) },
		func(interactor *Interactor) port.ActivityLogUsecase { return interactor },
	),
)
