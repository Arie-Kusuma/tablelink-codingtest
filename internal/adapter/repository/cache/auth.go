package cache

import (
	"context"
	"tablelink/config"
	"tablelink/internal/adapter/repository"
)

type AuthRepository struct {
	Cache repository.RedisCache `inject:"cache"`
	Conf  *config.Config        `inject:"config"`
}

func (r *AuthRepository) UpdateAccessToken(ctx context.Context, userCode, accessToken string) error {
	return r.Cache.Put(ctx, userCode, accessToken, r.Conf.JWT.AccessTokenExpire)
}
