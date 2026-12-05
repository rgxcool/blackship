package service

import (
	"go.uber.org/fx"

	countryservice "directory/service/country_service"
	courseservice "directory/service/course_service"
	universityservice "directory/service/university_service"
)

var Module = fx.Module("service",
	countryservice.Module,
	courseservice.Module,
	universityservice.Module,
)
