package user

import (
	"tablelink/internal/domain/master"
)

//go:generate mockgen -destination=mocks/repository.go -package=mocks -source=repository.go
type Repository interface {
	master.Repository[master.User]
}
