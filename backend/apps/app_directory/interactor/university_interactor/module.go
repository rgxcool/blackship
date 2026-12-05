package universityinteractor

import "go.uber.org/fx"

var Module = fx.Module("university_interactor", fx.Provide(NewInteractor))
