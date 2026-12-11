package formatter_test

import (
	"testing"

	"tablelink/internal/pkg/formatter"

	"github.com/stretchr/testify/assert"
)

func TestResponse(t *testing.T) {
	t.Run("new success response", func(t *testing.T) {
		res := formatter.NewSuccessResponse(formatter.Success, "success")

		assert.Equal(t, res.Status, "00")
	})

	t.Run("new error response", func(t *testing.T) {
		res := formatter.NewErrorResponse(formatter.InternalServerError, "unexpected", "12345")

		assert.Equal(t, res.Status, "ERR05")
		assert.Equal(t, res.Message, "unexpected")
	})

	t.Run("new error response list", func(t *testing.T) {
		res := formatter.NewErrorResponseList(formatter.InternalServerError, "unexpected", "12345", "error")

		assert.Equal(t, res.Status, "ERR05")
		assert.Equal(t, res.ErrorList, "error")
	})

	t.Run("new custom success response", func(t *testing.T) {
		res := formatter.NewCustomSuccessResponse(formatter.Success, formatter.Success, "success")

		assert.Equal(t, res.Status, "00")
	})

	t.Run("new success response with metadata", func(t *testing.T) {
		res := formatter.NewSuccessResponseWithMetadata(formatter.Success, "success", "metadata")

		assert.Equal(t, res.Status, "00")
	})
}
