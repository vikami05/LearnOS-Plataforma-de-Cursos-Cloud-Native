package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"auth-service/internal/models"
	"auth-service/internal/repositories"
	"auth-service/internal/security"

	"github.com/jackc/pgx/v5"
)

type AuthService interface {
	Register(ctx context.Context, req models.RegisterRequest) (models.AuthResponse, error)
	Login(ctx context.Context, req models.LoginRequest) (models.AuthResponse, error)
	Refresh(ctx context.Context, req models.RefreshRequest) (models.AuthResponse, error)
	GetUserByID(ctx context.Context, id string) (models.UserSummary, error)
}

type authService struct {
	users         repositories.UserRepository
	refreshTokens repositories.RefreshTokenRepository
	tokens        *security.JWTManager
	passwords     *security.PasswordManager
	logger        *slog.Logger
}

func NewAuthService(users repositories.UserRepository, refreshTokens repositories.RefreshTokenRepository, tokens *security.JWTManager, passwords *security.PasswordManager, logger *slog.Logger) AuthService {
	return &authService{users: users, refreshTokens: refreshTokens, tokens: tokens, passwords: passwords, logger: logger}
}

func (s *authService) Register(ctx context.Context, req models.RegisterRequest) (models.AuthResponse, error) {
	if err := validateAuthInput(req.Email, req.Password); err != nil {
		return models.AuthResponse{}, err
	}

	email := normalizeEmail(req.Email)
	if _, err := s.users.FindByEmail(ctx, email); err == nil {
		return models.AuthResponse{}, ErrEmailAlreadyExists
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return models.AuthResponse{}, fmt.Errorf("check existing user: %w", err)
	}

	hash, err := s.passwords.Hash(req.Password)
	if err != nil {
		return models.AuthResponse{}, fmt.Errorf("hash password: %w", err)
	}

	role := normalizeRole(req.Role)
	if role == "" {
		role = "student"
	}
	if !isAllowedRole(role) {
		return models.AuthResponse{}, ErrInvalidInput
	}

	user, err := s.users.Create(ctx, models.User{
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		IsActive:     true,
	})
	if err != nil {
		return models.AuthResponse{}, fmt.Errorf("create user: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("auth_register", "user_id", user.ID, "email", user.Email)
	}

	return s.issueTokens(ctx, user)
}

func (s *authService) Login(ctx context.Context, req models.LoginRequest) (models.AuthResponse, error) {
	if err := validateAuthInput(req.Email, req.Password); err != nil {
		return models.AuthResponse{}, err
	}

	email := normalizeEmail(req.Email)
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.AuthResponse{}, ErrInvalidCredentials
		}
		return models.AuthResponse{}, fmt.Errorf("find user by email: %w", err)
	}

	if !user.IsActive {
		return models.AuthResponse{}, ErrUserInactive
	}
	if err := s.passwords.Compare(user.PasswordHash, req.Password); err != nil {
		return models.AuthResponse{}, ErrInvalidCredentials
	}
	if s.logger != nil {
		s.logger.Info("auth_login", "user_id", user.ID, "email", user.Email)
	}

	return s.issueTokens(ctx, user)
}

func (s *authService) Refresh(ctx context.Context, req models.RefreshRequest) (models.AuthResponse, error) {
	if strings.TrimSpace(req.RefreshToken) == "" {
		return models.AuthResponse{}, ErrInvalidInput
	}

	tokenHash := security.HashToken(req.RefreshToken)
	refreshToken, err := s.refreshTokens.FindByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.AuthResponse{}, ErrRefreshTokenInvalid
		}
		return models.AuthResponse{}, fmt.Errorf("find refresh token: %w", err)
	}

	now := time.Now().UTC()
	if refreshToken.RevokedAt.Valid {
		return models.AuthResponse{}, ErrRefreshTokenRevoked
	}
	if now.After(refreshToken.ExpiresAt) {
		return models.AuthResponse{}, ErrRefreshTokenExpired
	}

	user, err := s.users.FindByID(ctx, refreshToken.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.AuthResponse{}, ErrInvalidCredentials
		}
		return models.AuthResponse{}, fmt.Errorf("find user by id: %w", err)
	}
	if !user.IsActive {
		return models.AuthResponse{}, ErrUserInactive
	}

	if err := s.refreshTokens.Revoke(ctx, refreshToken.ID); err != nil {
		return models.AuthResponse{}, fmt.Errorf("revoke refresh token: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("auth_refresh", "user_id", user.ID, "token_id", refreshToken.ID)
	}

	return s.issueTokens(ctx, user)
}

func (s *authService) GetUserByID(ctx context.Context, id string) (models.UserSummary, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.UserSummary{}, ErrInvalidCredentials
		}
		return models.UserSummary{}, fmt.Errorf("find user by id: %w", err)
	}
	return models.UserSummary{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}, nil
}

func (s *authService) issueTokens(ctx context.Context, user models.User) (models.AuthResponse, error) {
	accessToken, accessExpiresAt, err := s.tokens.GenerateAccessToken(user)
	if err != nil {
		return models.AuthResponse{}, fmt.Errorf("%w: %v", ErrTokenGeneration, err)
	}

	refreshPlain, refreshHash, refreshExpiresAt, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return models.AuthResponse{}, fmt.Errorf("%w: %v", ErrTokenGeneration, err)
	}

	if _, err := s.refreshTokens.Create(ctx, models.RefreshToken{
		UserID:    user.ID,
		TokenHash: refreshHash,
		ExpiresAt: refreshExpiresAt,
	}); err != nil {
		return models.AuthResponse{}, fmt.Errorf("store refresh token: %w", err)
	}
	if s.logger != nil {
		s.logger.Info("auth_tokens_issued", "user_id", user.ID, "role", user.Role)
	}

	return models.AuthResponse{
		User: models.UserSummary{
			ID:        user.ID,
			Email:     user.Email,
			Role:      user.Role,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		},
		AccessToken:      accessToken,
		RefreshToken:     refreshPlain,
		TokenType:        "Bearer",
		ExpiresInSeconds: int64(s.tokens.AccessTokenTTL().Seconds()),
		RefreshInSeconds: int64(s.tokens.RefreshTokenTTL().Seconds()),
		IssuedAt:         time.Now().UTC(),
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func validateAuthInput(email, password string) error {
	if strings.TrimSpace(email) == "" || strings.TrimSpace(password) == "" {
		return ErrInvalidInput
	}
	if len(password) < 8 {
		return ErrInvalidInput
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeRole(role string) string {
	return strings.ToLower(strings.TrimSpace(role))
}

func isAllowedRole(role string) bool {
	switch role {
	case "student", "instructor":
		return true
	default:
		return false
	}
}
