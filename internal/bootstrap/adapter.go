package bootstrap

import (
	"tablelink/internal/adapter/repository"

	"tablelink/internal/adapter/repository/cache"
	"tablelink/internal/adapter/repository/sqlx"
	"tablelink/internal/adapter/repository/sqlx/querier"
	"tablelink/internal/adapter/rest"

	sq "github.com/Masterminds/squirrel"
)

func RegisterRest() {
	appContainer.RegisterService("fiber", new(rest.Fiber))
}

func RegisterRepository(withMigrateDB bool) {
	appContainer.RegisterService("database", new(repository.SqlxDB))
	appContainer.RegisterService("sqlBuilder", sq.StatementBuilder.PlaceholderFormat(sq.Dollar))
	if withMigrateDB {
		appContainer.RegisterService("migration", new(repository.DatabaseMigration))
	}
	appContainer.RegisterService("cache", new(repository.Redis))
	appContainer.RegisterService("userQuerier", new(querier.User))
	appContainer.RegisterService("userRepository", new(sqlx.UserRepository))

	// Cache
	appContainer.RegisterService("authRepository", new(cache.AuthRepository))

}

func RegisterMigrationOnly() {
	appContainer.RegisterService("database", new(repository.SqlxDB))
	appContainer.RegisterService("migration", new(repository.DatabaseMigration))
}
