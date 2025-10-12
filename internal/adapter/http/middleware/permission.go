package middleware

import (
	"errors"
	"preizin/internal/adapter/http/response"
	"preizin/internal/shared/helpers"

	"github.com/gofiber/fiber/v3"
)

func Can(permission string) fiber.Handler {
	return func(c fiber.Ctx) error {
		permissions, ok := c.Locals("permissions").([]string)

		if !ok {
			return response.Error(c, errors.New("Tus permisos no son válidos"))
		}

		if permission != "" {
			if !helpers.SliceContains(permissions, permission) {
				return response.Error(c, errors.New("No tienes permisos para realizar esta acción"))
			}
		}

		return c.Next()
	}
}
