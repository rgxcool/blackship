package courseservice

import (
	"go.uber.org/fx"

	port "centralize-directory/apps/app_directory/port/course_port"
)

var Module = fx.Module("course_service",
	fx.Provide(
		NewStore,
		func(s *Store) port.CourseStore { return s },
	),
)
