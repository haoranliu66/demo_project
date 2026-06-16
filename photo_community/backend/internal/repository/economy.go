package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"photo-community-backend/internal/cache"
	"photo-community-backend/internal/domain/economy"

	mysqldriver "github.com/go-sql-driver/mysql"
)

type EconomyRepository struct {
	db    *sql.DB
	cache *cache.Store
}

func NewEconomyRepository(db *sql.DB, stores ...*cache.Store) *EconomyRepository {
	repository := &EconomyRepository{db: db}
	if len(stores) > 0 {
		repository.cache = stores[0]
	}
	return repository
}

func (r *EconomyRepository) ProcessLedgerEvent(ctx context.Context, event economy.EconomyEvent) error {
	if strings.TrimSpace(event.EventID) == "" || event.UserID <= 0 || event.ResourceID <= 0 || event.PointsDelta == 0 ||
		(event.ActionType != economy.ActionViewDeduct && event.ActionType != economy.ActionPublishDeduct && event.ActionType != economy.ActionShareReward) {
		return economy.ErrInvalidEvent
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin economy transaction: %w", err)
	}
	defer tx.Rollback()

	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM points_ledger WHERE idempotent_key = ?)", event.EventID).Scan(&exists); err != nil {
		return fmt.Errorf("check ledger idempotency: %w", err)
	}
	if exists {
		return tx.Commit()
	}

	var currentBalance int64
	if err := tx.QueryRowContext(ctx, "SELECT points_balance FROM user_account WHERE id = ? FOR UPDATE", event.UserID).Scan(&currentBalance); errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	} else if err != nil {
		return fmt.Errorf("lock user balance: %w", err)
	}
	if (event.PointsDelta > 0 && currentBalance > math.MaxInt64-event.PointsDelta) ||
		(event.PointsDelta < 0 && currentBalance < math.MinInt64-event.PointsDelta) {
		return economy.ErrInvalidEvent
	}
	newBalance := currentBalance + event.PointsDelta
	if newBalance < 0 {
		return economy.ErrInsufficientBalance
	}

	if _, err := tx.ExecContext(ctx, "UPDATE user_account SET points_balance = ? WHERE id = ?", newBalance, event.UserID); err != nil {
		return fmt.Errorf("update user balance: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO points_ledger (
			user_id, related_resource_id, action_type, points_delta,
			balance_after, idempotent_key, description
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, event.UserID, event.ResourceID, event.ActionType, event.PointsDelta,
		newBalance, event.EventID, event.TraceID)
	if err != nil {
		var mysqlError *mysqldriver.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
			return nil
		}
		return fmt.Errorf("insert points ledger: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit economy transaction: %w", err)
	}
	r.cache.Del(ctx, cache.UserPointsKey(event.UserID))
	return nil
}
