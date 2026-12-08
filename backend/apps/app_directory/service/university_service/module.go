package universityservice

import (
	"go.uber.org/fx"

	port "directory/port/university_port"
)

var Module = fx.Module("university_service",
	fx.Provide(
		NewStore,
		func(s *Store) port.UniversityStore { return s },
	),
)
