package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type UserAttributeRepository struct {
	db *sql.DB
}

func NewUserAttributeRepository(db *sql.DB) *UserAttributeRepository {
	return &UserAttributeRepository{db: db}
}

func (r *UserAttributeRepository) GetUserPoints(ctx context.Context, userID int64) (int64, error) {
	var points int64
	err := r.db.QueryRowContext(ctx, "SELECT points_balance FROM user_account WHERE id = ?", userID).Scan(&points)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrUserNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("query user points: %w", err)
	}
	return points, nil
}

func (r *UserAttributeRepository) GetUserGroupIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT group_id FROM user_groups WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("query user groups: %w", err)
	}
	defer rows.Close()

	groupIDs := make([]int64, 0)
	for rows.Next() {
		var groupID int64
		if err := rows.Scan(&groupID); err != nil {
			return nil, fmt.Errorf("scan user group: %w", err)
		}
		groupIDs = append(groupIDs, groupID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user groups: %w", err)
	}
	return groupIDs, nil
}
