package grpcserver

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	sqlc "github.com/NastaranMotamed/auth-service/internal/database/sqlc"
	"log"
	"net"

	"github.com/NastaranMotamed/auth-service/internal/config"

	"github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	proto.UnimplementedAuthServiceServer
	repo interface {
		GetUserByID(context.Context, int64) (sqlc.User, error)
	}
}

func NewServer(repo interface {
	GetUserByID(context.Context, int64) (sqlc.User, error)
}) *Server {
	return &Server{repo: repo}
}

func (s *Server) ValidateUser(ctx context.Context, req *proto.ValidateUserRequest) (*proto.ValidateUserResponse, error) {
	if req.GetUserId() <= 0 {
		return &proto.ValidateUserResponse{IsValid: false}, nil
	}
	user, err := s.repo.GetUserByID(ctx, req.GetUserId())
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, status.Error(codes.DeadlineExceeded, "user validation timed out")
		}
		if errors.Is(err, context.Canceled) {
			return nil, status.Error(codes.Canceled, "user validation canceled")
		}
		if errors.Is(err, sql.ErrNoRows) {
			return &proto.ValidateUserResponse{IsValid: false}, nil
		}
		return nil, status.Error(codes.Internal, "failed to validate user")
	}

	return &proto.ValidateUserResponse{
		UserId:  user.ID,
		Email:   user.Email,
		Role:    user.Role,
		IsValid: true,
	}, nil
}

func StartGRPCServer(cfg config.Config, repo interface {
	GetUserByID(context.Context, int64) (sqlc.User, error)
}, logger *log.Logger) error {
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		return fmt.Errorf("failed to listen on gRPC port %s: %w", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer()
	proto.RegisterAuthServiceServer(grpcServer, NewServer(repo))

	logger.Printf("auth-service gRPC server listening on %s", cfg.GRPCPort)
	return grpcServer.Serve(lis)
}
