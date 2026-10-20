package grpcserver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	sqlc "github.com/NastaranMotamed/auth-service/internal/database/sqlc"
	"github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

type userRepo struct{ err error }

func (r userRepo) GetUserByID(context.Context, int64) (sqlc.User, error) {
	return sqlc.User{ID: 7, Role: "user"}, r.err
}
func TestValidateUser(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		valid bool
		code  codes.Code
	}{{"valid", nil, true, codes.OK}, {"absent", sql.ErrNoRows, false, codes.OK}, {"wrapped absent", fmt.Errorf("lookup: %w", sql.ErrNoRows), false, codes.OK}, {"timeout", fmt.Errorf("wrapped: %w", context.DeadlineExceeded), false, codes.DeadlineExceeded}, {"canceled", context.Canceled, false, codes.Canceled}, {"dependency", errors.New("private database detail"), false, codes.Internal}} {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := NewServer(userRepo{tc.err}).ValidateUser(context.Background(), &proto.ValidateUserRequest{UserId: 7})
			if status.Code(err) != tc.code {
				t.Fatalf("code: %v", err)
			}
			if err == nil && (resp.IsValid != tc.valid || (tc.valid && resp.UserId != 7)) {
				t.Fatal(resp)
			}
			if status.Code(err) == codes.Internal && status.Convert(err).Message() != "failed to validate user" {
				t.Fatal("internal detail leaked")
			}
		})
	}
}
