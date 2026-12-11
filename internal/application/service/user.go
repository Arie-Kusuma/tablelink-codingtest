package service

import (
	"context"

	"tablelink/config"
	"tablelink/internal/adapter/repository"
	"tablelink/internal/domain/master"
	"tablelink/internal/domain/master/user"
)

//go:generate mockgen -destination=mocks/user.go -package=mocks -source=user.go
type UserService interface {
	// Create(ctx context.Context, data model.CreateUserRequest) error
	// Get(ctx context.Context, code string) (*master.User, error)
	// Update(ctx context.Context, data model.UpdateUserRequest) error
	List(ctx context.Context, limit, offset uint64, search string) ([]*master.User, uint64, error)
}

type User struct {
	Config         *config.Config        `inject:"config"`
	Cache          repository.RedisCache `inject:"cache"`
	UserRepository user.Repository       `inject:"userRepository"`
}

// func (u *User) Create(ctx context.Context, data model.CreateUserRequest) error {
// 	_user := &master.User{
// 		Code:               identity.FromStringOrNil(data.Code),
// 		Name:               data.Name,
// 		TenantDefault:      identity.FromStringOrNil(data.TenantCode),
// 		ActiveIndicator:    data.ActiveIndicator,
// 		ProfileName:        data.ProfileName,
// 		Gender:             null.StringFrom(data.Gender),
// 		OnboardingProgress: user.DEFAULT_ONBOARDING_VALUE,
// 		PreferredLanguage:  user.DEFAULT_PREFERRED_LANGUAGE,
// 		Entity: entity.Entity{
// 			CreatedBy: identity.FromStringOrNil(data.CreatedBy),
// 		},
// 	}
//
// 	if data.TCConsent {
// 		_user.TnCConsent = shared.YES
// 	}
//
// 	if data.AgeCosent {
// 		_user.AgeConsent = shared.YES
// 	}
//
// 	if data.PPConsent {
// 		_user.PPConsent = shared.YES
// 	}
//
// 	if data.GroupCode != "" {
// 		_user.GroupCode = null.StringFrom(data.GroupCode)
// 	}
//
// 	if data.Email != "" {
// 		_user.Email = null.StringFrom(data.Email)
// 	}
//
// 	if !data.BirthDate.IsZero() {
// 		_birthDate, err := dtf.ParseAndFormatDate(data.BirthDate)
// 		if err != nil {
// 			return err
// 		}
// 		_user.BirthDate = null.StringFrom(_birthDate)
// 	}
//
// 	if data.PhoneNumber != "" {
// 		_user.PhoneNumber = null.StringFrom(data.PhoneNumber)
// 	}
//
// 	if !data.ExpiredDate.IsZero() {
// 		_expiredDate, err := dtf.ParseAndFormatDate(data.ExpiredDate)
// 		if err != nil {
// 			return err
// 		}
// 		_user.ExpiredDate = null.StringFrom(_expiredDate)
// 	}
//
// 	if err := _user.GeneratePassword(data.Password, u.Config.PasswordSecret); err != nil {
// 		return err
// 	}
//
// 	if err := u.UserRepository.Create(ctx, _user); err != nil {
// 		return err
// 	}
//
// 	return nil
// }
//
// func (u *User) Get(ctx context.Context, code string) (*master.User, error) {
// 	data, err := u.UserRepository.GetByID(ctx, code)
// 	if err != nil {
// 		return nil, user.ErrDataNotFound
// 	}
// 	return data, nil
// }
//
// func (u *User) Update(ctx context.Context, data model.UpdateUserRequest) error {
// 	_user, err := u.UserRepository.GetByID(ctx, data.Code)
// 	if err != nil {
// 		return err
// 	}
//
// 	if data.ActiveIndicator != "" {
// 		_user.ActiveIndicator = data.ActiveIndicator
// 	}
//
// 	if data.Name != "" {
// 		_user.Name = data.Name
// 	}
//
// 	if data.ProfileName != "" {
// 		_user.ProfileName = data.ProfileName
// 	}
//
// 	if data.Gender != "" {
// 		_user.Gender = null.StringFrom(data.Gender)
// 	}
//
// 	if data.GroupCode != "" {
// 		_user.GroupCode = null.StringFrom(data.GroupCode)
// 	}
//
// 	if !data.BirthDate.IsZero() {
// 		_birthDate, err := dtf.ParseAndFormatDate(data.ExpiredDate)
// 		if err != nil {
// 			return err
// 		}
// 		_user.BirthDate = null.StringFrom(_birthDate)
// 	}
//
// 	if data.PhoneNumber != "" {
// 		_user.PhoneNumber = null.StringFrom(data.PhoneNumber)
// 	}
//
// 	if !data.ExpiredDate.IsZero() {
// 		_expiredDate, err := dtf.ParseAndFormatDate(data.ExpiredDate)
// 		if err != nil {
// 			return err
// 		}
// 		_user.ExpiredDate = null.StringFrom(_expiredDate)
// 	}
//
// 	_user.UpdatedBy = identity.FromStringOrNil(data.UpdatedBy)
//
// 	if data.PreferredLanguage != "" {
// 		_user.PreferredLanguage = data.PreferredLanguage
// 	}
//
// 	if err := u.UserRepository.Update(ctx, _user); err != nil {
// 		return err
// 	}
//
// 	// _, _ = u.Cache.Delete(ctx, cache.KeyUserTenantByTenantCode(_user.TenantDefault.String()))
//
// 	return nil
// }

func (u *User) List(ctx context.Context, limit, offset uint64, search string) ([]*master.User, uint64, error) {
	filter := make(map[string]interface{})
	users, err := u.UserRepository.GetAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	total, err := u.UserRepository.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (u *User) RemoveUserGroup(ctx context.Context, userCode, updatedBy string) error {
	return nil
}
