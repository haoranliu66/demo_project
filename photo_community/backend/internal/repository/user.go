package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domainuser "photo-community-backend/internal/domain/user"

	mysqldriver "github.com/go-sql-driver/mysql"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserExists   = errors.New("user already exists")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, username, passwordHash string) (*domainuser.Account, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO user_account (username, password_hash, status, points_balance)
		VALUES (?, ?, ?, ?)
	`, username, passwordHash, domainuser.StatusActive, domainuser.InitialPointsBalance)
	if err != nil {
		var mysqlError *mysqldriver.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
			return nil, ErrUserExists
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get inserted user ID: %w", err)
	}
	return r.FindByID(ctx, id)
}

func (r *UserRepository) FindByUsername(ctx context.Context, username string) (*domainuser.Account, error) {
	return r.findOne(ctx, `
		SELECT id, username, password_hash, status, points_balance, created_at, updated_at
		FROM user_account WHERE username = ?
	`, username)
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*domainuser.Account, error) {
	return r.findOne(ctx, `
		SELECT id, username, password_hash, status, points_balance, created_at, updated_at
		FROM user_account WHERE id = ?
	`, id)
}

func (r *UserRepository) findOne(ctx context.Context, query string, argument any) (*domainuser.Account, error) {
	account := &domainuser.Account{}
	err := r.db.QueryRowContext(ctx, query, argument).Scan(
		&account.ID,
		&account.Username,
		&account.PasswordHash,
		&account.Status,
		&account.PointsBalance,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	return account, nil
}
