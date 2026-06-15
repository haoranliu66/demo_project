package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domainabac "photo-community-backend/internal/domain/abac"
	domainpost "photo-community-backend/internal/domain/post"
)

var ErrPostNotFound = errors.New("post not found")

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(ctx context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO posts_resource (
			user_id, title, description, content_url, thumbnail_url,
			req_points, req_group_id, geo_limit_code, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, input.OwnerID, input.Title, input.Description, input.ContentURL, input.ThumbnailURL,
		input.ReqPoints, input.ReqGroupID, input.GeoLimitCode, domainpost.StatusDraft)
	if err != nil {
		return nil, fmt.Errorf("insert post: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("get inserted post ID: %w", err)
	}
	return r.FindByID(ctx, id)
}

func (r *PostRepository) FindByID(ctx context.Context, id int64) (*domainpost.PostResource, error) {
	row := r.db.QueryRowContext(ctx, selectPost+" WHERE id = ?", id)
	return scanPost(row)
}

func (r *PostRepository) GetABACResourceByID(ctx context.Context, postID int64) (domainabac.Resource, error) {
	resource := domainabac.Resource{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, status, req_points, req_group_id, geo_limit_code
		FROM posts_resource WHERE id = ?
	`, postID).Scan(
		&resource.ResourceID,
		&resource.OwnerID,
		&resource.Status,
		&resource.ReqPoints,
		&resource.ReqGroupID,
		&resource.GeoLimitCode,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domainabac.Resource{}, ErrPostNotFound
	}
	if err != nil {
		return domainabac.Resource{}, fmt.Errorf("query ABAC resource: %w", err)
	}
	return resource, nil
}

func (r *PostRepository) Update(ctx context.Context, post *domainpost.PostResource) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE posts_resource SET
			title = ?, description = ?, content_url = ?, thumbnail_url = ?,
			req_points = ?, req_group_id = ?, geo_limit_code = ?
		WHERE id = ? AND user_id = ? AND status = ?
	`, post.Title, post.Description, post.ContentURL, post.ThumbnailURL,
		post.ReqPoints, post.ReqGroupID, post.GeoLimitCode,
		post.ID, post.OwnerID, domainpost.StatusDraft)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}
	return requireAffected(result)
}

func (r *PostRepository) Publish(ctx context.Context, id, ownerID int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE posts_resource SET status = ?
		WHERE id = ? AND user_id = ? AND status = ?
	`, domainpost.StatusPublished, id, ownerID, domainpost.StatusDraft)
	if err != nil {
		return fmt.Errorf("publish post: %w", err)
	}
	return requireAffected(result)
}

func (r *PostRepository) ListByOwner(ctx context.Context, ownerID int64, status string, limit, offset int) ([]*domainpost.PostResource, error) {
	query := selectPost + " WHERE user_id = ?"
	arguments := []any{ownerID}
	if status != "" {
		query += " AND status = ?"
		arguments = append(arguments, status)
	}
	query += " ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?"
	arguments = append(arguments, limit, offset)
	return r.list(ctx, query, arguments...)
}

func (r *PostRepository) ListPublic(ctx context.Context, limit, offset int) ([]*domainpost.PostResource, error) {
	return r.list(ctx, selectPost+`
		WHERE status = ? ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?
	`, domainpost.StatusPublished, limit, offset)
}

func (r *PostRepository) list(ctx context.Context, query string, arguments ...any) ([]*domainpost.PostResource, error) {
	rows, err := r.db.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("query posts: %w", err)
	}
	defer rows.Close()

	posts := make([]*domainpost.PostResource, 0)
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate posts: %w", err)
	}
	return posts, nil
}

const selectPost = `
	SELECT id, user_id, title, COALESCE(description, ''), content_url, thumbnail_url,
		req_points, req_group_id, geo_limit_code, status, created_at, updated_at
	FROM posts_resource`

type scanner interface {
	Scan(dest ...any) error
}

func scanPost(source scanner) (*domainpost.PostResource, error) {
	post := &domainpost.PostResource{}
	if err := source.Scan(
		&post.ID, &post.OwnerID, &post.Title, &post.Description,
		&post.ContentURL, &post.ThumbnailURL, &post.ReqPoints,
		&post.ReqGroupID, &post.GeoLimitCode, &post.Status,
		&post.CreatedAt, &post.UpdatedAt,
	); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPostNotFound
	} else if err != nil {
		return nil, fmt.Errorf("scan post: %w", err)
	}
	return post, nil
}

func requireAffected(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected rows: %w", err)
	}
	if affected == 0 {
		return ErrPostNotFound
	}
	return nil
}
