package master

import (
	"errors"
	"fmt"
)

// see `domain\shared\error.go` first to avoid redundant error
var (
	ErrDataNotFound          = errors.New("master data not found")
	ErrCreateData            = errors.New("error creating master data")
	ErrUpdateData            = errors.New("error updating master data")
	ErrDeleteData            = errors.New("error deleting master data")
	ErrGetData               = errors.New("error getting master data")
	ErrDuplicateData         = errors.New("error duplicate data")
	ErrGetLastCode           = errors.New("error getting last code")
	ErrAlreadyExists         = errors.New("error master data already exists")
	ErrNotImplemented        = errors.New("function not implemented")
	ErrInvalidUserInputValue = errors.New("invalid input")
)

func ErrInvalidValue(field string) error {
	return fmt.Errorf("%w: %s is not valid", ErrInvalidUserInputValue, field)
}
