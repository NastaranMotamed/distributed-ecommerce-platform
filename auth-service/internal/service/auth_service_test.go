package service

import (
	"context"
	"database/sql"
	"fmt"
	sqlc "github.com/NastaranMotamed/auth-service/internal/database/sqlc"
	"github.com/NastaranMotamed/auth-service/internal/dto"
	"golang.org/x/crypto/bcrypt"
	"testing"
	"time"
)

type registrationRepo struct{ created sqlc.CreateUserParams }

func (r *registrationRepo) GetUserByEmail(context.Context, string) (sqlc.User, error) {
	return sqlc.User{}, fmt.Errorf("wrapped: %w", sql.ErrNoRows)
}
func (r *registrationRepo) GetUserByID(context.Context, int64) (sqlc.User, error) {
	return sqlc.User{}, sql.ErrNoRows
}
func (r *registrationRepo) CreateUser(_ context.Context, p sqlc.CreateUserParams) (sqlc.User, error) {
	r.created = p
	return sqlc.User{}, nil
}
func TestPublicRegistrationIgnoresRole(t *testing.T) {
	for _, role := range []string{"admin", "user", "", "superadmin"} {
		t.Run(role, func(t *testing.T) {
			r := &registrationRepo{}
			s := NewAuthService(r, nil, time.Hour)
			err := s.Register(context.Background(), dto.RegisterRequest{Email: "test@example.invalid", Password: "test-password-only", Role: role})
			if err != nil {
				t.Fatal(err)
			}
			if r.created.Role != "user" {
				t.Fatal("public registration granted unsafe role")
			}
			if bcrypt.CompareHashAndPassword([]byte(r.created.PasswordHash), []byte("test-password-only")) != nil {
				t.Fatal("password not hashed")
			}
		})
	}
}
