package service

import (
	"context"
	"errors"
	"testing"
	"time"

	domainuser "photo-community-backend/internal/domain/user"
	"photo-community-backend/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserStore struct {
	account       *domainuser.Account
	createErr     error
	findByNameErr error
	findByIDErr   error
	createdHash   string
}

func (f *fakeUserStore) Create(_ context.Context, username, passwordHash string) (*domainuser.Account, error) {
	f.createdHash = passwordHash
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &domainuser.Account{ID: 9007199254740993, Username: username, Status: domainuser.StatusActive, PointsBalance: domainuser.InitialPointsBalance}, nil
}

func (f *fakeUserStore) FindByUsername(context.Context, string) (*domainuser.Account, error) {
	return f.account, f.findByNameErr
}

func (f *fakeUserStore) FindByID(context.Context, int64) (*domainuser.Account, error) {
	return f.account, f.findByIDErr
}

func TestRegisterHashesPasswordAndSetsDefaults(t *testing.T) {
	store := &fakeUserStore{}
	auth, err := NewAuthService(store, "test-secret")
	if err != nil {
		t.Fatal(err)
	}

	account, err := auth.Register(context.Background(), "creator", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if account.PointsBalance != domainuser.InitialPointsBalance || account.Status != domainuser.StatusActive {
		t.Fatalf("unexpected defaults: %+v", account)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(store.createdHash), []byte("password123")); err != nil {
		t.Fatalf("password was not hashed correctly: %v", err)
	}
}

func TestRegisterMapsDuplicateUsername(t *testing.T) {
	auth, _ := NewAuthService(&fakeUserStore{createErr: repository.ErrUserExists}, "test-secret")
	_, err := auth.Register(context.Background(), "creator", "password123")
	if !errors.Is(err, ErrUsernameExists) {
		t.Fatalf("expected ErrUsernameExists, got %v", err)
	}
}

func TestLoginReturnsJWTClaims(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	store := &fakeUserStore{account: &domainuser.Account{
		ID:           42,
		Username:     "creator",
		PasswordHash: string(hash),
		Status:       domainuser.StatusActive,
	}}
	auth, _ := NewAuthService(store, "test-secret")
	fixedNow := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	auth.now = func() time.Time { return fixedNow }

	result, err := auth.Login(context.Background(), "creator", "password123")
	if err != nil {
		t.Fatal(err)
	}
	claims := &domainuser.Claims{}
	token, err := jwt.ParseWithClaims(result.Token, claims, func(*jwt.Token) (any, error) {
		return []byte("test-secret"), nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("parse token: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "creator" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if claims.ExpiresAt == nil || !claims.ExpiresAt.Time.Equal(fixedNow.Add(tokenLifetime)) {
		t.Fatalf("unexpected expiry: %v", claims.ExpiresAt)
	}
}

func TestLoginRejectsMissingInvalidAndDisabledUsers(t *testing.T) {
	tests := []struct {
		name     string
		store    *fakeUserStore
		password string
		want     error
	}{
		{name: "missing", store: &fakeUserStore{findByNameErr: repository.ErrUserNotFound}, password: "password123", want: ErrInvalidCredentials},
		{name: "invalid password", store: &fakeUserStore{account: &domainuser.Account{PasswordHash: "$2a$04$bad", Status: 1}}, password: "wrong", want: ErrInvalidCredentials},
		{name: "disabled", store: storeWithPassword(t, 0), password: "password123", want: ErrUserDisabled},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			auth, _ := NewAuthService(test.store, "test-secret")
			_, err := auth.Login(context.Background(), "creator", test.password)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
		})
	}
}

func storeWithPassword(t *testing.T, status int) *fakeUserStore {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return &fakeUserStore{account: &domainuser.Account{PasswordHash: string(hash), Status: status}}
}
