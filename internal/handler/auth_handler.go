package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"mini-crm-api/internal/pkg/httputil"
	"mini-crm-api/internal/service"
)

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if !httputil.Bind(c, &req) {
		return
	}

	tokenString, user, err := h.Auth.Login(c.Request.Context(), req.Username, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		httputil.Error(c, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err != nil {
		httputil.Error(c, http.StatusInternalServerError, "internal server error")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"token": tokenString,
			"user":  user,
		},
	})
}

func (h *Handler) Me(c *gin.Context) {
	user := currentUser(c)
	httputil.JSON(c, http.StatusOK, user)
}
