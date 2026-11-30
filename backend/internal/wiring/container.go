package wiring

import (
	"go.uber.org/fx"

	"centralize-directory/internal/infrastructure"
	"centralize-directory/internal/university"
)

// New assembles the whole application.
func New() *fx.App {
	return fx.New(
		infrastructure.Module,
		university.Module,
	)
}
