package service

import (
	"context"
	"time"

	"tablelink/config"

	"tablelink/internal/adapter/repository"
	"tablelink/internal/application/model"
	"tablelink/internal/domain/auth"
	"tablelink/internal/domain/master"
	"tablelink/internal/domain/master/user"
	"tablelink/internal/domain/shared/identity"

	"github.com/golang-jwt/jwt/v5"
	"github.com/runsystemid/golog"
	"golang.org/x/crypto/bcrypt"
)

//go:generate mockgen -destination=mocks/auth.go -package=mocks -source=auth.go
type AuthService interface {
	Login(ctx context.Context, data model.LoginRequest) (*master.User, error)
	GenerateToken(ctx context.Context, userID, roleID, timeZone string) (*model.GenerateToken, error)
	RefreshToken(ctx context.Context, data model.RefreshTokenRequest) (*model.RefreshToken, error)
}

type Auth struct {
	Config              *config.Config        `inject:"config"`
	UserRepository      user.Repository       `inject:"userRepository"`
	AuthCacheRepository auth.AuthRepository   `inject:"authRepository"`
	UserService         UserService           `inject:"userService"`
	Cache               repository.RedisCache `inject:"cache"`
}

func (a *Auth) Login(ctx context.Context, data model.LoginRequest) (*master.User, error) {
	return &master.User{}, nil
}

func (a *Auth) GenerateToken(ctx context.Context, userID, roleID, timeZone string) (*model.GenerateToken, error) {
	generateToken := &model.GenerateToken{}
	generateToken.SessionId = identity.NewID().String()

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return nil, err
	}

	// generate access token
	generateToken.AccessTokenExpiredAt = time.Now().In(loc).Add(a.Config.JWT.AccessTokenExpire) // 12 hours expiration
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role_id": roleID,
	})

	accessToken, err := token.SignedString([]byte(a.Config.JWT.Secret))
	if err != nil {
		return nil, err
	}
	generateToken.AccessToken = accessToken

	// generate refresh token
	generateToken.RefreshTokenExpiredAt = time.Now().In(loc).Add(a.Config.JWT.RefreshTokenExpire) // 7 days expiration
	token = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":    userID,
		"role_id":    roleID,
		"exp":        generateToken.RefreshTokenExpiredAt.Unix(),
		"timezone":   timeZone,
		"session_id": generateToken.SessionId,
	})

	refreshToken, err := token.SignedString([]byte(a.Config.JWT.Secret))
	if err != nil {
		return nil, err
	}
	generateToken.RefreshToken = refreshToken

	// trim access token to 20 characters
	trimmedAccessToken := accessToken[:20]

	// hash access token
	hashedAccessToken, err := bcrypt.GenerateFromPassword([]byte(trimmedAccessToken), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// update access token
	if err := a.AuthCacheRepository.UpdateAccessToken(ctx, userID, string(hashedAccessToken)); err != nil {
		return nil, err
	}

	return generateToken, nil
}

func (a *Auth) RefreshToken(ctx context.Context, data model.RefreshTokenRequest) (*model.RefreshToken, error) {
	refreshToken := &model.RefreshToken{}
	sessionId := ""

	token, err := jwt.Parse(data.RefreshToken, func(token *jwt.Token) (interface{}, error) {
		return []byte(a.Config.JWT.Secret), nil
	})
	if err != nil {
		golog.Error(ctx, "error parsing refresh token", err)
		return nil, auth.ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, auth.ErrInvalidToken
	}

	userID := claims["user_id"].(string)
	role := uint64(claims["role_id"].(float64))
	timeZone := claims["timezone"].(string)
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return nil, err
	}

	// generate access token
	refreshToken.AccessTokenExpiredAt = time.Now().In(loc).Add(a.Config.JWT.AccessTokenExpire)
	token = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_code":  userID,
		"role":       role,
		"exp":        refreshToken.AccessTokenExpiredAt.Unix(), // 12 hours expiration
		"timezone":   timeZone,
		"session_id": sessionId,
	})

	accessToken, err := token.SignedString([]byte(a.Config.JWT.Secret))
	if err != nil {
		golog.Error(ctx, "error signing access token", err)
		return nil, err
	}

	refreshToken.AccessToken = accessToken

	// trim access token to 20 characters before hashing
	trimmedAccessToken := accessToken[:20]

	hashedAccessToken, err := bcrypt.GenerateFromPassword([]byte(trimmedAccessToken), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	if err := a.AuthCacheRepository.UpdateAccessToken(ctx, userID, string(hashedAccessToken)); err != nil {
		return nil, err
	}

	return refreshToken, nil
}
