package service

import (
	"preizin/internal/service/auth"
	"preizin/internal/service/todo"
	"preizin/internal/service/user"

	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(
		auth.NewService,
		user.NewService,
		todo.NewService,
	))
