package repository

import (
	"context"

	"photo-community-backend/internal/cache"
)

type UserAttributeStore interface {
	GetUserPoints(ctx context.Context, userID int64) (int64, error)
	GetUserGroupIDs(ctx context.Context, userID int64) ([]int64, error)
}

type CachedUserAttributeRepository struct {
	inner UserAttributeStore
	cache *cache.Store
}

func NewCachedUserAttributeRepository(inner UserAttributeStore, store *cache.Store) *CachedUserAttributeRepository {
	return &CachedUserAttributeRepository{inner: inner, cache: store}
}

func (r *CachedUserAttributeRepository) GetUserPoints(ctx context.Context, userID int64) (int64, error) {
	key := cache.UserPointsKey(userID)
	if points, ok := r.cache.GetInt64(ctx, key); ok {
		return points, nil
	}
	points, err := r.inner.GetUserPoints(ctx, userID)
	if err != nil {
		return 0, err
	}
	r.cache.SetInt64(ctx, key, points, cache.UserPointsTTL)
	return points, nil
}

func (r *CachedUserAttributeRepository) GetUserGroupIDs(ctx context.Context, userID int64) ([]int64, error) {
	key := cache.UserGroupsKey(userID)
	var groupIDs []int64
	if ok := r.cache.GetJSON(ctx, key, &groupIDs); ok {
		return groupIDs, nil
	}
	groupIDs, err := r.inner.GetUserGroupIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	r.cache.SetJSON(ctx, key, groupIDs, cache.UserGroupsTTL)
	return groupIDs, nil
}
