package utils

import (
	"journal/internal/logger"

	"github.com/gofiber/fiber/v2"
)

// GetLocal retrieves a value of any specified type from the context locals.
func GetLocal[T any](ctx *fiber.Ctx, key string) *T {
	valueInterface := ctx.Locals(key)
	if valueInterface == nil {
		// Not logged: a missing local is normal, e.g. a signed-out visitor
		// has no current user.
		return nil
	}
	value, ok := valueInterface.(*T)
	if !ok {
		logger.Warn("Unable to cast interface for key: ", "key", key)
		return nil
	}

	return value
}
