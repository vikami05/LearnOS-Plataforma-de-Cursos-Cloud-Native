package postgres

import (
	"context"
	"fmt"

	"auth-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, user models.User) (models.User, error) {
	query := `
INSERT INTO users (email, password_hash, role, first_name, last_name, is_active)
VALUES ($1, $2, $3, $4, $5, COALESCE($6, true))
RETURNING id::text, email, password_hash, role, first_name, last_name, is_active, created_at, updated_at`

	var created models.User
	err := r.pool.QueryRow(ctx, query, user.Email, user.PasswordHash, user.Role, user.FirstName, user.LastName, user.IsActive).Scan(
		&created.ID,
		&created.Email,
		&created.PasswordHash,
		&created.Role,
		&created.FirstName,
		&created.LastName,
		&created.IsActive,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return models.User{}, fmt.Errorf("create user: %w", err)
	}

	return created, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (models.User, error) {
	query := `
SELECT id::text, email, password_hash, role, first_name, last_name, is_active, created_at, updated_at
FROM users
WHERE email = $1`

	var user models.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.FirstName,
		&user.LastName,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.User{}, pgx.ErrNoRows
		}
		return models.User{}, fmt.Errorf("find user by email: %w", err)
	}

	return user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (models.User, error) {
	query := `
SELECT id::text, email, password_hash, role, first_name, last_name, is_active, created_at, updated_at
FROM users
WHERE id = $1`

	var user models.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.FirstName,
		&user.LastName,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.User{}, pgx.ErrNoRows
		}
		return models.User{}, fmt.Errorf("find user by id: %w", err)
	}

	return user, nil
}

type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}
