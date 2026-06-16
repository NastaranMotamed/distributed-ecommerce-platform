package grpcserver
package grpcserver

import (
    "context"
    "database/sql"
    "fmt"
    "net"
    "log"

    "github.com/NastaranMotamed/distributed-ecommerce-platform/proto"
    "github.com/NastaranMotamed/auth-service/internal/repository"
    "github.com/NastaranMotamed/auth-service/internal/config"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type Server struct {
    proto.UnimplementedAuthServiceServer
    repo *repository.UserRepository
}

func NewServer(repo *repository.UserRepository) *Server {
    return &Server{repo: repo}
}

func (s *Server) ValidateUser(ctx context.Context, req *proto.ValidateUserRequest) (*proto.ValidateUserResponse, error) {
    user, err := s.repo.GetUserByID(ctx, req.GetUserId())
    if err != nil {
        if err == sql.ErrNoRows {
            return &proto.ValidateUserResponse{IsValid: false}, nil
        }
        return nil, status.Errorf(codes.Internal, "failed to validate user: %v", err)
    }

    return &proto.ValidateUserResponse{
        UserId:  user.ID,
        Email:   user.Email,
        Role:    user.Role,
        IsValid: true,
    }, nil
}

func StartGRPCServer(cfg config.Config, repo *repository.UserRepository, logger *log.Logger) error {
    lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
    if err != nil {
        return fmt.Errorf("failed to listen on gRPC port %s: %w", cfg.GRPCPort, err)
    }

    grpcServer := grpc.NewServer()
    proto.RegisterAuthServiceServer(grpcServer, NewServer(repo))

    logger.Printf("auth-service gRPC server listening on %s", cfg.GRPCPort)
    return grpcServer.Serve(lis)
}
