package response

import (
	"github.com/gofiber/fiber/v3"
)

func NewError(code int, msg string, details ...map[string]any) *Response[*struct{}] {
	resp := &Response[*struct{}]{
		Error: &APIError{
			Code:    code,
			Message: msg,
		},
	}

	if len(details) > 0 {
		resp.Details = details[0]
	}

	return resp
}

func Error(ctx fiber.Ctx, status int, msg string, details ...map[string]any) error {
	return ctx.Status(status).JSON(NewError(status, msg, details...))
}
