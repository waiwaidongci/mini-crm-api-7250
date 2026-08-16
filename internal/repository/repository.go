package repository

import (
	"database/sql"
	"time"

	"mini-crm-api/internal/model"
)

type Repository struct {
	db         *sql.DB
	statsCache *stageCountCache
}

func New(db *sql.DB) *Repository {
	return &Repository{
		db:         db,
		statsCache: &stageCountCache{entries: map[string][]model.StageCount{}},
	}
}

type CustomerFilter struct {
	OwnerID *int64
	StageID *int64
	TagID   *int64
}

type CreateCustomerParams struct {
	Name      string
	StageID   int64
	OwnerID   *int64
	CreatedBy int64
	TagIDs    []int64
}

type UpdateCustomerParams struct {
	ID      int64
	Name    string
	StageID int64
	TagIDs  []int64
}

type CreateFollowUpParams struct {
	CustomerID     int64
	UserID         int64
	Content        string
	NextFollowUpAt *time.Time
}

func nullInt64(v *int64) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullTime(v *time.Time) any {
	if v == nil {
		return nil
	}
	return *v
}
