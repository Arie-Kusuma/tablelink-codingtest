package model

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"tablelink/internal/domain/shared"
	"tablelink/internal/domain/shared/identity"
	"tablelink/internal/pkg/regex"

	"gopkg.in/guregu/null.v4"
)

type CreateUserRequest struct {
	Code            string    `json:"code" validate:"required,alphanum"`
	Name            string    `json:"name" validate:"required,max=100"`
	ActiveIndicator string    `json:"active_indicator" validate:"required"`
	GroupCode       string    `json:"group_code,omitempty"`
	ProfileName     string    `json:"profile_name" validate:"required,max=100"`
	Email           string    `json:"email" validate:"omitempty,email,max=100"`
	Gender          string    `json:"gender" validate:"required"`
	Password        string    `json:"password" validate:"required"`
	BirthDate       time.Time `json:"birth_date,omitempty"`
	PhoneNumber     string    `json:"phone_number,omitempty"`
	ExpiredDate     time.Time `json:"expired_date,omitempty"`
	CreatedBy       string    `json:"created_by" validate:"required"`
	TCConsent       bool
	AgeCosent       bool
	PPConsent       bool
	TenantCode      string
}

type GetUserResponse struct {
	ID         string    `json:"id"`
	RoleID     string    `json:"role_id"`
	RoleName   string    `json:"role_name"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	LastAccess null.Time `json:"last_access,omitempty"`
}
type ListUserResponse struct {
	Total uint64             `json:"total"`
	Users []*GetUserResponse `json:"users"`
}

type UpdateUserRequest struct {
	Code              string    `json:"code"`
	Name              string    `json:"name" validate:"required"`
	ActiveIndicator   string    `json:"active_indicator" validate:"required"`
	GroupCode         string    `json:"group_code,omitempty"`
	ProfileName       string    `json:"profile_name" validate:"required"`
	Email             string    `json:"email" validate:"omitempty,email"`
	PhoneNumber       string    `json:"phone_number,omitempty"`
	Gender            string    `json:"gender" validate:"required"`
	BirthDate         time.Time `json:"birth_date,omitempty"`
	ExpiredDate       time.Time `json:"expired_date,omitempty"`
	UpdatedBy         string    `json:"updated_by" validate:"required"`
	PreferredLanguage string    `json:"preferred_language"`
	TenantCode        string    `json:"-"`
}
type UpdatePasswordRequest struct {
	Code      string `json:"code"`
	Password  string `json:"password" validate:"required"`
	UpdatedBy string `json:"updated_by" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type RemoveUserGroupRequest struct {
	UserCode  string `validate:"required"`
	UpdatedBy string `validate:"required"`
}
type RegisterRequest struct {
	KeyReturn    string `json:"key_return"`
	Type         string `json:"type"`
	UserCode     string `json:"user_code"`
	JobTitle     string `json:"job_title" validate:"max=100"`
	TenantName   string `json:"tenant_name" validate:"required_if=Type 1,max=250"`
	TenantSlug   string `json:"tenant_slug"`
	TenantType   string `json:"tenant_type" validate:"required_if=Type 1"`
	ReferralCode string `json:"referral_code" validate:"max=100"`

	TCConsent            bool `json:"tc_consent" validate:"required_if=Type 1"`
	AgeConsent           bool `json:"age_consent" validate:"required_if=Type 1"`
	PrivacyPolicyConsent bool `json:"privacy_policy_consent" validate:"required_if=Type 1"`

	Email      string    `json:"email" validate:"required,email,max=100"`
	Name       string    `json:"name" validate:"required,max=100"`
	Phone      string    `json:"phone"`
	Gender     string    `json:"gender"`
	BirthDate  time.Time `json:"birth_date,omitempty"`
	Role       int64     `json:"role" validate:"required_if=Type 2"`
	Access     int64     `json:"access" validate:"required_if=Type 2"`
	TenantCode string    `json:"tenant_code" validate:"required"`
	DeviceInfo string    `json:"device_info"`
	CreatedBy  string    `json:"created_by" validate:"required"`

	Position string `json:"position" validate:"required"`
}

func (r *RegisterRequest) IsValidCreatedBy() bool {
	createdBy := identity.FromStringOrNil(r.CreatedBy)
	if identity.IsZeroID(createdBy) {
		return false
	}
	return true
}

type SetUserPasswordRequest struct {
	Password  string `json:"password" validate:"required"`
	UserCode  string `validate:"required"`
	UpdatedBy string `validate:"required"`
}

func (e *CreateUserRequest) IsNameValid() bool {
	return regexp.MustCompile(regex.ONLY_ALPHANUMERICS_AND_WHITESPACE).MatchString(e.Name)
}

func (e *CreateUserRequest) IsPhoneNumberValid() bool {
	return regexp.MustCompile(regex.PHONE_PATTERN).MatchString(e.PhoneNumber)
}

func (e *UpdateUserRequest) IsNameValid() bool {
	return regexp.MustCompile(regex.ONLY_ALPHANUMERICS_AND_WHITESPACE).MatchString(e.Name)
}

func (e *UpdateUserRequest) IsPhoneNumberValid() bool {
	return regexp.MustCompile(regex.PHONE_PATTERN).MatchString(e.PhoneNumber)
}

type ChangeUserPasswordRequest struct {
	UserCode           string `validate:"required"`
	CurrentPassword    string `json:"current_password"`
	NewPassword        string `json:"new_password" validate:"required,max=12,min=8,strong-password"`
	ConfirmNewPassword string `json:"confirm_new_password" validate:"required,max=12,min=8,strong-password"`
}

func (c *ChangeUserPasswordRequest) TrimSpace() {
	c.CurrentPassword = strings.TrimSpace(c.CurrentPassword)
	c.NewPassword = strings.TrimSpace(c.NewPassword)
	c.ConfirmNewPassword = strings.TrimSpace(c.ConfirmNewPassword)
}

type UserOnboardResponse struct {
	OnboardingProgress   shared.Map `json:"onboarding_progress"`
	TenantType           string     `json:"tenant_type"`
	IsSuperUser          bool       `json:"is_super_user"`
	IsTenantGetOnboard   bool       `json:"is_get_onboard"`
	IsCanDeleteDummyData bool       `json:"is_can_delete_dummy_data"`
}

type UpdateUserOnboardRequest struct {
	Email              string
	UserCode           string
	UpdatedBy          string
	TenantCode         string
	Module             string     `json:"module"`
	OnboardingProgress shared.Map `json:"onboarding_progress"`
}

type UpdateUserConsentsRequest struct {
	Token string `json:"token" validate:"required"`
}

type AvailabilityCheck struct {
	Email string `validate:"required"`
	Name  string `validate:"required"`
}

type UserInviteVerify struct {
	UserCode   string `json:"user_code" validate:"required"`
	TenantCode string `json:"tenant_code" validate:"required"`
}

type RegisterPartnerRequest struct {
	TenantName  string `json:"tenant_name" validate:"required,max=250"`
	TenantType  string `json:"tenant_type"`
	FromPartner string `json:"from_partner"`
	Email       string `json:"email" validate:"required,email"`
	Phone       string `json:"phone"`
	UserName    string `json:"user_name" validate:"required"`

	UserIDPartner string `json:"user_id_partner" validate:"required"`
	Position      string `json:"position" validate:"required"`

	TCConsent            bool `json:"tc_consent"`
	AgeConsent           bool `json:"age_consent"`
	PrivacyPolicyConsent bool `json:"privacy_policy_consent"`

	TenantCode identity.ID
}

type RegisterPartnerResponse struct {
	TenantID string `json:"tenant_id"`
}

type RegisterViaOauthRequest struct {
	Email        string `json:"email" validate:"required,email"`
	Phone        string `json:"phone"`
	Name         string `json:"name" validate:"required"`
	TenantName   string `json:"tenant_name" validate:"required,max=250"`
	TenantType   string `json:"tenant_type" validate:"required"`
	Position     string `json:"position" validate:"required"`
	ReferralCode string `json:"referral_code" validate:"max=100"`

	TCConsent            bool `json:"tc_consent"`
	AgeConsent           bool `json:"age_consent"`
	PrivacyPolicyConsent bool `json:"privacy_policy_consent"`

	DeviceInfo string `json:"device_info"`
	Provider   string `json:"provider"`
	ProviderID string `json:"provider_id"`
	RegisterID string `json:"register_id"`
}

func (r *RegisterViaOauthRequest) GetTCConsent() string {
	if r.TCConsent {
		return shared.YES
	}
	return shared.NO
}

func (r *RegisterViaOauthRequest) GetAgeConsent() string {
	if r.AgeConsent {
		return shared.YES
	}
	return shared.NO
}

func (r *RegisterViaOauthRequest) GetPrivacyPolicyConsent() string {
	if r.PrivacyPolicyConsent {
		return shared.YES
	}
	return shared.NO
}

type RegisterViaOauthResponse struct {
	AccessToken           string    `json:"access_token"`
	AccessTokenExpiredAt  time.Time `json:"access_token_expired_at"`
	RefreshToken          string    `json:"refresh_token"`
	RefreshTokenExpiredAt time.Time `json:"refresh_token_expired_at"`
}

type BindingOauthRequest struct {
	AcceptBinding bool   `json:"accept_binding" validate:"required"`
	RegisterID    string `json:"register_id"`
	UserCode      string `json:"user_code"`
	Email         string `json:"email"`
	ProviderID    string `json:"provider_id"`
	Provider      string `json:"provider"`
}

type UserOnboardingData struct {
	UserCode        string     `json:"user_code"`
	ProfileName     string     `json:"profile_name"`
	TenantCode      string     `json:"tenant_code"`
	TenantName      string     `json:"tenant_name"`
	Module          string     `json:"module"`
	OnboardProgress shared.Map `json:"onboard_progress"`
	CreatedAt       time.Time  `json:"created_at"`
}

type RegisterPartnerGantariRequest struct {
	PartnerReferenceNo string `json:"partnerReferenceNo"`
	CooperativeId      string `json:"cooperativeId"`
	CooperativeName    string `json:"cooperativeName"`
	CooperativeEmail   string `json:"cooperativeEmail"`
	CooperativePhone   string `json:"cooperativePhone"`
	Address            string `json:"address"`
	City               string `json:"city"`
	Province           string `json:"province"`
	SolutionName       string `json:"solutionName"`
	ApprovalDate       string `json:"approvalDate"`
	TenantType         string `json:"tenantType"`
}

type PartnerUpdateManagementGantariRequest struct {
	PartnerReferenceNo string                  `json:"partnerReferenceNo"`
	CooperativeId      string                  `json:"cooperativeId"`
	TpCooperativeId    string                  `json:"tpCooperativeId" validate:"uuid"`
	Officers           []*PartnerUpdateOfficer `json:"officers"`
}

type PartnerUpdateOfficer struct {
	Name     string `json:"name"`
	Position string `json:"position"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Ktp      string `json:"ktp"`
	UserId   string `json:"userId"`
}

type UserLoginLogFilter struct {
	Schema    string
	Limit     uint64
	Page      uint64
	Search    string `query:"search"`
	StartDate string `query:"start_date"`
	EndDate   string `query:"end_date"`
	RoleCode  uint64 `query:"role_code"`
	TimeZone  string
}

func (u *UserLoginLogFilter) ToFilter() (map[string]interface{}, error) {
	now := time.Now()

	if u.StartDate == "" {
		u.StartDate = fmt.Sprintf("%d-01-01", now.Year())
	}

	if u.EndDate == "" {
		u.EndDate = fmt.Sprintf("%d-%02d-%02d", now.Year(), now.Month(), now.Day())
	}

	startDate, err := time.Parse("2006-01-02", u.StartDate)
	if err != nil {
		return nil, err
	}

	endDate, err := time.Parse("2006-01-02", u.EndDate)
	if err != nil {
		return nil, err
	}

	offset := (u.Page - 1) * u.Limit

	return map[string]interface{}{
		"start_date": startDate,
		"end_date":   endDate,
		"schema":     u.Schema,
		"search":     u.Search,
		"role_code":  u.RoleCode,
		"limit":      u.Limit,
		"offset":     offset,
		"timezone":   u.TimeZone,
	}, nil
}
