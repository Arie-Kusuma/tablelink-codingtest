package auth

import (
	"errors"
	"fmt"
)

var (
	ErrUsernameOrEmailNotFound     = errors.New("auth.user.not_found")
	ErrUserTenantNotFound          = errors.New("user tenant not found")
	ErrTenantNotFound              = errors.New("tenant not found")
	ErrInvalidPassword             = errors.New("auth.user.invalid_password")
	ErrUserInactive                = errors.New("user inactive")
	ErrInvalidToken                = errors.New("invalid token")
	ErrTokenExpired                = errors.New("token expired")
	ErrInvalidGroupAccess          = errors.New("invalid group access")
	ErrInsufficientAccess          = errors.New("insufficient access")
	ErrInvalidBasicAuth            = errors.New("invalid basic auth")
	ErrTenantExpired               = errors.New("tenant expired")
	ErrInvalidApiKey               = errors.New("invalid api key")
	ErrOngoingRegister             = errors.New("auth.user.email_not_verified")
	ErrInvalidIdempotencyKey       = errors.New("invalid idempotency key")
	ErrInvalidSignatureKeyMidtrans = errors.New("invalid signature key midtrans")
	ErrInvalidAccessRole           = errors.New("invalid access/role")
	ErrUserOnlyUsingOauth          = errors.New("user only using oauth")
)

func NewErrOnlyUsingOauth(provider string) error {
	return fmt.Errorf("%w %s", ErrUserOnlyUsingOauth, provider)
}
