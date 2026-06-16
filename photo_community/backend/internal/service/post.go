package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	domainpost "photo-community-backend/internal/domain/post"
	"photo-community-backend/internal/repository"
)

var (
	ErrPostInvalidInput  = errors.New("invalid post input")
	ErrPostForbidden     = errors.New("post access forbidden")
	ErrPostNotFound      = errors.New("post not found")
	ErrPostStateConflict = errors.New("post state conflict")
)

type PostStore interface {
	Create(ctx context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error)
	FindByID(ctx context.Context, id int64) (*domainpost.PostResource, error)
	Update(ctx context.Context, post *domainpost.PostResource) error
	Publish(ctx context.Context, id, ownerID int64) error
	ListByOwner(ctx context.Context, ownerID int64, status string, limit, offset int) ([]*domainpost.PostResource, error)
	ListPublic(ctx context.Context, limit, offset int) ([]*domainpost.PostResource, error)
}

type PostService struct {
	posts PostStore
}

func NewPostService(posts PostStore) *PostService {
	return &PostService{posts: posts}
}

func (s *PostService) Create(ctx context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error) {
	normalizeCreateInput(&input)
	if input.OwnerID <= 0 || !validPostFields(input.Title, input.ContentURL, input.ThumbnailURL, input.ReqPoints, input.ReqGroupID, input.GeoLimitCode) {
		return nil, ErrPostInvalidInput
	}
	return s.posts.Create(ctx, input)
}

func (s *PostService) Update(ctx context.Context, userID, postID int64, input domainpost.UpdateInput) (*domainpost.PostResource, error) {
	if userID <= 0 || postID <= 0 || updateInputEmpty(input) {
		return nil, ErrPostInvalidInput
	}

	post, err := s.find(postID, ctx)
	if err != nil {
		return nil, err
	}
	if post.OwnerID != userID {
		return nil, ErrPostForbidden
	}
	if post.Status != domainpost.StatusDraft {
		return nil, ErrPostStateConflict
	}

	applyUpdate(post, input)
	normalizePost(post)
	if !validPostFields(post.Title, post.ContentURL, post.ThumbnailURL, post.ReqPoints, post.ReqGroupID, post.GeoLimitCode) {
		return nil, ErrPostInvalidInput
	}
	if err := s.posts.Update(ctx, post); errors.Is(err, repository.ErrPostNotFound) {
		return nil, ErrPostStateConflict
	} else if err != nil {
		return nil, err
	}
	return s.find(postID, ctx)
}

func (s *PostService) Publish(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error) {
	if _, err := s.PreparePublish(ctx, userID, postID); err != nil {
		return nil, err
	}
	return s.CompletePublish(ctx, userID, postID)
}

func (s *PostService) PreparePublish(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error) {
	if userID <= 0 || postID <= 0 {
		return nil, ErrPostInvalidInput
	}
	post, err := s.find(postID, ctx)
	if err != nil {
		return nil, err
	}
	if post.OwnerID != userID {
		return nil, ErrPostForbidden
	}
	if post.Status != domainpost.StatusDraft {
		return nil, ErrPostStateConflict
	}
	return post, nil
}

func (s *PostService) CompletePublish(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error) {
	if err := s.posts.Publish(ctx, postID, userID); errors.Is(err, repository.ErrPostNotFound) {
		return nil, ErrPostStateConflict
	} else if err != nil {
		return nil, err
	}
	return s.find(postID, ctx)
}

func (s *PostService) Get(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error) {
	if userID <= 0 || postID <= 0 {
		return nil, ErrPostInvalidInput
	}
	post, err := s.find(postID, ctx)
	if err != nil {
		return nil, err
	}
	if post.Status == domainpost.StatusDraft && post.OwnerID != userID {
		return nil, ErrPostNotFound
	}
	if post.Status != domainpost.StatusDraft && post.Status != domainpost.StatusPublished {
		return nil, ErrPostNotFound
	}
	return post, nil
}

