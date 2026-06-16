package repository

import (
	"context"

	"photo-community-backend/internal/cache"
)

type ResourceAllowlistStore interface {
	IsUserAllowed(ctx context.Context, resourceID, userID int64) (bool, error)
}

type CachedResourceAllowlistRepository struct {
	inner ResourceAllowlistStore
	cache *cache.Store
}

func NewCachedResourceAllowlistRepository(inner ResourceAllowlistStore, store *cache.Store) *CachedResourceAllowlistRepository {
	return &CachedResourceAllowlistRepository{inner: inner, cache: store}
}

func (r *CachedResourceAllowlistRepository) IsUserAllowed(ctx context.Context, resourceID, userID int64) (bool, error) {
	key := cache.AllowlistKey(resourceID, userID)
	var allowed bool
	if ok := r.cache.GetJSON(ctx, key, &allowed); ok {
		return allowed, nil
	}
	allowed, err := r.inner.IsUserAllowed(ctx, resourceID, userID)
	if err != nil {
		return false, err
	}
	r.cache.SetJSON(ctx, key, allowed, cache.AllowlistTTL)
	return allowed, nil
}
