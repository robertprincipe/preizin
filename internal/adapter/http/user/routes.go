package user

import (
	"preizin/internal/adapter/http/middleware"
	"preizin/internal/adapter/http/response"
	"preizin/internal/domain/user"
	"preizin/internal/shared"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func RegisterRoutes(app *fiber.App, svc user.Service, jwt *shared.JWT) {

	g := app.Group("/users", middleware.Auth(jwt))

	g.Get("/me", func(c fiber.Ctx) error {

		uid := uuid.MustParse(c.Locals("uid").(string))

		u, err := svc.Profile(uid)
		if err != nil {
			return response.Error(c, err) // ใช้ helper JSON error
		}
		return response.Success(c, userResp{
			ID:        u.ID,
			Username:  u.Username,
			Email:     u.Email,
			Status:    false,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		})
	})
}
