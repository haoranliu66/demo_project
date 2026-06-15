package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type ResourceAllowlistRepository struct {
	db *sql.DB
}

func NewResourceAllowlistRepository(db *sql.DB) *ResourceAllowlistRepository {
	return &ResourceAllowlistRepository{db: db}
}

func (r *ResourceAllowlistRepository) IsUserAllowed(ctx context.Context, resourceID, userID int64) (bool, error) {
	var allowed bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM resource_allowlist
			WHERE resource_id = ? AND subject_type = 'USER' AND subject_id = ?
		)
	`, resourceID, userID).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("query resource allowlist: %w", err)
	}
	return allowed, nil
}
