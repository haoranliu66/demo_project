package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	domainabac "photo-community-backend/internal/domain/abac"
	domainpost "photo-community-backend/internal/domain/post"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"
	"photo-community-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type PostUseCase interface {
	Create(ctx context.Context, input domainpost.CreateInput) (*domainpost.PostResource, error)
	Update(ctx context.Context, userID, postID int64, input domainpost.UpdateInput) (*domainpost.PostResource, error)
	Publish(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error)
	Get(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error)
	ListMine(ctx context.Context, userID int64, status string, page, pageSize int) (*domainpost.ListResult, error)
	ListPublic(ctx context.Context, page, pageSize int) (*domainpost.ListResult, error)
}

type PostHandler struct {
	posts   PostUseCase
	abac    PostABACUseCase
	economy PostEconomyUseCase
}

type PostABACUseCase interface {
	CheckPostViewPermission(ctx context.Context, userID, postID int64, meta service.RequestMeta) error
}

type PostEconomyUseCase interface {
	PublishPostView(ctx context.Context, userID int64, post *domainpost.PostResource, traceID string) error
	PublishPostPublish(ctx context.Context, userID, postID int64, traceID string) error
}

type PostPublishWorkflow interface {
	PreparePublish(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error)
	CompletePublish(ctx context.Context, userID, postID int64) (*domainpost.PostResource, error)
}

type createPostRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	ContentURL   string `json:"content_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	ReqPoints    string `json:"req_points"`
	ReqGroupID   string `json:"req_group_id"`
	GeoLimitCode string `json:"geo_limit_code"`
}

type updatePostRequest struct {
	Title        *string `json:"title"`
	Description  *string `json:"description"`
	ContentURL   *string `json:"content_url"`
	ThumbnailURL *string `json:"thumbnail_url"`
	ReqPoints    *string `json:"req_points"`
	ReqGroupID   *string `json:"req_group_id"`
	GeoLimitCode *string `json:"geo_limit_code"`
}

func NewPostHandler(posts PostUseCase, abacServices ...PostABACUseCase) *PostHandler {
	handler := &PostHandler{posts: posts}
	if len(abacServices) > 0 {
		handler.abac = abacServices[0]
	}
	return handler
}

func NewPostHandlerWithEconomy(posts PostUseCase, abac PostABACUseCase, economy PostEconomyUseCase) *PostHandler {
	return &PostHandler{posts: posts, abac: abac, economy: economy}
}

func (h *PostHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 40100, "unauthorized")
		return
	}
	var request createPostRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		postError(c, service.ErrPostInvalidInput)
		return
	}
	reqPoints, err := parseOptionalInt64(request.ReqPoints)
	if err != nil {
		postError(c, service.ErrPostInvalidInput)
		return
	}
	reqGroupID, err := parseOptionalInt64(request.ReqGroupID)
	if err != nil {
		postError(c, service.ErrPostInvalidInput)
		return
	}
	post, err := h.posts.Create(c.Request.Context(), domainpost.CreateInput{
		OwnerID: userID, Title: request.Title, Description: request.Description,
		ContentURL: request.ContentURL, ThumbnailURL: request.ThumbnailURL,
		ReqPoints: reqPoints, ReqGroupID: reqGroupID, GeoLimitCode: request.GeoLimitCode,
	})
	if err != nil {
		postError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, 0, "success", gin.H{"post": post})
}

func (h *PostHandler) Update(c *gin.Context) {
	userID, postID, ok := requestIDs(c)
	if !ok {
		return
	}
	var request updatePostRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		postError(c, service.ErrPostInvalidInput)
		return
	}
	reqPoints, err := parseOptionalInt64Pointer(request.ReqPoints)
	if err != nil {
		postError(c, service.ErrPostInvalidInput)
		return
	}
	reqGroupID, err := parseOptionalInt64Pointer(request.ReqGroupID)
	if err != nil {
		postError(c, service.ErrPostInvalidInput)
		return
	}
	post, err := h.posts.Update(c.Request.Context(), userID, postID, domainpost.UpdateInput{
		Title: request.Title, Description: request.Description, ContentURL: request.ContentURL,
		ThumbnailURL: request.ThumbnailURL, ReqPoints: reqPoints, ReqGroupID: reqGroupID,
		GeoLimitCode: request.GeoLimitCode,
	})
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, gin.H{"post": post})
}

func (h *PostHandler) Publish(c *gin.Context) {
	userID, postID, ok := requestIDs(c)
	if !ok {
		return
	}
	if h.economy != nil {
		workflow, ok := h.posts.(PostPublishWorkflow)
		if !ok {
			postError(c, errors.New("post publish workflow unavailable"))
			return
		}
		if _, err := workflow.PreparePublish(c.Request.Context(), userID, postID); err != nil {
			postError(c, err)
			return
		}
		if err := h.economy.PublishPostPublish(c.Request.Context(), userID, postID, middleware.GetTraceID(c)); err != nil {
			postError(c, err)
			return
		}
		post, err := workflow.CompletePublish(c.Request.Context(), userID, postID)
		if err != nil {
			postError(c, err)
			return
		}
		response.Success(c, gin.H{"post": post})
		return
	}
	post, err := h.posts.Publish(c.Request.Context(), userID, postID)
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, gin.H{"post": post})
}

func (h *PostHandler) Get(c *gin.Context) {
	userID, postID, ok := requestIDs(c)
	if !ok {
		return
	}
	if h.abac != nil {
		currentGeo := c.GetHeader("X-User-Geo")
		if currentGeo == "" {
			currentGeo = c.GetHeader("X-Geo-Code")
		}
		err := h.abac.CheckPostViewPermission(c.Request.Context(), userID, postID, service.RequestMeta{
			CurrentGeo: currentGeo,
			ReqIP:      c.ClientIP(),
			ReqTime:    time.Now(),
			DeviceID:   c.GetHeader("X-Device-ID"),
		})
		if err != nil {
			postError(c, err)
			return
		}
	}
	post, err := h.posts.Get(c.Request.Context(), userID, postID)
	if err != nil {
		postError(c, err)
		return
	}
	if h.economy != nil {
		if err := h.economy.PublishPostView(c.Request.Context(), userID, post, middleware.GetTraceID(c)); err != nil {
			postError(c, err)
			return
		}
	}
	response.Success(c, gin.H{"post": post})
}

func (h *PostHandler) ListMine(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 40100, "unauthorized")
		return
	}
	page, pageSize, ok := pagination(c)
	if !ok {
		return
	}
	result, err := h.posts.ListMine(c.Request.Context(), userID, c.Query("status"), page, pageSize)
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *PostHandler) ListPublic(c *gin.Context) {
	page, pageSize, ok := pagination(c)
	if !ok {
		return
	}
	result, err := h.posts.ListPublic(c.Request.Context(), page, pageSize)
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, result)
}

func requestIDs(c *gin.Context) (int64, int64, bool) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 40100, "unauthorized")
		return 0, 0, false
	}
	postID, err := strconv.ParseInt(c.Param("post_id"), 10, 64)
	if err != nil || postID <= 0 {
		postError(c, service.ErrPostInvalidInput)
		return 0, 0, false
	}
	return userID, postID, true
}

func pagination(c *gin.Context) (int, int, bool) {
	page, err := parsePositiveInt(c.DefaultQuery("page", "1"))
	if err != nil {
		postError(c, service.ErrPostInvalidInput)
		return 0, 0, false
	}
	pageSize, err := parsePositiveInt(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize > 100 {
		postError(c, service.ErrPostInvalidInput)
		return 0, 0, false
	}
	return page, pageSize, true
}

func parsePositiveInt(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, service.ErrPostInvalidInput
	}
	return parsed, nil
}

func parseOptionalInt64(value string) (int64, error) {
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}
	return strconv.ParseInt(value, 10, 64)
}

func parseOptionalInt64Pointer(value *string) (*int64, error) {
	if value == nil {
		return nil, nil
	}
	parsed, err := parseOptionalInt64(*value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func postError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrPostInvalidInput):
		response.Error(c, http.StatusBadRequest, 40001, "invalid parameters")
	case errors.Is(err, service.ErrPostForbidden):
		response.Error(c, http.StatusForbidden, 40300, "forbidden")
	case errors.Is(err, service.ErrPostNotFound):
		response.Error(c, http.StatusNotFound, 40400, "post not found")
	case errors.Is(err, service.ErrPostStateConflict):
		response.Error(c, http.StatusConflict, 40900, "post state conflict")
	case errors.Is(err, domainabac.ErrGeoBlocked):
		response.Error(c, http.StatusForbidden, 40310, "位置受限访问")
	case errors.Is(err, domainabac.ErrTimeLocked):
		response.Error(c, http.StatusForbidden, 40311, "时段受限访问")
	case errors.Is(err, domainabac.ErrInsufficientFunds):
		response.Error(c, http.StatusPaymentRequired, 40210, "积分不足")
	case errors.Is(err, domainabac.ErrGroupDenied):
		response.Error(c, http.StatusForbidden, 40312, "圈子权限不足")
	case errors.Is(err, domainabac.ErrDraftMode):
		response.Error(c, http.StatusNotFound, 40400, "资源不存在或尚未公开发布")
	case errors.Is(err, domainabac.ErrForbidden):
		response.Error(c, http.StatusForbidden, 40300, "访问被拒绝")
	case errors.Is(err, service.ErrEconomyPublishFailed):
		response.Error(c, http.StatusServiceUnavailable, 50300, "计费事件投递失败，请稍后重试")
	default:
		response.Error(c, http.StatusInternalServerError, 50000, "internal server error")
	}
}
