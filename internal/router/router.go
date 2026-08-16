package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mini-crm-api/internal/config"
	"mini-crm-api/internal/handler"
	"mini-crm-api/internal/middleware"
	"mini-crm-api/internal/model"
)

func New(cfg config.Config, h *handler.Handler) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.POST("/auth/login", h.Login)

	auth := api.Group("")
	auth.Use(middleware.AuthRequired(h.Auth))
	auth.GET("/auth/me", h.Me)
	auth.GET("/stages", h.ListStages)
	auth.GET("/tags", h.ListTags)
	auth.GET("/customers", h.ListCustomers)
	auth.GET("/customers/:id", h.GetCustomer)
	auth.POST("/customers", h.CreateCustomer)
	auth.PATCH("/customers/:id", h.UpdateCustomer)
	auth.POST("/customers/:id/contacts", h.AddContact)
	auth.GET("/customers/:id/contacts", h.ListContacts)
	auth.POST("/customers/:id/followups", h.AddFollowUp)
	auth.GET("/customers/:id/followups", h.Timeline)
	auth.GET("/stats/stages", h.StageCounts)

	manager := auth.Group("")
	manager.Use(middleware.RequireRole(model.RoleManager))
	manager.GET("/users", h.ListUsers)
	manager.POST("/tags", h.CreateTag)
	manager.POST("/customers/:id/assign", h.AssignCustomerOwner)

	return r
}
