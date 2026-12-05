package interactor

import (
	"go.uber.org/fx"

	courseinteractor "directory/interactor/course_interactor"
	universityinteractor "directory/interactor/university_interactor"
)

var Module = fx.Module("interactor",
	courseinteractor.Module,
	universityinteractor.Module,
)
