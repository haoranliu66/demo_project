package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domainuser "photo-community-backend/internal/domain/user"
	"photo-community-backend/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrUsernameExists     = errors.New("username already exists")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUserDisabled       = errors.New("user is disabled")
	ErrUserNotFound       = errors.New("user not found")
)

const tokenLifetime = 24 * time.Hour

type UserStore interface {
	Create(ctx context.Context, username, passwordHash string) (*domainuser.Account, error)
	FindByUsername(ctx context.Context, username string) (*domainuser.Account, error)
	FindByID(ctx context.Context, id int64) (*domainuser.Account, error)
}

type AuthService struct {
	users     UserStore
	jwtSecret []byte
	now       func() time.Time
}

type LoginResult struct {
	Token     string              `json:"token"`
	TokenType string              `json:"token_type"`
	ExpiresIn int64               `json:"expires_in"`
	User      *domainuser.Account `json:"user"`
}

func NewAuthService(users UserStore, jwtSecret string) (*AuthService, error) {
	if users == nil {
		return nil, errors.New("user store is required")
	}
	if strings.TrimSpace(jwtSecret) == "" {
		return nil, errors.New("JWT secret is required")
	}
	return &AuthService{users: users, jwtSecret: []byte(jwtSecret), now: time.Now}, nil
}

func (s *AuthService) Register(ctx context.Context, username, password string) (*domainuser.Account, error) {
	username = strings.TrimSpace(username)
	if len(username) < 3 || len(username) > 32 || len(password) < 8 || len(password) > 72 {
		return nil, ErrInvalidInput
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	account, err := s.users.Create(ctx, username, string(passwordHash))
	if errors.Is(err, repository.ErrUserExists) {
		return nil, ErrUsernameExists
	}
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	account, err := s.users.FindByUsername(ctx, strings.TrimSpace(username))
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	if account.Status != domainuser.StatusActive {
		return nil, ErrUserDisabled
	}

	now := s.now()
	claims := domainuser.Claims{
		UserID:   account.ID,
		Username: account.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("sign JWT: %w", err)
	}

	return &LoginResult{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: int64(tokenLifetime.Seconds()),
		User:      account,
	}, nil
}

func (s *AuthService) Me(ctx context.Context, userID int64) (*domainuser.Account, error) {
	account, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if account.Status != domainuser.StatusActive {
		return nil, ErrUserDisabled
	}
	return account, nil
}
