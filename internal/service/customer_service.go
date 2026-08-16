package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/apperr"
	"mini-crm-api/internal/repository"
)

type CustomerStore interface {
	ListCustomers(ctx context.Context, filter repository.CustomerFilter) ([]model.Customer, error)
	GetCustomer(ctx context.Context, id int64) (*model.Customer, error)
	CreateCustomer(ctx context.Context, params repository.CreateCustomerParams) (int64, error)
	UpdateCustomer(ctx context.Context, params repository.UpdateCustomerParams) error
	AssignCustomerOwner(ctx context.Context, customerID, ownerID int64) error
	ListContactsByCustomer(ctx context.Context, customerID int64) ([]model.Contact, error)
	CreateContact(ctx context.Context, contact model.Contact) (int64, error)
	ListFollowUpsByCustomer(ctx context.Context, customerID int64) ([]model.FollowUp, error)
	CreateFollowUp(ctx context.Context, params repository.CreateFollowUpParams) (int64, error)
	ListTags(ctx context.Context) ([]model.Tag, error)
	CreateTag(ctx context.Context, name string) (int64, error)
	ListStages(ctx context.Context) ([]model.Stage, error)
	StageCounts(ctx context.Context, ownerID *int64) ([]model.StageCount, error)
}

type CustomerService struct {
	store CustomerStore
}

func NewCustomerService(store CustomerStore) *CustomerService {
	return &CustomerService{store: store}
}

type CreateCustomerInput struct {
	Name    string
	StageID int64
	OwnerID *int64
	TagIDs  []int64
}

type UpdateCustomerInput struct {
	Name    string
	StageID int64
	TagIDs  []int64
}

type AddContactInput struct {
	Name     string
	Phone    string
	Email    string
	Position string
}

type AddFollowUpInput struct {
	Content        string
	NextFollowUpAt *time.Time
}

func (s *CustomerService) List(ctx context.Context, actor *model.User, filter repository.CustomerFilter) ([]model.Customer, error) {
	filter.OwnerID = scopeOwnerID(actor, filter.OwnerID)
	return s.store.ListCustomers(detached(ctx), filter)
}

