package custommiddleware

import (
	"errors"

	"tablelink/config"
	"tablelink/internal/adapter/repository"
	"tablelink/internal/domain/auth"
	"tablelink/internal/pkg/validator"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type AuthMiddlewareService interface {
	JWTbaseProtection() fiber.Handler
}

type AuthMiddleware struct {
	Conf      *config.Config        `inject:"config"`
	Cache     repository.RedisCache `inject:"cache"`
	Validator validator.Validator   `inject:"validator"`
	Redis     repository.RedisCache `inject:"cache"`
}

func (j *AuthMiddleware) Startup() error {
	return nil
}

func (j *AuthMiddleware) Shutdown() error {
	return nil
}

func (j *AuthMiddleware) JWTbaseProtection() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:     jwtware.SigningKey{Key: []byte(j.Conf.JWT.Secret)},
		ErrorHandler:   j.jwtError,
		SuccessHandler: j.baseAccess,
	})
}

func (j *AuthMiddleware) jwtError(c *fiber.Ctx, err error) error {
	if errors.Is(err, jwtware.ErrJWTMissingOrMalformed) {
		return auth.ErrInvalidToken
	}

	if errors.Is(err, jwt.ErrTokenMalformed) {
		return auth.ErrInvalidToken
	}

	if errors.Is(err, jwt.ErrTokenExpired) {
		return auth.ErrTokenExpired
	}

	return err
}

func (j *AuthMiddleware) basicAuthUnauthorized(c *fiber.Ctx) error {
	return auth.ErrInvalidBasicAuth
}

func (j *AuthMiddleware) baseAccess(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	access, ok := claims["access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}
	role, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	adminAccess, ok := claims["admin_access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	// if j.isTenantExpired(c.Context(), claims["tenant_code"].(string)) {
	// 	return auth.ErrTenantExpired
	// }

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) extractTimezone(claims jwt.MapClaims) string {
	timezone, ok := claims["timezone"].(string)
	if !ok || timezone == "" {
		return j.Conf.JWT.DefaultTimezone
	}
	return timezone
}
