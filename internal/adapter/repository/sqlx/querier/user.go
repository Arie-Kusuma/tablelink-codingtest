package querier

import (
	"tablelink/internal/domain/master"

	sq "github.com/Masterminds/squirrel"
)

const (
	USER_TABLE = "tablelinktest.users"
)

type UserQuerier interface {
	Create(user *master.User) (string, []interface{}, error)
	Update(user *master.User) (string, []interface{}, error)
	GetByID(code string) (string, []interface{}, error)
	GetAll(filter map[string]interface{}) (string, []interface{}, error)
	Count(filter map[string]interface{}) (string, []interface{}, error)
}

type User struct {
	SQLBuilder sq.StatementBuilderType `inject:"sqlBuilder"`
}

func (q *User) Create(user *master.User) (string, []interface{}, error) {
	sql := q.SQLBuilder.Insert(USER_TABLE).Columns(
		"id",
		"role_id",
		"name",
		"email",
		"last_access",
	).Values()

	return sql.ToSql()
}
func (q *User) Update(user *master.User) (string, []interface{}, error) {
	sql := q.SQLBuilder.Update(USER_TABLE).
		Set("user_name", user.Name)

	return sql.ToSql()
}

func (q *User) GetByID(code string) (string, []interface{}, error) {
	sql := q.SQLBuilder.Select(
		"u.id",
		"u.role_id",
		"r.name",
		"u.name",
		"u.email",
		"u.last_access").From(USER_TABLE + " AS u").Join("tablelinktest.roles AS r ON u.role_id = r.id").
		Where(
			sq.Eq{"u.id": code},
		)

	return sql.ToSql()
}

func (q *User) GetAll(filter map[string]interface{}) (string, []interface{}, error) {
	sql := q.SQLBuilder.Select(
		"u.id",
		"u.role_id",
		"r.name",
		"u.name",
		"u.email",
		"u.last_access",
	).
		From(USER_TABLE + " AS u").Join("tablelinktest.roles AS r ON u.role_id = r.id")
	return sql.ToSql()
}

func (q *User) Count(filter map[string]interface{}) (string, []interface{}, error) {
	sql := q.SQLBuilder.Select("COUNT(*)").From(USER_TABLE)
	return sql.ToSql()
}
