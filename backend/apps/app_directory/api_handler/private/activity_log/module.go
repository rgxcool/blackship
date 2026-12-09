package activitylog

import (
	"go.uber.org/fx"
)

var Module = fx.Module("activity_log",
	fx.Provide(NewController),
	fx.Invoke(RegisterRoute),
)
