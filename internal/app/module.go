package app

import (
	"preizin/internal/adapter/http"
	"preizin/internal/adapter/repository"
	"preizin/internal/service"

	"preizin/internal/shared"

	"go.uber.org/fx"
)

var Module = fx.Options(
	shared.Module,
	repository.Module,
	service.Module,
	http.Module,
)
