package persistent

import "go.uber.org/fx"

var Module = fx.Module("persistent",
	fx.Provide(
		NewActivityLogRepository,
		NewCourseRepository,
		NewUniversityRepository,
	),
)
