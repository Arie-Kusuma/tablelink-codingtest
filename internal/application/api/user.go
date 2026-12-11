package api

import (
	"tablelink/internal/application/model"
	"tablelink/internal/application/service"
	"tablelink/internal/pkg/custommiddleware"
	"tablelink/internal/pkg/formatter"
	"tablelink/internal/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type UserAPI interface {
	// Create(c *fiber.Ctx) error
	// CreateBulk(c *fiber.Ctx) error
	// Get(c *fiber.Ctx) error
	// Update(c *fiber.Ctx) error
	// UpdateBulk(c *fiber.Ctx) error
	// Delete(c *fiber.Ctx) error
	List(c *fiber.Ctx) error
}

type UserHandler struct {
	Validator   validator.Validator `inject:"validator"`
	UserService service.UserService `inject:"userService"`
}

func UserRoutes(router fiber.Router, middleware custommiddleware.AuthMiddlewareService, h UserAPI) {

	router.Get("/users", h.List)
	// router.Put("/users/:code", middleware.EndUserExpiredProffProtection(), middleware.UserTokenLimiter(), h.Update)

	// router.Get("/users/:code", middleware.EndUserExpiredProffProtection(), middleware.UserTokenLimiter(), h.Get)
	// 	user := router.Group("/users", middleware.SystemAdminProtection(), middleware.UserTokenLimiter())
	// 	{
	// 		user.Post("", h.Create)
	//
	// 	}

	// router.Get("/users/:code", middleware.EndUserExpiredProffProtection(), middleware.UserTokenLimiter(), h.Get)
}

//	func (h *UserHandler) Create(c *fiber.Ctx) error {
//		var req model.CreateUserRequest
//
//		if err := c.BodyParser(&req); err != nil {
//			return err
//		}
//
//		req.CreatedBy = c.Locals("user_code").(string)
//
//		if !req.IsNameValid() {
//			return master.ErrInvalidValue("Name")
//		}
//
//		if !req.IsPhoneNumberValid() {
//			return master.ErrInvalidValue("Phone Number")
//		}
//
//		if err := h.Validator.Validate(c.Context(), req); err != nil {
//			return err
//		}
//
//		if err := h.UserService.Create(c.Context(), req); err != nil {
//			return err
//		}
//
//		return c.Status(fiber.StatusCreated).JSON(formatter.NewSuccessResponse(formatter.Success, "success"))
//	}
//
//	func (h *UserHandler) Get(c *fiber.Ctx) error {
//		code := c.Params("code")
//
//		if len(code) == 0 {
//			code = c.Locals("user_code").(string)
//		}
//
//		_, err := h.UserService.Get(c.Context(), code)
//		if err != nil {
//			return err
//		}
//
//		resp := model.GetUserResponse{
//			// Code:      data.Code.String(),
//			// Name:      data.Name,
//			// GroupCode: data.GroupCode.String,
//			// // GroupName:          data.Group.Name,
//			// ActiveIndicator:    data.ActiveIndicator,
//			// ProfileName:        data.ProfileName,
//			// Email:              data.Email.String,
//			// Gender:             data.Gender.String,
//			// BirthDate:          _birthDate,
//			// PhoneNumber:        data.PhoneNumber.String,
//			// PasswordLastUpdate: _pwdLastUpDate,
//			// ExpiredDate:        _expiredDate,
//			// IsNeedChangePwd:    data.IsNeedPwdChange,
//			// PreferredLanguage:  data.PreferredLanguage,
//		}
//
//		return c.Status(fiber.StatusOK).JSON(formatter.NewSuccessResponse(formatter.Success, resp))
//	}
//
//	func (h *UserHandler) Update(c *fiber.Ctx) error {
//		var req model.UpdateUserRequest
//
//		if err := c.BodyParser(&req); err != nil {
//			return err
//		}
//
//		code := c.Params("code")
//		req.Code = code
//		req.UpdatedBy = c.Locals("user_code").(string)
//		req.TenantCode = c.Locals("tenant_code").(string)
//
//		if !req.IsNameValid() {
//			return master.ErrInvalidValue("Name")
//		}
//
//		if !req.IsPhoneNumberValid() {
//			return master.ErrInvalidValue("Phone Number")
//		}
//
//		if err := h.Validator.Validate(c.Context(), req); err != nil {
//			return err
//		}
//
//		if err := h.UserService.Update(c.Context(), req); err != nil {
//			return err
//		}
//
//		return c.Status(fiber.StatusOK).JSON(formatter.NewSuccessResponse(formatter.Success, "success"))
//	}
func (h *UserHandler) List(c *fiber.Ctx) error {
	limit := uint64(c.QueryInt("limit", 10))
	page := uint64(c.QueryInt("page", 1))
	search := c.Query("search", "")

	offset := (page - 1) * limit

	users, total, err := h.UserService.List(c.Context(), limit, offset, search)
	if err != nil {
		return err
	}

	resp := model.ListUserResponse{
		Total: total,
	}
	curUsers := []*model.GetUserResponse{}
	for _, user := range users {
		curUsers = append(curUsers, &model.GetUserResponse{
			ID:         user.ID,
			Name:       user.Name,
			RoleID:     user.RoleID,
			RoleName:   user.RoleName,
			Email:      user.Email,
			LastAccess: user.LastAccess,
		})
	}
	resp.Users = curUsers

	return c.Status(fiber.StatusOK).JSON(formatter.NewSuccessResponse(formatter.Success, resp))
}
