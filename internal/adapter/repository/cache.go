package repository

// package cache

import (
	"context"
	"tablelink/config"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/storage/redis"
	"github.com/runsystemid/gocache"
)

//go:generate mockgen -source=$GOFILE -destination=mocks/cache.go -package=mocks
type RedisCache interface {
	Exists(ctx context.Context, key string) (bool, error)
	Increment(ctx context.Context, key string, value int64) (int64, error)
	Decrement(ctx context.Context, key string, value int64) (int64, error)
	Delete(ctx context.Context, key ...string) (int64, error)
	Get(ctx context.Context, key string, value interface{}) error
	Put(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Ping(ctx context.Context) error
	GetFiberStorage() fiber.Storage
}

type Redis struct {
	Conf         *config.Config `inject:"config"`
	Client       *gocache.Redis
	FiberStorage fiber.Storage
}

func (r *Redis) Startup() error {
	RedisConfig := gocache.RedisConfig{
		Mode:     r.Conf.Redis.Mode,
		Address:  r.Conf.Redis.Address,
		Port:     r.Conf.Redis.Port,
		Password: r.Conf.Redis.Password,
	}

	r.Client = gocache.New(RedisConfig)

	r.FiberStorage = redis.New(redis.Config{
		Host:     r.Conf.Redis.Address,
		Password: r.Conf.Redis.Password,
		Port:     r.Conf.Redis.Port,
	})

	return r.Ping(context.Background())

}

func (r *Redis) Shutdown() error {
	return r.Client.Close()
}

func (r *Redis) Exists(ctx context.Context, key string) (bool, error) {
	return r.Client.Exists(ctx, key)
}

func (r *Redis) Increment(ctx context.Context, key string, value int64) (int64, error) {
	return r.Client.Increment(ctx, key, value)
}

func (r *Redis) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return r.Client.Decrement(ctx, key, value)
}

func (r *Redis) Delete(ctx context.Context, key ...string) (int64, error) {
	return r.Client.Delete(ctx, key...)
}

func (r *Redis) Get(ctx context.Context, key string, value interface{}) error {
	return r.Client.Get(ctx, key, value)
}

func (r *Redis) Put(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return r.Client.Put(ctx, key, value, expiration)
}

func (r *Redis) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return r.Client.Client.SetNX(ctx, key, value, expiration).Result()
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.Client.Client.Ping(ctx).Err()
}

func (r *Redis) GetFiberStorage() fiber.Storage {
	return r.FiberStorage
}
