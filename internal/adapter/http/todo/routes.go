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

type handler struct {
	srv    todo.Service
	logger *zap.Logger
	jwt    *shared.JWT
}

func NewHandler(svc todo.Service, logger *zap.Logger, jwt *shared.JWT) *handler {
	logger.Info("Todo handler initialized")
	return &handler{svc, logger, jwt}
}

func RegisterRoutes(app *fiber.App, h *handler) {

	g := app.Group("/todo", middleware.Auth(h.jwt))

	g.Get("/", middleware.Can("todo:view"), response.Wrap(func(c fiber.Ctx) (any, error) {
		// como Throw en NestJS: “lanzas” un error con status

		return fiber.Map{
			"message": "Todo works!",
			"result": fiber.Map{
				"todos": []string{"Item 1", "Item 2"},
			},
		}, nil

	}))
}

func (h *handler) Get(c fiber.Ctx) error {
	h.logger.Info("Petición OBTENER todos")
	todos, err := h.srv.Find()

	if err != nil {
		return response.Error(c, errs.ErrInternal)
	}
	return response.Success(c, todos)
}
