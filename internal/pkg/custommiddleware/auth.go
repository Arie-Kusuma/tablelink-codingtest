package custommiddleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"tablelink/config"
	"tablelink/internal/adapter/repository"
	"tablelink/internal/application/model"
	"tablelink/internal/domain/auth"
	userdomain "tablelink/internal/domain/master/user"
	"tablelink/internal/pkg/validator"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/keyauth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/runsystemid/golog"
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

	RoleCode, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	state, err := j.isUserMetaValid(c.Context(), int64(RoleCode), int64(access), int64(adminAccess), claims["user_code"].(string), claims["tenant_code"].(string))
	if err != nil {
		return auth.ErrInvalidGroupAccess
	}

	if !state {
		return auth.ErrInvalidAccessRole
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) systemAdminAccess(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	access, ok := claims["access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	adminAccess, ok := claims["admin_access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	role, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	if auth.GroupCategoryAccess(role) < auth.ADMIN_ACCESS {
		return auth.ErrInsufficientAccess
	}

	RoleCode, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	state, err := j.isUserMetaValid(c.Context(), int64(RoleCode), int64(access), int64(adminAccess), claims["user_code"].(string), claims["tenant_code"].(string))
	if err != nil {
		return auth.ErrInvalidGroupAccess
	}

	if !state {
		return auth.ErrInvalidAccessRole
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) systemAdminExpiredProffAccess(c *fiber.Ctx) error {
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

	if auth.GroupCategoryAccess(role) < auth.ADMIN_ACCESS {
		return auth.ErrInsufficientAccess
	}

	RoleCode, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	state, err := j.isUserMetaValid(c.Context(), int64(RoleCode), int64(access), int64(adminAccess), claims["user_code"].(string), claims["tenant_code"].(string))
	if err != nil {
		return auth.ErrInvalidGroupAccess
	}

	if !state {
		return auth.ErrInvalidAccessRole
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("tenant_type", claims["tenant_type"].(string))
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) endUserExpiredProffAccess(c *fiber.Ctx) error {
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

	if auth.GroupCategoryAccess(role) < auth.USER_ACCESS {
		return auth.ErrInsufficientAccess
	}
	RoleCode, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	state, err := j.isUserMetaValid(c.Context(), int64(RoleCode), int64(access), int64(adminAccess), claims["user_code"].(string), claims["tenant_code"].(string))
	if err != nil {
		return auth.ErrInvalidGroupAccess
	}

	if !state {
		return auth.ErrInvalidAccessRole
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))
	c.Locals("tenant_type", j.getTenantType(claims))

	return c.Next()
}

func (j *AuthMiddleware) endUserAccess(c *fiber.Ctx) error {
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

	if auth.GroupCategoryAccess(role) < auth.USER_ACCESS {
		return auth.ErrInsufficientAccess
	}
	RoleCode, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	adminAccess, ok := claims["admin_access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	state, err := j.isUserMetaValid(c.Context(), int64(RoleCode), int64(access), int64(adminAccess), claims["user_code"].(string), claims["tenant_code"].(string))
	if err != nil {
		return auth.ErrInvalidGroupAccess
	}

	if !state {
		return auth.ErrInvalidAccessRole
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))
	c.Locals("tenant_type", j.getTenantType(claims))

	return c.Next()
}

func (j *AuthMiddleware) OneTimeAccess() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:     jwtware.SigningKey{Key: []byte(fmt.Sprintf("onetime-%s", j.Conf.JWT.Secret))},
		ErrorHandler:   j.jwtError,
		SuccessHandler: j.oneTimeAccess,
	})
}

func (j *AuthMiddleware) oneTimeAccess(c *fiber.Ctx) error {

	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	code, ok := claims["code"].(string)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}
	email, ok := claims["email"].(string)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	isExists, err := j.Cache.Exists(c.Context(), code)
	if err != nil {
		return err
	}
	if !isExists {
		return auth.ErrInsufficientAccess
	}

	data := &model.RegisterRequest{}
	err = j.Cache.Get(c.Context(), code, data)
	if err != nil {
		return err
	}

	_, err = j.Cache.Delete(c.Context(), code)
	if err != nil {
		return err
	}

	_, err = j.Cache.Delete(c.Context(), userdomain.RegisterEmailCacheKey(email))

	if err != nil {
		return err
	}

	c.Locals("user_code", data.UserCode)
	c.Locals("tenant_code", data.TenantCode)
	c.Locals("user_data", data)
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) PartnerSetPasswordAccess() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:     jwtware.SigningKey{Key: []byte(fmt.Sprintf("onetime-%s%s", j.Conf.JWT.Secret, "SET-PASSWORD"))},
		ErrorHandler:   j.jwtError,
		SuccessHandler: j.partnerSetPasswordAccess,
	})
}

