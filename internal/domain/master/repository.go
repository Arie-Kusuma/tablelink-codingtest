package master

import "context"

//go:generate mockgen -destination=mocks/repository.go -package=mocks -source=repository.go
type Repository[T any] interface {
	Create(ctx context.Context, item *T) error
	GetByID(ctx context.Context, code string) (*T, error)
	Update(ctx context.Context, item *T) error
	GetAll(ctx context.Context, filter map[string]interface{}) ([]*T, error)
	Count(ctx context.Context, filter map[string]interface{}) (uint64, error)
	// GetLastCode(ctx context.Context) (string, error)
}
