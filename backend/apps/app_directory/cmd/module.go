package main

import (
	"go.uber.org/fx"

	apihandler "centralize-directory/apps/app_directory/api_handler"
	"centralize-directory/apps/app_directory/interactor"
	"centralize-directory/apps/app_directory/service"
	"centralize-directory/packages/pkg/infrastructure"
)

var CommonModules = fx.Options(
	infrastructure.Module,
	service.Module,
	interactor.Module,
	apihandler.Module,
)
