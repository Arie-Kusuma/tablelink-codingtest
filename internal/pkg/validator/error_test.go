package validator

import (
	"errors"
	"testing"
)

func TestErrorMap(t *testing.T) {
	mockErr := map[string]error{
		"sample error": errors.New("sample"),
	}
	err := NewErrorMap(mockErr)
	res := err.Error()
	t.Log(res)
}
