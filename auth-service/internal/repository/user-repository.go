package repository

import (
	"context"
	"database/sql"
	"fmt"

	sqlc "github.com/NastaranMotamed/auth-service/internal/database/sqlc"
)

type UserRepository struct {
	q *sqlc.Queries
}

func NewUserRepository(sqlDB *sql.DB) *UserRepository {
	return &UserRepository{
		q: sqlc.New(sqlDB),
	}
}

func (r *UserRepository) CreateUser(
	ctx context.Context,
	arg sqlc.CreateUserParams,
) (sqlc.User, error) {

	user, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (sqlc.User, error) {

	user, err := r.q.GetUserByEmail(ctx, email)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) GetUserByID(
	ctx context.Context,
	id int64,
) (sqlc.User, error) {

	user, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}
