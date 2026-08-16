package handler

import (
	"mini-crm-api/internal/service"
)

type Handler struct {
	Auth      *service.AuthService
	Users     *service.UserService
	Customers *service.CustomerService
}

func New(auth *service.AuthService, users *service.UserService, customers *service.CustomerService) *Handler {
	return &Handler{Auth: auth, Users: users, Customers: customers}
}
