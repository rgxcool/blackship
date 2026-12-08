package courseinteractor

import "go.uber.org/fx"

var Module = fx.Module("course_interactor", fx.Provide(NewInteractor))
