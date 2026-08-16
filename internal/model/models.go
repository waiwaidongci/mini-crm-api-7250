package model

import "time"

const (
	RoleSales   = "sales"
	RoleManager = "manager"
)

type Role struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	RoleID       int64     `json:"-"`
	RoleCode     string    `json:"role"`
	RoleName     string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

func (u User) IsManager() bool {
	return u.RoleCode == RoleManager
}

type Stage struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Customer struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StageID   int64     `json:"stage_id"`
	StageName string    `json:"stage_name"`
	OwnerID   *int64    `json:"owner_id"`
	OwnerName *string   `json:"owner_name"`
	Tags      []Tag     `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Contact struct {
	ID         int64     `json:"id"`
	CustomerID int64     `json:"customer_id"`
	Name       string    `json:"name"`
	Phone      string    `json:"phone"`
	Email      string    `json:"email"`
	Position   string    `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
}

type FollowUp struct {
	ID             int64      `json:"id"`
	CustomerID     int64      `json:"customer_id"`
	UserID         int64      `json:"user_id"`
	UserName       string     `json:"user_name"`
	Content        string     `json:"content"`
	NextFollowUpAt *time.Time `json:"next_follow_up_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type StageCount struct {
	StageID   int64  `json:"stage_id"`
	StageCode string `json:"stage_code"`
	StageName string `json:"stage_name"`
	Count     int64  `json:"count"`
}

func CloneStageCounts(in []StageCount) []StageCount {
	if in == nil {
		return nil
	}
	out := make([]StageCount, len(in))
	copy(out, in)
	return out
}
