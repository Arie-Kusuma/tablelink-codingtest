package sqlx

import (
	"context"
	"database/sql"
	"errors"
	"tablelink/internal/adapter/repository"
	"tablelink/internal/adapter/repository/sqlx/querier"
	master "tablelink/internal/domain/master"

	"github.com/runsystemid/golog"
)

type UserRepository struct {
	DB      repository.Sqlx     `inject:"database"`
	Querier querier.UserQuerier `inject:"userQuerier"`
}

func (r *UserRepository) Create(ctx context.Context, user *master.User) error {

	tx := r.DB.GetDB().MustBegin()
	query, args, err := r.Querier.Create(user)
	if err != nil {
		golog.Error(ctx, "error query user Create", err)
		return NewErrQuery(err)
	}

	if _, err = tx.ExecContext(ctx, query, args...); err != nil {
		golog.Error(ctx, "error user Create", err)
		if r.DB.IsErrorDuplicate(err) {
			tx.Rollback()
			return master.ErrDuplicateData
		}

		tx.Rollback()
		return NewErrDatabase(master.ErrCreateData)
	}

	tx.Commit()
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, code string) (*master.User, error) {
	query, args, err := r.Querier.GetByID(code)
	if err != nil {
		golog.Error(ctx, "error query user GetByID", err)
		return nil, NewErrQuery(master.ErrGetData)
	}

	var res master.User
	if err := r.DB.QueryRowxContext(ctx, query, args...).StructScan(&res); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, master.ErrDataNotFound
		}
		golog.Error(ctx, "error user GetByID", err)
		return nil, NewErrDatabase(master.ErrGetData)
	}

	return &res, nil
}

func (r *UserRepository) Update(ctx context.Context, user *master.User) error {
	query, args, err := r.Querier.Update(user)
	if err != nil {
		golog.Error(ctx, "error query user Update", err)
		return NewErrQuery(master.ErrUpdateData)
	}

	if _, err = r.DB.ExecContext(ctx, query, args...); err != nil {
		golog.Error(ctx, "error user Update", err)
		return NewErrDatabase(master.ErrUpdateData)
	}

	return nil
}

func (r *UserRepository) GetAll(ctx context.Context, filter map[string]interface{}) ([]*master.User, error) {
	query, args, err := r.Querier.GetAll(filter)
	if err != nil {
		golog.Error(ctx, "error query user GetAll", err)
		return nil, NewErrQuery(master.ErrGetData)
	}

	var res []*master.User
	if err := r.DB.SelectContext(ctx, &res, query, args...); err != nil {
		golog.Error(ctx, "error user GetAll", err)
		return nil, NewErrDatabase(master.ErrGetData)
	}

	return res, nil
}

func (r *UserRepository) Count(ctx context.Context, filter map[string]interface{}) (uint64, error) {
	query, args, err := r.Querier.Count(filter)
	if err != nil {
		golog.Error(ctx, "error query user Count", err)
		return 0, NewErrQuery(master.ErrGetData)
	}

	var res uint64
	if err := r.DB.QueryRowxContext(ctx, query, args...).Scan(&res); err != nil {
		golog.Error(ctx, "error user Count", err)
		return 0, NewErrDatabase(master.ErrGetData)
	}

	return res, nil
}
