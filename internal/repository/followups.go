package repository

import (
	"context"
	"database/sql"

	"mini-crm-api/internal/model"
)

func (r *Repository) CreateFollowUp(ctx context.Context, params CreateFollowUpParams) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO follow_ups (customer_id, user_id, content, next_follow_up_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		params.CustomerID, params.UserID, params.Content, nullTime(params.NextFollowUpAt)).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) ListFollowUpsByCustomer(ctx context.Context, customerID int64) ([]model.FollowUp, error) {
	const query = `
		SELECT f.id, f.customer_id, f.user_id, u.username, f.content, f.next_follow_up_at, f.created_at
		FROM follow_ups f
		JOIN users u ON u.id = f.user_id
		WHERE f.customer_id = $1
		ORDER BY f.created_at ASC, f.id ASC`

	rows, err := r.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	followUps := make([]model.FollowUp, 0)
	for rows.Next() {
		var followUp model.FollowUp
		var nextFollowUpAt sql.NullTime
		if err := rows.Scan(
			&followUp.ID,
			&followUp.CustomerID,
			&followUp.UserID,
			&followUp.UserName,
			&followUp.Content,
			&nextFollowUpAt,
			&followUp.CreatedAt,
		); err != nil {
			return nil, err
		}
		if nextFollowUpAt.Valid {
			followUp.NextFollowUpAt = &nextFollowUpAt.Time
		}
		followUps = append(followUps, followUp)
	}
	return followUps, rows.Err()
}
