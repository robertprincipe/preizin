package http

import (
	"context"
	"preizin/internal/adapter/http/auth"
	"preizin/internal/adapter/http/todo"
	"preizin/internal/adapter/http/user"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
)

func NewApp() *fiber.App {
	return fiber.New()
}

func RegisterHTTPLifecycle(life fx.Lifecycle, app *fiber.App) {
	life.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				_ = app.Listen(":8080")
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return app.Shutdown()
		},
	})
}

var Module = fx.Options(
	fx.Provide(NewApp),
	fx.Invoke(RegisterHTTPLifecycle),
	fx.Invoke(
		auth.RegisterRoutes,
		user.RegisterRoutes,
		todo.RegisterRoutes,
	),
)
