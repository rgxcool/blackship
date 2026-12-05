package adapter

import (
	"go.uber.org/fx"

	"adapter/persistent"
)

var Module = fx.Module("adapter", persistent.Module)
