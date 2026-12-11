package user

import (
	"errors"
	"fmt"
)

// see `domain\shared\error.go` first to avoid redundant error
var (
	ErrEmailUserAlreadyExists       = errors.New("error email user already exists ")
	ErrRequestRegisterAlreadyExists = errors.New("error request register email user already exists ")
	ErrNewPassNotMatch              = errors.New("new password is not same with confirm new password")
	ErrNewPassMatch                 = errors.New("current password cannot be same with new password")
	ErrInvalidCurrentPass           = errors.New("current password is invalid")
	ErrUserInactive                 = errors.New("user inactive")
	ErrDataNotFound                 = errors.New("user not found")
	ErrUserCodeInvalid              = errors.New("user code is invalid")
	ErrRegisterEmailNotExists       = errors.New("register email doesnt exists")
	ErrInviationExpires             = errors.New("invitation user expires")
	ErrGetData                      = errors.New("error get user data")
	ErrUpdateData                   = errors.New("error update user data")
	ErrUserLimitReached             = errors.New("user tenant limit reached")
	ErrInvalidPosition              = errors.New("invalid position")
	ErrUserQuotaReached             = errors.New("user quota reached")
	ErrOfficerRequired              = errors.New("register partner officer is required")
)

func ErrUserQuotaReachedInfo(quota, used, pending int32) error {
	return fmt.Errorf("%w : quota %d used %d pending %d", ErrUserQuotaReached, quota, used, pending)
}
