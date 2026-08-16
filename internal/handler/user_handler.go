package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mini-crm-api/internal/pkg/httputil"
)

func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.Users.List(c.Request.Context(), currentUser(c))
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, users)
}
