package todo

import (
	"preizin/internal/adapter/http/middleware"
	"preizin/internal/adapter/http/response"
	"preizin/internal/domain/todo"
	"preizin/internal/shared"
	"preizin/internal/shared/errs"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func RegisterRoutes(app *fiber.App, srv todo.Service, logger *zap.Logger, jwt *shared.JWT) {

	g := app.Group("/todo", middleware.Auth(jwt))

	g.Get("/", middleware.Can("todo:write"), func(c fiber.Ctx) error {
		logger.Info("Petición OBTENER todos")
		todos, err := srv.Find()

		if err != nil {
			return response.Error(c, errs.ErrInternal)

		}
		return response.Success(c, todos)
	})
}
