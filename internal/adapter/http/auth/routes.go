package auth

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"preizin/internal/adapter/http/response"
	"preizin/internal/domain/auth"
)

type handler struct {
	v   *validator.Validate
	svc auth.Service
}

func NewHandler(v *validator.Validate, svc auth.Service) *handler {
	return &handler{v: v, svc: svc}
}

func RegisterRoutes(app *fiber.App, h *handler) {

	g := app.Group("/auth")

	g.Post("/signup", h.SignUp)

	g.Post("/signin", h.SignIn)
}

func (h *handler) SignUp(c fiber.Ctx) error {
	var req signUpReq
	if err := c.Bind().Body(&req); err != nil {
		return response.Error(c, err)
	}
	if err := h.v.Struct(&req); err != nil {
		return response.Error(c, err)
	}
	if err := h.svc.Register(req.Username, req.Email, req.Password); err != nil {
		return response.Error(c, err)
	}
	return response.Success(c, nil)
}

func (h *handler) SignIn(c fiber.Ctx) error {
	var req signInReq
	if err := c.Bind().Body(&req); err != nil {
		return response.Error(c, err)
	}
	if err := h.v.Struct(&req); err != nil {
		return response.Error(c, err)
	}
	tok, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Success(c, map[string]string{"token": tok})
}
