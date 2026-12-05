package api_handler

import (
	"go.uber.org/fx"

	privatecountry "centralize-directory/apps/app_directory/api_handler/private/country"
	privatecourse "centralize-directory/apps/app_directory/api_handler/private/course"
	privateuniversity "centralize-directory/apps/app_directory/api_handler/private/university"
)

var Module = fx.Module("api_handler",
	privatecountry.Module,
	privatecourse.Module,
	privateuniversity.Module,
)
