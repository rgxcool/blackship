package interactor

import (
	"go.uber.org/fx"

	activityloginteractor "directory/interactor/activity_log_interactor"
	courseinteractor "directory/interactor/course_interactor"
	universityinteractor "directory/interactor/university_interactor"
)

var Module = fx.Module("interactor",
	courseinteractor.Module,
	activityloginteractor.Module,
	universityinteractor.Module,
)
