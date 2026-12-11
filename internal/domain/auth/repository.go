package auth

import "context"

//go:generate mockgen -destination=mocks/repository.go -package=mocks -source=repository.go
type AuthRepository interface {
	UpdateAccessToken(ctx context.Context, userCode, accessToken string) error
}
