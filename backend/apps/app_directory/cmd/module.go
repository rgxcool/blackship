package main

import (
	"go.uber.org/fx"

	"adapter"
	apihandler "directory/api_handler"
	"directory/interactor"
	"directory/service"
	"pkg/infrastructure"
)

var CommonModules = fx.Options(
	infrastructure.Module,
	adapter.Module,
	service.Module,
	interactor.Module,
	apihandler.Module,
)
