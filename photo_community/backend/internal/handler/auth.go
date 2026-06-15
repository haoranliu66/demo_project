package handler

import (
	"context"
	"errors"
	"net/http"

	domainuser "photo-community-backend/internal/domain/user"
	"photo-community-backend/internal/middleware"
	"photo-community-backend/internal/response"
	"photo-community-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthUseCase interface {
	Register(ctx context.Context, username, password string) (*domainuser.Account, error)
	Login(ctx context.Context, username, password string) (*service.LoginResult, error)
	Me(ctx context.Context, userID int64) (*domainuser.Account, error)
}

type AuthHandler struct {
	auth AuthUseCase
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewAuthHandler(auth AuthUseCase) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var request credentialsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, 40000, "invalid request body")
		return
	}

	account, err := h.auth.Register(c.Request.Context(), request.Username, request.Password)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, 0, "success", gin.H{"user": account})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request credentialsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, 40000, "invalid request body")
		return
	}

	result, err := h.auth.Login(c.Request.Context(), request.Username, request.Password)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 40100, "unauthorized")
		return
	}

	account, err := h.auth.Me(c.Request.Context(), userID)
	if err != nil {
		handleAuthError(c, err)
		return
	}
	response.Success(c, gin.H{"user": account})
}

func handleAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		response.Error(c, http.StatusBadRequest, 40001, "username must be 3-32 characters and password 8-72 characters")
	case errors.Is(err, service.ErrUsernameExists):
		response.Error(c, http.StatusConflict, 40901, "username already exists")
	case errors.Is(err, service.ErrInvalidCredentials):
		response.Error(c, http.StatusUnauthorized, 40101, "invalid username or password")
	case errors.Is(err, service.ErrUserDisabled):
		response.Error(c, http.StatusForbidden, 40301, "user is disabled")
	case errors.Is(err, service.ErrUserNotFound):
		response.Error(c, http.StatusNotFound, 40401, "user not found")
	default:
		response.Error(c, http.StatusInternalServerError, 50000, "internal server error")
	}
}
