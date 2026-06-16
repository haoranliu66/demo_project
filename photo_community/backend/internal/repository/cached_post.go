package repository

import (
	"context"

	"photo-community-backend/internal/cache"
	domainabac "photo-community-backend/internal/domain/abac"
	domainpost "photo-community-backend/internal/domain/post"
)

type PostStore interface {
	Create(ctx context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error)
	FindByID(ctx context.Context, id int64) (*domainpost.PostResource, error)
	Update(ctx context.Context, post *domainpost.PostResource) error
	Publish(ctx context.Context, id, ownerID int64) error
	ListByOwner(ctx context.Context, ownerID int64, status string, limit, offset int) ([]*domainpost.PostResource, error)
	ListPublic(ctx context.Context, limit, offset int) ([]*domainpost.PostResource, error)
}

type ABACResourceStore interface {
	GetABACResourceByID(ctx context.Context, postID int64) (domainabac.Resource, error)
}

type CachedPostRepository struct {
	inner interface {
		PostStore
		ABACResourceStore
	}
	cache *cache.Store
}

func NewCachedPostRepository(inner interface {
	PostStore
	ABACResourceStore
}, store *cache.Store) *CachedPostRepository {
	return &CachedPostRepository{inner: inner, cache: store}
}

func (r *CachedPostRepository) Create(ctx context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error) {
	return r.inner.Create(ctx, input)
}

func (r *CachedPostRepository) FindByID(ctx context.Context, id int64) (*domainpost.PostResource, error) {
	key := cache.PostDetailKey(id)
	var post domainpost.PostResource
	if ok := r.cache.GetJSON(ctx, key, &post); ok {
		return &post, nil
	}
	found, err := r.inner.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if found.Status == domainpost.StatusPublished {
		r.cache.SetJSON(ctx, key, found, cache.PostDetailTTL)
	}
	return found, nil
}

func (r *CachedPostRepository) GetABACResourceByID(ctx context.Context, postID int64) (domainabac.Resource, error) {
	key := cache.PostABACKey(postID)
	var resource domainabac.Resource
	if ok := r.cache.GetJSON(ctx, key, &resource); ok {
		return resource, nil
	}
	resource, err := r.inner.GetABACResourceByID(ctx, postID)
	if err != nil {
		return domainabac.Resource{}, err
	}
	r.cache.SetJSON(ctx, key, resource, cache.PostABACTTL)
	return resource, nil
}

func (r *CachedPostRepository) Update(ctx context.Context, post *domainpost.PostResource) error {
	if err := r.inner.Update(ctx, post); err != nil {
		return err
	}
	r.invalidatePost(ctx, post.ID)
	return nil
}

func (r *CachedPostRepository) Publish(ctx context.Context, id, ownerID int64) error {
	if err := r.inner.Publish(ctx, id, ownerID); err != nil {
		return err
	}
	r.invalidatePost(ctx, id)
	return nil
}

func (r *CachedPostRepository) ListByOwner(ctx context.Context, ownerID int64, status string, limit, offset int) ([]*domainpost.PostResource, error) {
	return r.inner.ListByOwner(ctx, ownerID, status, limit, offset)
}

func (r *CachedPostRepository) ListPublic(ctx context.Context, limit, offset int) ([]*domainpost.PostResource, error) {
	if limit > 0 && offset >= 0 && offset%limit == 0 {
		page := offset/limit + 1
		key := cache.PublicPostsKey(page, limit)
		var posts []*domainpost.PostResource
		if ok := r.cache.GetJSON(ctx, key, &posts); ok {
			return posts, nil
		}
		posts, err := r.inner.ListPublic(ctx, limit, offset)
		if err != nil {
			return nil, err
		}
		r.cache.SetJSON(ctx, key, posts, cache.PublicPostsTTL)
		return posts, nil
	}
	return r.inner.ListPublic(ctx, limit, offset)
}

func (r *CachedPostRepository) invalidatePost(ctx context.Context, postID int64) {
	keys := []string{cache.PostABACKey(postID), cache.PostDetailKey(postID)}
	keys = append(keys, cache.CommonPublicPostsKeys()...)
	r.cache.Del(ctx, keys...)
}
