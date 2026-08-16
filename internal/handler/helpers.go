package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"mini-crm-api/internal/pkg/httputil"
)

func parseOptionalInt64(c *gin.Context, key string) (*int64, bool) {
	raw := c.Query(key)
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		httputil.Error(c, http.StatusBadRequest, key+" must be a positive integer")
		return nil, false
	}
	return &value, true
}

func parseRequiredInt64(c *gin.Context, key string) (int64, bool) {
	raw := c.Query(key)
	if raw == "" {
		httputil.Error(c, http.StatusBadRequest, key+" is required")
		return 0, false
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		httputil.Error(c, http.StatusBadRequest, key+" must be a positive integer")
		return 0, false
	}
	return value, true
}

func parseOptionalTime(raw string) (*time.Time, bool) {
	if raw == "" {
		return nil, true
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, false
	}
	return &value, true
}
