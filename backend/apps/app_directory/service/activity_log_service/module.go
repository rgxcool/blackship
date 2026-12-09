package activitylogservice

import (
	"go.uber.org/fx"

	port "directory/port/activity_log_port"
)

var Module = fx.Module("activity_log_service",
	fx.Provide(
		NewStore,
		func(store *Store) port.ActivityLogStore { return store },
	),
)
