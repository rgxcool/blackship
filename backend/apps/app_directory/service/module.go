package service

import (
	"go.uber.org/fx"

	countryservice "centralize-directory/apps/app_directory/service/country_service"
	courseservice "centralize-directory/apps/app_directory/service/course_service"
	universityservice "centralize-directory/apps/app_directory/service/university_service"
)

var Module = fx.Module("service",
	countryservice.Module,
	courseservice.Module,
	universityservice.Module,
)
