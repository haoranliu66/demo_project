package handler

import (
	"context"
	"errors"
	"net/http"

	"photo-community-backend/internal/domain/tracking"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"
	"photo-community-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type TrackingUseCase interface {
	PublishTrackingEvents(ctx context.Context, userID int64, events []tracking.TrackingEvent, deviceID, ip, traceID string) (int, error)
}

type TrackingHandler struct {
	tracking TrackingUseCase
}

type trackingEventsRequest struct {
	Events []tracking.TrackingEvent `json:"events"`
}

func NewTrackingHandler(tracking TrackingUseCase) *TrackingHandler {
	return &TrackingHandler{tracking: tracking}
}

func (h *TrackingHandler) PublishEvents(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 40100, "unauthorized")
		return
	}
	var request trackingEventsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, "invalid parameters")
		return
	}
	accepted, err := h.tracking.PublishTrackingEvents(
		c.Request.Context(),
		userID,
		request.Events,
		c.GetHeader("X-Device-ID"),
		c.ClientIP(),
		middleware.GetTraceID(c),
	)
	if err != nil {
		if errors.Is(err, service.ErrTrackingInvalidInput) {
			response.Error(c, http.StatusBadRequest, 40001, "invalid parameters")
			return
		}
		response.Error(c, http.StatusServiceUnavailable, 50300, "服务暂不可用")
		return
	}
	response.JSON(c, http.StatusOK, 20000, "ok", gin.H{"accepted": accepted})
}
