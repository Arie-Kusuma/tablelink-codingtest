package user

import (
	"fmt"
	"tablelink/internal/domain/shared"
)

func RegisterEmailCacheKey(email string) string {
	return shared.REDIS_KEY_SELF_REGISTER + "-" + email
}

func RegisterCodeCacheKey() string {
	return shared.REDIS_KEY_SELF_REGISTER + "-" + shared.GenerateRandomString(10)
}

func ExistingUserRegisterURL(baseURL, redirect string) string {
	return fmt.Sprintf("%s%s", baseURL, redirect)
}

func RegisterURL(baseURL, redirect, keyReturn string) string {
	return fmt.Sprintf("%s%s?data-code=%s", baseURL, redirect, keyReturn)
}

func ConfirmInvitationURL(baseURL, redirect, keyReturn string) string {
	return fmt.Sprintf("%s%s?data-code=%s", baseURL, redirect, keyReturn)
}

func InvitationEmailCacheKey(userCode, tenantCode string) string {
	return shared.REDIS_KEY_INVITE_REGISTER + "-" + userCode + "-" + tenantCode
}

var DEFAULT_ONBOARDING_VALUE = shared.Map{
	"meta": shared.Map{
		"is_onboarding_done": false,
	},
}

var DEFAULT_PREFERRED_LANGUAGE = "id"

var DEFAULT_TIMEZONE = "Asia/Jakarta"
