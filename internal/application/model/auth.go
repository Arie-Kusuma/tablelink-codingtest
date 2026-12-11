package model

import (
	"time"
)

type LoginRequest struct {
	Email             string `json:"email" validate:"required"`
	Password          string `json:"password" validate:"required"`
	TimeZone          string `json:"timezone" validate:"required"`
	SkipPasswordCheck bool   `json:"-"` // default: false
	FARegister        bool   `json:"fa_register"`
}

type LoginResponse struct {
	AccessToken           string    `json:"access_token"`
	AccessTokenExpiredAt  time.Time `json:"access_token_expired_at"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiredAt time.Time `json:"refresh_token_expired_at"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}
type SwitchTenantRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
	TenantCode   string `json:"tenant_code" validate:"required"` // tenant target
	TenantFrom   string `json:"-"`
}

type RefreshTokenResponse struct {
	AccessToken          string    `json:"access_token"`
	AccessTokenExpiredAt time.Time `json:"access_token_expired_at"`
}

type GenerateToken struct {
	AccessToken           string    `json:"access_token"`
	AccessTokenExpiredAt  time.Time `json:"access_token_expired_at"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiredAt time.Time `json:"refresh_token_expired_at"`
	SessionId             string    `json:"-"`
}

type RefreshToken struct {
	AccessToken           string    `json:"access_token"`
	AccessTokenExpiredAt  time.Time `json:"access_token_expired_at"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiredAt time.Time `json:"refresh_token_expired_at"`
}
