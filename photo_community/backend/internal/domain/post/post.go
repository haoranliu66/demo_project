package post

import "time"

const (
	StatusDraft     = "DRAFT"
	StatusPublished = "PUBLISHED"
)

type PostResource struct {
	ID           int64     `json:"id,string"`
	OwnerID      int64     `json:"owner_id,string"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	ContentURL   string    `json:"content_url"`
	ThumbnailURL string    `json:"thumbnail_url"`
	ReqPoints    int64     `json:"req_points,string"`
	ReqGroupID   int64     `json:"req_group_id,string"`
	GeoLimitCode string    `json:"geo_limit_code"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateInput struct {
	OwnerID      int64
	Title        string
	Description  string
	ContentURL   string
	ThumbnailURL string
	ReqPoints    int64
	ReqGroupID   int64
	GeoLimitCode string
}

type UpdateInput struct {
	Title        *string
	Description  *string
	ContentURL   *string
	ThumbnailURL *string
	ReqPoints    *int64
	ReqGroupID   *int64
	GeoLimitCode *string
}

type ListResult struct {
	Items    []*PostResource `json:"items"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}
