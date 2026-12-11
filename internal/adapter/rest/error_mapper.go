package rest

import (
	"tablelink/internal/adapter/repository/sqlx"
	"tablelink/internal/domain/auth"
	"tablelink/internal/domain/master"
	"tablelink/internal/domain/master/user"
	"tablelink/internal/pkg/formatter"

	"github.com/gofiber/fiber/v2"
)

var CodeMap = map[error]formatter.Status{

	// tenant qris midtrans
	// master
	master.ErrDataNotFound:          formatter.DataNotFound,
	master.ErrDuplicateData:         formatter.DataConflict,
	master.ErrAlreadyExists:         formatter.DataConflict,
	master.ErrInvalidUserInputValue: formatter.InvalidRequest,

	// user
	user.ErrEmailUserAlreadyExists:       formatter.DataConflict,
	user.ErrRequestRegisterAlreadyExists: formatter.DataConflict,
	user.ErrInvalidCurrentPass:           formatter.InvalidRequest,
	user.ErrNewPassMatch:                 formatter.InvalidRequest,
	user.ErrNewPassNotMatch:              formatter.InvalidRequest,
	user.ErrInvalidCurrentPass:           formatter.InvalidRequest,
	user.ErrUserCodeInvalid:              formatter.InvalidRequest,
	user.ErrRegisterEmailNotExists:       formatter.InvalidRequest,
	user.ErrInviationExpires:             formatter.InvalidRequest,
	user.ErrDataNotFound:                 formatter.InvalidRequest,
	user.ErrUserLimitReached:             formatter.LimitUserInGroupExceeded,
	user.ErrInvalidPosition:              formatter.UnprocessableEntity,
	user.ErrUserQuotaReached:             formatter.InvalidRequest,
	user.ErrOfficerRequired:              formatter.InvalidRequest,

	// database
	sqlx.ErrDatabase: formatter.DatabaseError,
	sqlx.ErrQuery:    formatter.DatabaseError,

	// auth
	auth.ErrUsernameOrEmailNotFound:     formatter.Unauthorized,
	auth.ErrUserTenantNotFound:          formatter.Unauthorized,
	auth.ErrTenantNotFound:              formatter.Unauthorized,
	auth.ErrInvalidPassword:             formatter.Unauthorized,
	auth.ErrUserInactive:                formatter.UserInactive,
	auth.ErrInvalidToken:                formatter.Unauthorized,
	auth.ErrTokenExpired:                formatter.Unauthorized,
	auth.ErrInvalidGroupAccess:          formatter.Unauthorized,
	auth.ErrInsufficientAccess:          formatter.Unauthorized,
	auth.ErrInvalidBasicAuth:            formatter.Unauthorized,
	auth.ErrTenantExpired:               formatter.TenantExpired,
	auth.ErrInvalidApiKey:               formatter.Unauthorized,
	auth.ErrOngoingRegister:             formatter.Unauthorized,
	auth.ErrInvalidIdempotencyKey:       formatter.Unauthorized,
	auth.ErrInvalidSignatureKeyMidtrans: formatter.Unauthorized,
	auth.ErrInvalidAccessRole:           formatter.InvalidAccess,
	auth.ErrUserOnlyUsingOauth:          formatter.InvalidRequest,
}

var StatusMap = map[error]int{
	// master
	master.ErrDataNotFound:          fiber.StatusNotFound,
	master.ErrDuplicateData:         fiber.StatusConflict,
	master.ErrAlreadyExists:         fiber.StatusConflict,
	master.ErrInvalidUserInputValue: fiber.StatusBadRequest,

	// user
	user.ErrEmailUserAlreadyExists:       fiber.StatusConflict,
	user.ErrRequestRegisterAlreadyExists: fiber.StatusConflict,
	user.ErrEmailUserAlreadyExists:       fiber.StatusBadRequest,
	user.ErrNewPassMatch:                 fiber.StatusBadRequest,
	user.ErrNewPassNotMatch:              fiber.StatusBadRequest,
	user.ErrInvalidCurrentPass:           fiber.StatusBadRequest,
	user.ErrUserCodeInvalid:              fiber.StatusBadRequest,
	user.ErrRegisterEmailNotExists:       fiber.StatusBadRequest,
	user.ErrInviationExpires:             fiber.StatusBadRequest,
	user.ErrDataNotFound:                 fiber.StatusBadRequest,
	user.ErrUserLimitReached:             fiber.StatusUnprocessableEntity,
	user.ErrInvalidPosition:              fiber.StatusUnprocessableEntity,
	user.ErrUserQuotaReached:             fiber.StatusBadRequest,
	user.ErrOfficerRequired:              fiber.StatusBadRequest,

	// auth
	auth.ErrUsernameOrEmailNotFound:     fiber.StatusUnauthorized,
	auth.ErrUserTenantNotFound:          fiber.StatusUnauthorized,
	auth.ErrTenantNotFound:              fiber.StatusUnauthorized,
	auth.ErrInvalidPassword:             fiber.StatusUnauthorized,
	auth.ErrInvalidToken:                fiber.StatusUnauthorized,
	auth.ErrTokenExpired:                fiber.StatusUnauthorized,
	auth.ErrInvalidGroupAccess:          fiber.StatusUnauthorized,
	auth.ErrInsufficientAccess:          fiber.StatusUnauthorized,
	auth.ErrInvalidBasicAuth:            fiber.StatusUnauthorized,
	auth.ErrTenantExpired:               fiber.StatusUnauthorized,
	auth.ErrInvalidApiKey:               fiber.StatusUnauthorized,
	auth.ErrOngoingRegister:             fiber.StatusUnauthorized,
	auth.ErrInvalidIdempotencyKey:       fiber.StatusUnauthorized,
	auth.ErrInvalidSignatureKeyMidtrans: fiber.StatusUnauthorized,
	auth.ErrInvalidAccessRole:           fiber.StatusUnauthorized,
	auth.ErrUserOnlyUsingOauth:          fiber.StatusBadRequest,
}