func (j *AuthMiddleware) partnerSetPasswordAccess(c *fiber.Ctx) error {

	// Extract raw token from Authorization header
	authHeader := c.Get("Authorization")
	if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
		return auth.ErrInvalidToken
	}
	rawToken := authHeader[7:]

	// Validate token exists in cache (same logic as original)
	trimmedToken := rawToken[len(rawToken)-20:]
	h := hmac.New(sha256.New, []byte(fmt.Sprintf("onetime-%s%s", j.Conf.JWT.Secret, "SET-PASSWORD")))
	h.Write([]byte(trimmedToken))
	hashedToken := hex.EncodeToString(h.Sum(nil))

	exist, err := j.Cache.Exists(c.Context(), hashedToken)
	if err != nil {
		return err
	}
	if !exist {
		return auth.ErrInvalidToken
	}

	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)

	email, ok := claims["email"].(string)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}
	userCode, ok := claims["user_code"].(string)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	c.Locals("user_code", userCode)
	c.Locals("email", email)

	_, err = j.Cache.Delete(c.Context(), hashedToken)
	if err != nil {
		return err
	}

	return c.Next()
}

func (j *AuthMiddleware) extractTimezone(claims jwt.MapClaims) string {
	timezone, ok := claims["timezone"].(string)
	if !ok || timezone == "" {
		return j.Conf.JWT.DefaultTimezone
	}
	return timezone
}

func (j *AuthMiddleware) BillingProtection() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:     jwtware.SigningKey{Key: []byte(j.Conf.JWT.Secret)},
		ErrorHandler:   j.jwtError,
		SuccessHandler: j.billingAccess,
	})
}

func (j *AuthMiddleware) EndUserBillingProtection() fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:     jwtware.SigningKey{Key: []byte(j.Conf.JWT.Secret)},
		ErrorHandler:   j.jwtError,
		SuccessHandler: j.baseBillingAccess,
	})
}

func (j *AuthMiddleware) billingAccess(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	access, ok := claims["access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	adminAccess, ok := claims["admin_access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	role, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	if auth.GroupCategoryAccess(role) < auth.ADMIN_ACCESS {
		return auth.ErrInsufficientAccess
	}

	if auth.GroupCategoryAccess(role) != auth.SUPER_USER_ACCESS {
		admin := auth.GroupCategoryAccess(adminAccess)
		if !admin.HasAccess(auth.ACCESS_BILLING) {
			return auth.ErrInsufficientAccess
		}
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) baseBillingAccess(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	access, ok := claims["access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	adminAccess, ok := claims["admin_access"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	role, ok := claims["role"].(float64)
	if !ok {
		return auth.ErrInvalidGroupAccess
	}

	if auth.GroupCategoryAccess(role) < auth.ADMIN_ACCESS {
		return auth.ErrInsufficientAccess
	}

	c.Locals("user_code", claims["user_code"].(string))
	c.Locals("access", access)
	c.Locals("admin_access", adminAccess)
	c.Locals("role", role)
	c.Locals("tenant_code", claims["tenant_code"].(string))
	c.Locals("timezone", j.extractTimezone(claims))

	return c.Next()
}

func (j *AuthMiddleware) ApiKeyProtection() fiber.Handler {
	return keyauth.New(keyauth.Config{
		KeyLookup: "header:X-Api-Key",
		Validator: j.validateApiKey,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return auth.ErrInvalidApiKey
		},
		SuccessHandler: func(c *fiber.Ctx) error {
			return c.Next()
		},
	})
}

func (j *AuthMiddleware) validateApiKey(c *fiber.Ctx, key string) (bool, error) {
	// If the stored API key is already hashed (starts with $2a$ or $2b$)
	if strings.HasPrefix(j.Conf.InternalApiKey, "$2a$") || strings.HasPrefix(j.Conf.InternalApiKey, "$2b$") {
		// Compare the provided key against the hashed stored key
		err := bcrypt.CompareHashAndPassword([]byte(j.Conf.InternalApiKey), []byte(key))
		if err == nil {
			return true, nil
		}
		// Log the error for debugging (but don't expose it to the client)
		golog.Error(c.Context(), "API key hash comparison failed", err)
		return false, auth.ErrInvalidApiKey
	}

	// If the stored API key is plain text (for backward compatibility)
	if key == j.Conf.InternalApiKey {
		return true, nil
	}

	return false, auth.ErrInvalidApiKey
}

func (j *AuthMiddleware) getTenantType(claims jwt.MapClaims) string {
	tenantType, ok := claims["tenant_type"].(string)
	if !ok || tenantType == "" {
		return ""
	}
	return tenantType
}

func (j *AuthMiddleware) ProtectCallbackMidtrans() fiber.Handler {
	var midtransPayload struct {
		OrderID    string `json:"order_id"`
		StatusCode string `json:"status_code"`
		GrossAmt   string `json:"gross_amount"`
		Signature  string `json:"signature_key"`
	}

	return func(c *fiber.Ctx) error {
		if err := c.BodyParser(&midtransPayload); err != nil {
			golog.Error(c.Context(), fmt.Sprintf("Failed to parse body %s ", c.Body()), err)
			return auth.ErrInvalidSignatureKeyMidtrans
		}

		raw := midtransPayload.OrderID + midtransPayload.StatusCode + midtransPayload.GrossAmt + j.Conf.Midtrans.ServerKey
		hash := sha512.Sum512([]byte(raw))
		hashedKey := hex.EncodeToString(hash[:])

		if hashedKey != midtransPayload.Signature {
			return auth.ErrInvalidSignatureKeyMidtrans
		}

		return c.Next()
	}
}

func (j *AuthMiddleware) isUserMetaValid(ctx context.Context, role, access, adminAccess int64, user_code, tenant_code string) (bool, error) {

	return true, nil
}
