package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sqlc "github.com/NastaranMotamed/auth-service/internal/database/sqlc"
	"github.com/NastaranMotamed/auth-service/internal/dto"

	"github.com/NastaranMotamed/auth-service/internal/token"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	GetUserByEmail(context.Context, string) (sqlc.User, error)
	GetUserByID(context.Context, int64) (sqlc.User, error)
	CreateUser(context.Context, sqlc.CreateUserParams) (sqlc.User, error)
}

type AuthService struct {
	repo        UserRepository
	tokenMaker  *token.JWTMaker
	tokenExpiry time.Duration
}

func NewAuthService(
	repo UserRepository,
	tokenMaker *token.JWTMaker,
	tokenExpiry time.Duration,
) *AuthService {
	return &AuthService{
		repo:        repo,
		tokenMaker:  tokenMaker,
		tokenExpiry: tokenExpiry,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) error {
	_, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err == nil {
		return errors.New("user already exists")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check existing user: %w", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	role := "user" // Public registration never grants administrative privileges.

	_, err = s.repo.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         role,
	})
	if err != nil {
		return fmt.Errorf("repo create user: %w", err)
	}

	return nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (string, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.New("invalid credentials")
		}
		return "", fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	tokenString, err := s.tokenMaker.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return "", fmt.Errorf("create token: %w", err)
	}

	return tokenString, nil
}

func (s *AuthService) Me(ctx context.Context, userID int64) (*dto.MeResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &dto.MeResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	}, nil
}
