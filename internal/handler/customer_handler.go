package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/httputil"
	"mini-crm-api/internal/repository"
	"mini-crm-api/internal/service"
)

type createCustomerRequest struct {
	Name    string  `json:"name" binding:"required"`
	StageID int64   `json:"stage_id" binding:"required"`
	OwnerID *int64  `json:"owner_id"`
	TagIDs  []int64 `json:"tag_ids"`
}

type updateCustomerRequest struct {
	Name    string  `json:"name" binding:"required"`
	StageID int64   `json:"stage_id" binding:"required"`
	TagIDs  []int64 `json:"tag_ids"`
}

type assignCustomerRequest struct {
	OwnerID int64 `json:"owner_id" binding:"required"`
}

type contactRequest struct {
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Position string `json:"position"`
}

type followUpRequest struct {
	Content        string `json:"content" binding:"required"`
	NextFollowUpAt string `json:"next_follow_up_at"`
}

type tagRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *Handler) ListCustomers(c *gin.Context) {
	stageID, ok := parseOptionalInt64(c, "stage_id")
	if !ok {
		return
	}
	tagID, ok := parseOptionalInt64(c, "tag_id")
	if !ok {
		return
	}
	ownerID, ok := parseOptionalInt64(c, "owner_id")
	if !ok {
		return
	}

	customers, err := h.Customers.List(c.Request.Context(), currentUser(c), repository.CustomerFilter{
		StageID: stageID,
		TagID:   tagID,
		OwnerID: ownerID,
	})
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, customers)
}

func (h *Handler) CreateCustomer(c *gin.Context) {
	var req createCustomerRequest
	if !httputil.Bind(c, &req) {
		return
	}
	if req.StageID <= 0 {
		httputil.Error(c, http.StatusBadRequest, "stage_id must be a positive integer")
		return
	}

	customer, err := h.Customers.Create(c.Request.Context(), currentUser(c), service.CreateCustomerInput{
		Name:    req.Name,
		StageID: req.StageID,
		OwnerID: req.OwnerID,
		TagIDs:  service.NormalizeTagIDs(req.TagIDs),
	})
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusCreated, customer)
}

func (h *Handler) GetCustomer(c *gin.Context) {
	id, ok := httputil.PathID(c)
	if !ok {
		return
	}
	customer, err := h.Customers.Get(c.Request.Context(), currentUser(c), id)
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, customer)
}

func (h *Handler) UpdateCustomer(c *gin.Context) {
	id, ok := httputil.PathID(c)
	if !ok {
		return
	}
	var req updateCustomerRequest
	if !httputil.Bind(c, &req) {
		return
	}
	if req.StageID <= 0 {
		httputil.Error(c, http.StatusBadRequest, "stage_id must be a positive integer")
		return
	}

	customer, err := h.Customers.Update(c.Request.Context(), currentUser(c), id, service.UpdateCustomerInput{
		Name:    req.Name,
		StageID: req.StageID,
		TagIDs:  service.NormalizeTagIDs(req.TagIDs),
	})
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, customer)
}

func (h *Handler) AssignCustomerOwner(c *gin.Context) {
	id, ok := httputil.PathID(c)
	if !ok {
		return
	}
	var req assignCustomerRequest
	if !httputil.Bind(c, &req) {
		return
	}
	if req.OwnerID <= 0 {
		httputil.Error(c, http.StatusBadRequest, "owner_id must be a positive integer")
		return
	}

	customer, err := h.Customers.AssignOwner(c.Request.Context(), currentUser(c), id, req.OwnerID)
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, customer)
}

func (h *Handler) AddContact(c *gin.Context) {
	customerID, ok := httputil.PathID(c)
	if !ok {
		return
	}
	var req contactRequest
	if !httputil.Bind(c, &req) {
		return
	}

	contact, err := h.Customers.AddContact(c.Request.Context(), currentUser(c), customerID, service.AddContactInput{
		Name:     req.Name,
		Phone:    req.Phone,
		Email:    req.Email,
		Position: req.Position,
	})
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusCreated, contact)
}

func (h *Handler) ListContacts(c *gin.Context) {
	customerID, ok := httputil.PathID(c)
	if !ok {
		return
	}
	contacts, err := h.Customers.ListContacts(c.Request.Context(), currentUser(c), customerID)
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, contacts)
}

func (h *Handler) AddFollowUp(c *gin.Context) {
	customerID, ok := httputil.PathID(c)
	if !ok {
		return
	}
	var req followUpRequest
	if !httputil.Bind(c, &req) {
		return
	}
	nextFollowUpAt, ok := parseOptionalTime(req.NextFollowUpAt)
	if !ok {
		httputil.Error(c, http.StatusBadRequest, "next_follow_up_at must be RFC3339")
		return
	}

	followUp, err := h.Customers.AddFollowUp(c.Request.Context(), currentUser(c), customerID, service.AddFollowUpInput{
		Content:        req.Content,
		NextFollowUpAt: nextFollowUpAt,
	})
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusCreated, followUp)
}

func (h *Handler) Timeline(c *gin.Context) {
	customerID, ok := httputil.PathID(c)
	if !ok {
		return
	}
	followUps, err := h.Customers.ListFollowUps(c.Request.Context(), currentUser(c), customerID)
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, followUps)
}

func (h *Handler) ListTags(c *gin.Context) {
	tags, err := h.Customers.ListTags(c.Request.Context())
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, tags)
}

func (h *Handler) CreateTag(c *gin.Context) {
	var req tagRequest
	if !httputil.Bind(c, &req) {
		return
	}
	tag, err := h.Customers.CreateTag(c.Request.Context(), currentUser(c), req.Name)
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusCreated, tag)
}

func (h *Handler) ListStages(c *gin.Context) {
	stages, err := h.Customers.ListStages(c.Request.Context())
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, stages)
}

func (h *Handler) StageCounts(c *gin.Context) {
	counts, err := h.Customers.StageCounts(c.Request.Context(), currentUser(c))
	if err != nil {
		httputil.ServiceError(c, err)
		return
	}
	httputil.JSON(c, http.StatusOK, counts)
}

func currentUser(c *gin.Context) *model.User {
	return c.MustGet("user").(*model.User)
}
