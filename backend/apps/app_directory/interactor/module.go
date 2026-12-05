package interactor

import (
	"go.uber.org/fx"

	courseinteractor "centralize-directory/apps/app_directory/interactor/course_interactor"
	universityinteractor "centralize-directory/apps/app_directory/interactor/university_interactor"
)

var Module = fx.Module("interactor",
	courseinteractor.Module,
	universityinteractor.Module,
)
