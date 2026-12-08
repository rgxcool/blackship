package api_handler

import (
	"go.uber.org/fx"

	privateagentlink "directory/api_handler/private/agentlink"
	privatecountry "directory/api_handler/private/country"
	privatecourse "directory/api_handler/private/course"
	privateuniversity "directory/api_handler/private/university"
)

var Module = fx.Module("api_handler",
	privateagentlink.Module,
	privatecountry.Module,
	privatecourse.Module,
	privateuniversity.Module,
)
