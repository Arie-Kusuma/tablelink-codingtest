package auditlog

import "context"


//go:generate mockgen -destination=mocks/repository.go -package=mocks -source=repository.go
type Repository interface {
	Create(ctx context.Context, log *AuditLog)
	List(ctx context.Context, filter map[string]interface{}) ([]*AuditLog, error)
	Count(ctx context.Context, filter map[string]interface{}) (uint64, error)
}
