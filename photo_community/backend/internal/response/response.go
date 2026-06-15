package response

import (
	"net/http"

	appmiddleware "photo-community-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
	Data    any    `json:"data"`
	TraceID string `json:"trace_id"`
}

func Success(c *gin.Context, data any) {
	JSON(c, http.StatusOK, 0, "success", data)
}

func Error(c *gin.Context, status, code int, message string) {
	JSON(c, status, code, message, nil)
}

func JSON(c *gin.Context, status, code int, message string, data any) {
	c.JSON(status, Body{
		Code:    code,
		Message: message,
		Data:    data,
		TraceID: appmiddleware.GetTraceID(c),
	})
}
