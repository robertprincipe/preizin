package middleware

import (
	"errors"
	"fmt"
	"preizin/internal/adapter/http/response"
	"preizin/internal/shared"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func Auth(jwt *shared.JWT) fiber.Handler {
	return func(c fiber.Ctx) error {
		h := c.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			return response.Error(c, errors.New("No se proporcionó un token válido"))
		}

		claims, err := jwt.ParseToken(h[7:])
		if err != nil {
			fmt.Println("Error parsing token:", err)
			return response.Error(c, errors.New("Token inválido o expirado"))
		}

		c.Locals("uid", claims.UserID.String())
		c.Locals("permissions", claims.Permissions)
		return c.Next()
	}
}
