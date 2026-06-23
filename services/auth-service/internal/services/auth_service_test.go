package services

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"auth-service/internal/models"
	"auth-service/internal/security"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type memoryUserRepository struct {
	mu      sync.Mutex
	byEmail map[string]models.User
	byID    map[string]models.User
	nextID  int
}

func newMemoryUserRepository() *memoryUserRepository {
	return &memoryUserRepository{
		byEmail: make(map[string]models.User),
		byID:    make(map[string]models.User),
	}
}

func (r *memoryUserRepository) Create(_ context.Context, user models.User) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	now := time.Now().UTC()
	created := user
	created.ID = fmt.Sprintf("user-%d", r.nextID)
	created.CreatedAt = now
	created.UpdatedAt = now

	r.byEmail[created.Email] = created
	r.byID[created.ID] = created
	return created, nil
}

func (r *memoryUserRepository) FindByEmail(_ context.Context, email string) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.byEmail[email]
	if !ok {
		return models.User{}, pgx.ErrNoRows
	}
	return user, nil
}

func (r *memoryUserRepository) FindByID(_ context.Context, id string) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.byID[id]
	if !ok {
		return models.User{}, pgx.ErrNoRows
	}
	return user, nil
}

type memoryRefreshTokenRepository struct {
	mu     sync.Mutex
	byHash map[string]models.RefreshToken
	byID   map[string]string
	nextID int
}

func newMemoryRefreshTokenRepository() *memoryRefreshTokenRepository {
	return &memoryRefreshTokenRepository{
		byHash: make(map[string]models.RefreshToken),
		byID:   make(map[string]string),
	}
}

func (r *memoryRefreshTokenRepository) Create(_ context.Context, token models.RefreshToken) (models.RefreshToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	now := time.Now().UTC()
	created := token
	created.ID = fmt.Sprintf("refresh-%d", r.nextID)
	created.CreatedAt = now
	r.byHash[created.TokenHash] = created
	r.byID[created.ID] = created.TokenHash
	return created, nil
}

func (r *memoryRefreshTokenRepository) FindByHash(_ context.Context, tokenHash string) (models.RefreshToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	token, ok := r.byHash[tokenHash]
	if !ok {
		return models.RefreshToken{}, pgx.ErrNoRows
	}
	return token, nil
}

func (r *memoryRefreshTokenRepository) Revoke(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tokenHash, ok := r.byID[id]
	if !ok {
		return nil
	}
	token := r.byHash[tokenHash]
	token.RevokedAt = models.NullTime{Time: time.Now().UTC(), Valid: true}
	r.byHash[tokenHash] = token
	return nil
}

func TestAuthServiceRegisterLoginRefreshFlow(t *testing.T) {
	t.Parallel()

	service := newTestAuthService()
	ctx := context.Background()

	registered, err := service.Register(ctx, models.RegisterRequest{
		Email:    "User@Example.com",
		Password: "password123",
		Role:     "instructor",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if registered.User.Email != "user@example.com" {
		t.Fatalf("Register() email = %q, want %q", registered.User.Email, "user@example.com")
	}
	if registered.User.Role != "instructor" {
		t.Fatalf("Register() role = %q, want %q", registered.User.Role, "instructor")
	}
	if registered.AccessToken == "" || registered.RefreshToken == "" {
		t.Fatal("Register() returned empty tokens")
	}

	login, err := service.Login(ctx, models.LoginRequest{
		Email:    "user@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if login.User.ID != registered.User.ID {
		t.Fatalf("Login() user ID = %q, want %q", login.User.ID, registered.User.ID)
	}
	if login.RefreshToken == "" || login.RefreshToken == registered.RefreshToken {
		t.Fatal("Login() returned invalid refresh token")
	}

	refreshed, err := service.Refresh(ctx, models.RefreshRequest{RefreshToken: login.RefreshToken})
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if refreshed.User.ID != registered.User.ID {
		t.Fatalf("Refresh() user ID = %q, want %q", refreshed.User.ID, registered.User.ID)
	}
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("Refresh() did not rotate token")
	}

	oldHash := security.HashToken(login.RefreshToken)
	oldToken, err := service.refreshTokens.FindByHash(ctx, oldHash)
	if err != nil {
		t.Fatalf("FindByHash() error = %v", err)
	}
	if !oldToken.RevokedAt.Valid {
		t.Fatal("Refresh() did not revoke old refresh token")
	}
}

func TestAuthServiceRegisterRejectsDuplicateEmail(t *testing.T) {
	t.Parallel()

	service := newTestAuthService()
	ctx := context.Background()

	_, err := service.Register(ctx, models.RegisterRequest{
		Email:    "user@example.com",
		Password: "password123",
		Role:     "student",
	})
	if err != nil {
		t.Fatalf("first Register() error = %v", err)
	}

	_, err = service.Register(ctx, models.RegisterRequest{
		Email:    "USER@example.com",
		Password: "password123",
		Role:     "student",
	})
	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("duplicate Register() error = %v, want ErrEmailAlreadyExists", err)
	}
}

func TestAuthServiceLoginRejectsBadCredentials(t *testing.T) {
	t.Parallel()

	service := newTestAuthService()
	ctx := context.Background()

	_, err := service.Register(ctx, models.RegisterRequest{
		Email:    "user@example.com",
		Password: "password123",
		Role:     "student",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	_, err = service.Login(ctx, models.LoginRequest{
		Email:    "user@example.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestAuthServiceRefreshRejectsInvalidToken(t *testing.T) {
	t.Parallel()

	service := newTestAuthService()
	ctx := context.Background()

	_, err := service.Refresh(ctx, models.RefreshRequest{RefreshToken: "invalid-token"})
	if !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Fatalf("Refresh() error = %v, want ErrRefreshTokenInvalid", err)
	}
}

func newTestAuthService() *authService {
	users := newMemoryUserRepository()
	refreshTokens := newMemoryRefreshTokenRepository()
	tokens := security.NewJWTManager("01234567890123456789012345678901", 15*time.Minute, 720*time.Hour)
	passwords := security.NewPasswordManager(bcrypt.DefaultCost)

	return &authService{
		users:         users,
		refreshTokens: refreshTokens,
		tokens:        tokens,
		passwords:     passwords,
		logger:        nil,
	}
}
