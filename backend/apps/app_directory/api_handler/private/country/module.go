package privatecountry

import "go.uber.org/fx"

var Module = fx.Module("private_country",
	fx.Provide(NewController),
	fx.Invoke(RegisterRoute),
)