func (s *PostService) ListMine(ctx context.Context, userID int64, status string, page, pageSize int) (*domainpost.ListResult, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	if userID <= 0 || !validStatusFilter(status) || !validPagination(page, pageSize) {
		return nil, ErrPostInvalidInput
	}
	posts, err := s.posts.ListByOwner(ctx, userID, status, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	return &domainpost.ListResult{Items: posts, Page: page, PageSize: pageSize}, nil
}

func (s *PostService) ListPublic(ctx context.Context, page, pageSize int) (*domainpost.ListResult, error) {
	if !validPagination(page, pageSize) {
		return nil, ErrPostInvalidInput
	}
	posts, err := s.posts.ListPublic(ctx, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	published := make([]*domainpost.PostResource, 0, len(posts))
	for _, post := range posts {
		if post.Status == domainpost.StatusPublished {
			published = append(published, post)
		}
	}
	return &domainpost.ListResult{Items: published, Page: page, PageSize: pageSize}, nil
}

func (s *PostService) find(id int64, ctx context.Context) (*domainpost.PostResource, error) {
	post, err := s.posts.FindByID(ctx, id)
	if errors.Is(err, repository.ErrPostNotFound) {
		return nil, ErrPostNotFound
	}
	return post, err
}

func normalizeCreateInput(input *domainpost.CreateInput) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.ContentURL = strings.TrimSpace(input.ContentURL)
	input.ThumbnailURL = strings.TrimSpace(input.ThumbnailURL)
	input.GeoLimitCode = strings.TrimSpace(input.GeoLimitCode)
}

func normalizePost(post *domainpost.PostResource) {
	post.Title = strings.TrimSpace(post.Title)
	post.Description = strings.TrimSpace(post.Description)
	post.ContentURL = strings.TrimSpace(post.ContentURL)
	post.ThumbnailURL = strings.TrimSpace(post.ThumbnailURL)
	post.GeoLimitCode = strings.TrimSpace(post.GeoLimitCode)
}

func validPostFields(title, contentURL, thumbnailURL string, reqPoints, reqGroupID int64, geoLimitCode string) bool {
	return title != "" && len(title) <= 255 && validHTTPURL(contentURL) &&
		(thumbnailURL == "" || validHTTPURL(thumbnailURL)) && reqPoints >= 0 && reqGroupID >= 0 && len(geoLimitCode) <= 64
}

func validHTTPURL(value string) bool {
	if value == "" || len(value) > 2048 {
		return false
	}
	parsed, err := url.ParseRequestURI(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func validStatusFilter(status string) bool {
	return status == "" || status == domainpost.StatusDraft || status == domainpost.StatusPublished
}

func validPagination(page, pageSize int) bool {
	return page >= 1 && pageSize >= 1 && pageSize <= 100
}

func updateInputEmpty(input domainpost.UpdateInput) bool {
	return input.Title == nil && input.Description == nil && input.ContentURL == nil &&
		input.ThumbnailURL == nil && input.ReqPoints == nil && input.ReqGroupID == nil && input.GeoLimitCode == nil
}

func applyUpdate(post *domainpost.PostResource, input domainpost.UpdateInput) {
	if input.Title != nil {
		post.Title = *input.Title
	}
	if input.Description != nil {
		post.Description = *input.Description
	}
	if input.ContentURL != nil {
		post.ContentURL = *input.ContentURL
	}
	if input.ThumbnailURL != nil {
		post.ThumbnailURL = *input.ThumbnailURL
	}
	if input.ReqPoints != nil {
		post.ReqPoints = *input.ReqPoints
	}
	if input.ReqGroupID != nil {
		post.ReqGroupID = *input.ReqGroupID
	}
	if input.GeoLimitCode != nil {
		post.GeoLimitCode = *input.GeoLimitCode
	}
}
