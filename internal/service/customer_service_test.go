package service

import (
	"context"
	"errors"
	"testing"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/apperr"
	"mini-crm-api/internal/repository"
)

type fakeCustomerStore struct {
	filter           repository.CustomerFilter
	customers        map[int64]*model.Customer
	createParams     repository.CreateCustomerParams
	assignCustomerID int64
	assignOwnerID    int64
}

func (f *fakeCustomerStore) ListCustomers(_ context.Context, filter repository.CustomerFilter) ([]model.Customer, error) {
	f.filter = filter
	customers := make([]model.Customer, 0, len(f.customers))
	for _, customer := range f.customers {
		customers = append(customers, *customer)
	}
	return customers, nil
}

func (f *fakeCustomerStore) GetCustomer(_ context.Context, id int64) (*model.Customer, error) {
	customer, ok := f.customers[id]
	if !ok {
		return nil, sqlErrNoRows
	}
	return customer, nil
}

func (f *fakeCustomerStore) CreateCustomer(_ context.Context, params repository.CreateCustomerParams) (int64, error) {
	f.createParams = params
	id := int64(len(f.customers) + 100)
	ownerID := params.OwnerID
	f.customers[id] = &model.Customer{ID: id, Name: params.Name, StageID: params.StageID, OwnerID: ownerID}
	return id, nil
}

func (f *fakeCustomerStore) UpdateCustomer(_ context.Context, params repository.UpdateCustomerParams) error {
	customer, ok := f.customers[params.ID]
	if !ok {
		return sqlErrNoRows
	}
	customer.Name = params.Name
	customer.StageID = params.StageID
	return nil
}

func (f *fakeCustomerStore) AssignCustomerOwner(_ context.Context, customerID, ownerID int64) error {
	customer, ok := f.customers[customerID]
	if !ok {
		return sqlErrNoRows
	}
	f.assignCustomerID = customerID
	f.assignOwnerID = ownerID
	customer.OwnerID = &ownerID
	return nil
}

func (f *fakeCustomerStore) ListContactsByCustomer(context.Context, int64) ([]model.Contact, error) {
	return []model.Contact{}, nil
}

func (f *fakeCustomerStore) CreateContact(context.Context, model.Contact) (int64, error) {
	return 1, nil
}

func (f *fakeCustomerStore) ListFollowUpsByCustomer(context.Context, int64) ([]model.FollowUp, error) {
	return []model.FollowUp{}, nil
}

func (f *fakeCustomerStore) CreateFollowUp(context.Context, repository.CreateFollowUpParams) (int64, error) {
	return 1, nil
}

func (f *fakeCustomerStore) ListTags(context.Context) ([]model.Tag, error) {
	return []model.Tag{}, nil
}

func (f *fakeCustomerStore) CreateTag(context.Context, string) (int64, error) {
	return 1, nil
}

func (f *fakeCustomerStore) ListStages(context.Context) ([]model.Stage, error) {
	return []model.Stage{}, nil
}

func (f *fakeCustomerStore) StageCounts(context.Context, *int64) ([]model.StageCount, error) {
	return []model.StageCount{}, nil
}

func TestCustomerServiceScopesSalesListToOwnedCustomers(t *testing.T) {
	store := &fakeCustomerStore{customers: map[int64]*model.Customer{}}
	svc := NewCustomerService(store)
	actor := &model.User{ID: 7, RoleCode: model.RoleSales}

	if _, err := svc.List(context.Background(), actor, repository.CustomerFilter{}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if store.filter.OwnerID == nil || *store.filter.OwnerID != 7 {
		t.Fatalf("filter.OwnerID = %v, want sales actor id 7", store.filter.OwnerID)
	}
}

func TestCustomerServiceManagerListKeepsRequestedOwner(t *testing.T) {
	store := &fakeCustomerStore{customers: map[int64]*model.Customer{}}
	svc := NewCustomerService(store)
	actor := &model.User{ID: 1, RoleCode: model.RoleManager}
	ownerID := int64(9)

	if _, err := svc.List(context.Background(), actor, repository.CustomerFilter{OwnerID: &ownerID}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if store.filter.OwnerID == nil || *store.filter.OwnerID != ownerID {
		t.Fatalf("filter.OwnerID = %v, want requested owner id %d", store.filter.OwnerID, ownerID)
	}
}

func TestCustomerServiceSalesCannotGetOtherOwnedCustomer(t *testing.T) {
	otherOwner := int64(99)
	store := &fakeCustomerStore{customers: map[int64]*model.Customer{
		10: {ID: 10, Name: "Other", OwnerID: &otherOwner},
	}}
	svc := NewCustomerService(store)
	actor := &model.User{ID: 7, RoleCode: model.RoleSales}

	if _, err := svc.Get(context.Background(), actor, 10); !errors.Is(err, apperr.ErrForbidden) {
		t.Fatalf("Get() error = %v, want ErrForbidden", err)
	}
}

func TestCustomerServiceSalesCreateForcesOwner(t *testing.T) {
	store := &fakeCustomerStore{customers: map[int64]*model.Customer{}}
	svc := NewCustomerService(store)
	actor := &model.User{ID: 7, RoleCode: model.RoleSales}

	if _, err := svc.Create(context.Background(), actor, CreateCustomerInput{Name: "A", StageID: 1}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if store.createParams.OwnerID == nil || *store.createParams.OwnerID != actor.ID {
		t.Fatalf("createParams.OwnerID = %v, want actor id 7", store.createParams.OwnerID)
	}
}

func TestCustomerServiceOnlyManagerCanAssignOwner(t *testing.T) {
	ownerID := int64(7)
	store := &fakeCustomerStore{customers: map[int64]*model.Customer{
		10: {ID: 10, OwnerID: &ownerID},
	}}
	svc := NewCustomerService(store)

	sales := &model.User{ID: 8, RoleCode: model.RoleSales}
	if _, err := svc.AssignOwner(context.Background(), sales, 10, 9); !errors.Is(err, apperr.ErrForbidden) {
		t.Fatalf("AssignOwner(sales) error = %v, want ErrForbidden", err)
	}

	manager := &model.User{ID: 1, RoleCode: model.RoleManager}
	if _, err := svc.AssignOwner(context.Background(), manager, 10, 9); err != nil {
		t.Fatalf("AssignOwner(manager) error = %v", err)
	}
	if store.assignCustomerID != 10 || store.assignOwnerID != 9 {
		t.Fatalf("assign captured customerID=%d ownerID=%d, want 10/9", store.assignCustomerID, store.assignOwnerID)
	}
}
