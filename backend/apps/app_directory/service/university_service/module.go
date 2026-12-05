package universityservice

import (
	"go.uber.org/fx"

	port "centralize-directory/apps/app_directory/port/university_port"
)

var Module = fx.Module("university_service",
	fx.Provide(
		NewStore,
		func(s *Store) port.UniversityStore { return s },
	),
)
