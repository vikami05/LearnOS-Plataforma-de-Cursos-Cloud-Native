package postgres

import (
	"context"
	"fmt"

	"auth-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, token models.RefreshToken) (models.RefreshToken, error) {
	query := `
INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id::text, user_id::text, token_hash, expires_at, revoked_at, created_at`

	var created models.RefreshToken
	err := r.pool.QueryRow(ctx, query, token.UserID, token.TokenHash, token.ExpiresAt).Scan(
		&created.ID,
		&created.UserID,
		&created.TokenHash,
		&created.ExpiresAt,
		&created.RevokedAt,
		&created.CreatedAt,
	)
	if err != nil {
		return models.RefreshToken{}, fmt.Errorf("create refresh token: %w", err)
	}

	return created, nil
}

func (r *RefreshTokenRepository) FindByHash(ctx context.Context, tokenHash string) (models.RefreshToken, error) {
	query := `
SELECT id::text, user_id::text, token_hash, expires_at, revoked_at, created_at
FROM refresh_tokens
WHERE token_hash = $1`

	var token models.RefreshToken
	err := r.pool.QueryRow(ctx, query, tokenHash).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.RevokedAt,
		&token.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.RefreshToken{}, pgx.ErrNoRows
		}
		return models.RefreshToken{}, fmt.Errorf("find refresh token by hash: %w", err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, id string) error {
	query := `
UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE id = $1 AND revoked_at IS NULL`
	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}
