package custommiddleware

import (
	"errors"

	"tablelink/internal/pkg/formatter"
	"tablelink/internal/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

func getcode(err error, codeMap map[error]formatter.Status) formatter.Status {
	if _, ok := err.(*validator.ErrorMap); ok {
		return formatter.InvalidRequest
	}
	for key, val := range codeMap {
		if errors.Is(err, key) {
			return val
		}
	}

	return formatter.InternalServerError
}

func gethttpstatus(err error, statusMap map[error]int) int {
	if _, ok := err.(*validator.ErrorMap); ok {
		return fiber.StatusBadRequest
	}
	if errFiber, ok := err.(*fiber.Error); ok {
		return errFiber.Code
	}
	for key, val := range statusMap {
		if errors.Is(err, key) {
			return val
		}
	}

	return fiber.StatusInternalServerError
}
