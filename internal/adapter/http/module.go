package http

import (
	"context"
	"errors"
	"fmt"
	"preizin/internal/adapter/http/auth"
	"preizin/internal/adapter/http/response"
	"preizin/internal/adapter/http/todo"
	"preizin/internal/adapter/http/user"
	"preizin/internal/shared"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"go.uber.org/fx"
)

func NewApp() *fiber.App {
	app := fiber.New(fiber.Config{
		// Centraliza el formateo de errores
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			msg := "Internal Server Error"

			// Errores HTTP propios
			var he *response.HTTPError
			if errors.As(err, &he) && he.Code > 0 {
				code = he.Code
				if he.Msg != "" {
					msg = he.Msg
				}
			}

			// Errores nativos de Fiber (fiber.NewError)
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
				msg = fe.Message
			}

			return c.Status(code).JSON(response.EnvelopeErr{
				Success: false,
				Message: msg,
			})
		},
	})

	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	return app
}

func RegisterHTTPLifecycle(life fx.Lifecycle, app *fiber.App, cfg *shared.Config) {
	life.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				_ = app.Listen(fmt.Sprintf(":%d", cfg.Port))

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
	fx.Provide(auth.NewHandler),
	fx.Provide(todo.NewHandler),
	fx.Invoke(
		auth.RegisterRoutes,
		user.RegisterRoutes,
		todo.RegisterRoutes,
	),
	fx.Invoke(RegisterHTTPLifecycle),
)
