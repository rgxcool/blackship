package countryservice

import "go.uber.org/fx"

var Module = fx.Module("country_service", fx.Provide(NewService))
