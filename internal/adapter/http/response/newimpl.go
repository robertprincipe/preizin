// package response
package response

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

type EnvelopeOK struct {
	Success bool `json:"success"`
	Data    any  `json:"data,omitempty"`
}

type EnvelopeErr struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// HTTPError permite “lanzar” (return/ panic) errores con status custom.
type HTTPError struct {
	Code int
	Msg  string
	Err  error
}

func (e *HTTPError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Msg, e.Err)
	}
	return e.Msg
}
func (e *HTTPError) Unwrap() error { return e.Err }

func NewHTTPError(code int, msg string, err error) *HTTPError {
	return &HTTPError{Code: code, Msg: msg, Err: err}
}

// package response (continúa)

// Si un handler devuelve algo que implementa Direct, se envía “tal cual”.
type Direct interface{ Direct() (status int, body any) }

type directOK struct{ body any }

func (d directOK) Direct() (int, any) { return fiber.StatusOK, d.body }

// Helper: devolver JSON sin envoltura (útil para {result:..., message:...})
func OK(body any) Direct { return directOK{body: body} }

// HandlerFn: como en NestJS, retornas (data, error)
type HandlerFn func(c fiber.Ctx) (any, error)

// Wrap: adapta HandlerFn -> fiber.Handler, con 200 por defecto.
func Wrap(h HandlerFn) fiber.Handler {
	return func(c fiber.Ctx) error {
		v, err := h(c)
		if err != nil {
			return err // lo formatea el ErrorHandler global
		}
		// ¿piden by-pass del envelope?
		if d, ok := v.(Direct); ok {
			code, body := d.Direct()
			return c.Status(code).JSON(body)
		}
		// Envelope por defecto (200 OK)
		return c.Status(fiber.StatusOK).JSON(EnvelopeOK{Success: true, Data: v})
	}
}
