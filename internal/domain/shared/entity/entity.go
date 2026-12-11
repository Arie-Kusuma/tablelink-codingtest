// Package entity represents a shared kernel for domain model
package entity

import (
	"tablelink/internal/domain/shared/identity"
	"time"
)

// Entity represents domain Entity
type Entity struct {
	CreatedBy identity.ID `db:"created_by,not null"`
	CreatedAt time.Time   `db:"created_at,not null"`
	UpdatedBy identity.ID `db:"updated_by"`
	UpdatedAt time.Time   `db:"updated_at"`
}
