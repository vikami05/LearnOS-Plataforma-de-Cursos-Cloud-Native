package repositories

import (
	"context"

	"auth-service/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, user models.User) (models.User, error)
	FindByEmail(ctx context.Context, email string) (models.User, error)
	FindByID(ctx context.Context, id string) (models.User, error)
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token models.RefreshToken) (models.RefreshToken, error)
	FindByHash(ctx context.Context, tokenHash string) (models.RefreshToken, error)
	Revoke(ctx context.Context, id string) error
}
