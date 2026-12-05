package courseservice

import (
	"go.uber.org/fx"

	port "directory/port/course_port"
)

var Module = fx.Module("course_service",
	fx.Provide(
		NewStore,
		func(s *Store) port.CourseStore { return s },
	),
)
