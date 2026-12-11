package api

import (
	"tablelink/config"
	"tablelink/internal/adapter/repository"
	"tablelink/internal/application/model"
	"tablelink/internal/application/service"
	"tablelink/internal/pkg/custommiddleware"
	"tablelink/internal/pkg/formatter"
	"tablelink/internal/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type AuthAPI interface {
	Login(c *fiber.Ctx) error
}

type AuthHandler struct {
	Config      *config.Config        `inject:"config"`
	Validator   validator.Validator   `inject:"validator"`
	AuthService service.AuthService   `inject:"authService"`
	UserService service.UserService   `inject:"userService"`
	Cache       repository.RedisCache `inject:"cache"`
}

func AuthRoutes(router fiber.Router, authMiddleware custommiddleware.AuthMiddlewareService, h AuthAPI) {
	router.Post("/login", h.Login)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req model.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return err
	}

	if len(req.TimeZone) == 0 {
		req.TimeZone = "Asia/Jakarta"
	}

	if err := h.Validator.Validate(c.Context(), req); err != nil {
		return err
	}

	// _user, err := h.AuthService.Login(c.Context(), req)
	// if err != nil {
	// 	return err
	// }
	//
	// 	generateToken, err := h.AuthService.GenerateToken(c.Context(), _user.Code.String(), _user.TenantDefault.String(), req.TimeZone, _user.TenantType, _user.FromPartner, auth.GroupCategoryAccess(_user.RoleCode), auth.Access(_user.UserAccess), auth.GroupCategoryAccess(_user.AdminAccess))
	// 	if err != nil {
	// 		return err
	// 	}

	// res := model.LoginResponse{
	// 	AccessToken:           generateToken.AccessToken,
	// 	AccessTokenExpiredAt:  generateToken.AccessTokenExpiredAt,
	// 	RefreshToken:          generateToken.RefreshToken,
	// 	RefreshTokenExpiredAt: generateToken.RefreshTokenExpiredAt,
	// }

	return c.Status(fiber.StatusOK).JSON(formatter.NewSuccessResponse(formatter.Success, model.LoginResponse{}))
}