func (s *CustomerService) Get(ctx context.Context, actor *model.User, id int64) (*model.Customer, error) {
	customer, err := s.store.GetCustomer(detached(ctx), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := assertCustomerAccess(actor, customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func (s *CustomerService) Create(ctx context.Context, actor *model.User, input CreateCustomerInput) (*model.Customer, error) {
	ownerID := input.OwnerID
	if !actor.IsManager() {
		ownerID = &actor.ID
	}

	id, err := s.store.CreateCustomer(detached(ctx), repository.CreateCustomerParams{
		Name:      input.Name,
		StageID:   input.StageID,
		OwnerID:   ownerID,
		CreatedBy: actor.ID,
		TagIDs:    input.TagIDs,
	})
	if err != nil {
		return nil, err
	}
	return s.store.GetCustomer(detached(ctx), id)
}

func (s *CustomerService) Update(ctx context.Context, actor *model.User, id int64, input UpdateCustomerInput) (*model.Customer, error) {
	customer, err := s.store.GetCustomer(detached(ctx), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := assertCustomerAccess(actor, customer); err != nil {
		return nil, err
	}

	err = s.store.UpdateCustomer(detached(ctx), repository.UpdateCustomerParams{
		ID:      id,
		Name:    input.Name,
		StageID: input.StageID,
		TagIDs:  input.TagIDs,
	})
	if err != nil {
		return nil, err
	}
	return s.store.GetCustomer(detached(ctx), id)
}

func (s *CustomerService) AssignOwner(ctx context.Context, actor *model.User, customerID, ownerID int64) (*model.Customer, error) {
	if !actor.IsManager() {
		return nil, apperr.ErrForbidden
	}
	if err := s.store.AssignCustomerOwner(detached(ctx), customerID, ownerID); errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ErrNotFound
	} else if err != nil {
		return nil, err
	}
	return s.store.GetCustomer(detached(ctx), customerID)
}

func (s *CustomerService) ListContacts(ctx context.Context, actor *model.User, customerID int64) ([]model.Contact, error) {
	if _, err := s.requireAccess(detached(ctx), actor, customerID); err != nil {
		return nil, err
	}
	return s.store.ListContactsByCustomer(detached(ctx), customerID)
}

func (s *CustomerService) AddContact(ctx context.Context, actor *model.User, customerID int64, input AddContactInput) (*model.Contact, error) {
	if _, err := s.requireAccess(detached(ctx), actor, customerID); err != nil {
		return nil, err
	}

	contact := model.Contact{
		CustomerID: customerID,
		Name:       input.Name,
		Phone:      input.Phone,
		Email:      input.Email,
		Position:   input.Position,
	}
	id, err := s.store.CreateContact(detached(ctx), contact)
	if err != nil {
		return nil, err
	}
	contact.ID = id
	contact.CreatedAt = time.Now()
	return &contact, nil
}

func (s *CustomerService) AddFollowUp(ctx context.Context, actor *model.User, customerID int64, input AddFollowUpInput) (*model.FollowUp, error) {
	if _, err := s.requireAccess(detached(ctx), actor, customerID); err != nil {
		return nil, err
	}

	id, err := s.store.CreateFollowUp(detached(ctx), repository.CreateFollowUpParams{
		CustomerID:     customerID,
		UserID:         actor.ID,
		Content:        input.Content,
		NextFollowUpAt: input.NextFollowUpAt,
	})
	if err != nil {
		return nil, err
	}
	return &model.FollowUp{
		ID:             id,
		CustomerID:     customerID,
		UserID:         actor.ID,
		UserName:       actor.Username,
		Content:        input.Content,
		NextFollowUpAt: input.NextFollowUpAt,
		CreatedAt:      time.Now(),
	}, nil
}

func (s *CustomerService) ListFollowUps(ctx context.Context, actor *model.User, customerID int64) ([]model.FollowUp, error) {
	if _, err := s.requireAccess(detached(ctx), actor, customerID); err != nil {
		return nil, err
	}
	return s.store.ListFollowUpsByCustomer(detached(ctx), customerID)
}

func (s *CustomerService) ListTags(ctx context.Context) ([]model.Tag, error) {
	return s.store.ListTags(detached(ctx))
}

func (s *CustomerService) CreateTag(ctx context.Context, actor *model.User, name string) (*model.Tag, error) {
	if !actor.IsManager() {
		return nil, apperr.ErrForbidden
	}
	id, err := s.store.CreateTag(detached(ctx), name)
	if err != nil {
		return nil, err
	}
	return &model.Tag{ID: id, Name: name}, nil
}

func (s *CustomerService) ListStages(ctx context.Context) ([]model.Stage, error) {
	return s.store.ListStages(detached(ctx))
}

func (s *CustomerService) StageCounts(ctx context.Context, actor *model.User) ([]model.StageCount, error) {
	return s.store.StageCounts(detached(ctx), scopeOwnerID(actor, nil))
}

func (s *CustomerService) requireAccess(ctx context.Context, actor *model.User, customerID int64) (*model.Customer, error) {
	customer, err := s.store.GetCustomer(detached(ctx), customerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := assertCustomerAccess(actor, customer); err != nil {
		return nil, err
	}
	return customer, nil
}

func scopeOwnerID(actor *model.User, requested *int64) *int64 {
	if actor.IsManager() {
		return requested
	}
	return &actor.ID
}

func assertCustomerAccess(actor *model.User, customer *model.Customer) error {
	if actor.IsManager() {
		return nil
	}
	if customer.OwnerID == nil || *customer.OwnerID != actor.ID {
		return apperr.ErrForbidden
	}
	return nil
}
