package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"mini-crm-api/internal/model"
)

func (r *Repository) ListCustomers(ctx context.Context, filter CustomerFilter) ([]model.Customer, error) {
	where := []string{"1 = 1"}
	args := []any{}

	if filter.OwnerID != nil {
		args = append(args, *filter.OwnerID)
		where = append(where, fmt.Sprintf("c.owner_id = $%d", len(args)))
	}
	if filter.StageID != nil {
		args = append(args, *filter.StageID)
		where = append(where, fmt.Sprintf("c.stage_id = $%d", len(args)))
	}
	if filter.TagID != nil {
		args = append(args, *filter.TagID)
		where = append(where, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM customer_tags ct
			WHERE ct.customer_id = c.id AND ct.tag_id = $%d
		)`, len(args)))
	}

	query := fmt.Sprintf(`
		SELECT c.id, c.name, c.stage_id, s.name, c.owner_id, u.username, c.created_at, c.updated_at
		FROM customers c
		JOIN stages s ON s.id = c.stage_id
		LEFT JOIN users u ON u.id = c.owner_id
		WHERE %s
		ORDER BY c.id DESC`, strings.Join(where, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	customers := make([]model.Customer, 0)
	index := map[int64]int{}
	for rows.Next() {
		customer, err := scanCustomer(rows)
		if err != nil {
			return nil, err
		}
		index[customer.ID] = len(customers)
		customers = append(customers, *customer)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(customers) > 0 {
		if err := r.attachTags(ctx, customers, index); err != nil {
			return nil, err
		}
	}

	return customers, nil
}

func (r *Repository) GetCustomer(ctx context.Context, id int64) (*model.Customer, error) {
	const query = `
		SELECT c.id, c.name, c.stage_id, s.name, c.owner_id, u.username, c.created_at, c.updated_at
		FROM customers c
		JOIN stages s ON s.id = c.stage_id
		LEFT JOIN users u ON u.id = c.owner_id
		WHERE c.id = $1`

	customer, err := scanCustomer(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	customers := []model.Customer{*customer}
	if err := r.attachTags(ctx, customers, map[int64]int{customer.ID: 0}); err != nil {
		return nil, err
	}
	customer.Tags = customers[0].Tags
	return customer, nil
}

func (r *Repository) CreateCustomer(ctx context.Context, params CreateCustomerParams) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO customers (name, stage_id, owner_id, created_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		params.Name, params.StageID, nullInt64(params.OwnerID), params.CreatedBy).Scan(&id)
	if err != nil {
		return 0, err
	}

	if err := replaceTags(ctx, tx, id, params.TagIDs); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) UpdateCustomer(ctx context.Context, params UpdateCustomerParams) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		UPDATE customers
		SET name = $2, stage_id = $3, updated_at = now()
		WHERE id = $1`,
		params.ID, params.Name, params.StageID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	if err := replaceTags(ctx, tx, params.ID, params.TagIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) AssignCustomerOwner(ctx context.Context, customerID, ownerID int64) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE customers
		SET owner_id = $2, updated_at = now()
		WHERE id = $1`,
		customerID, ownerID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) GetCustomerTags(ctx context.Context, customerID int64) ([]model.Tag, error) {
	const query = `
		SELECT t.id, t.name
		FROM tags t
		JOIN customer_tags ct ON ct.tag_id = t.id
		WHERE ct.customer_id = $1
		ORDER BY t.id`

	rows, err := r.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []model.Tag
	for rows.Next() {
		var tag model.Tag
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func scanCustomer(row rowScanner) (*model.Customer, error) {
	var customer model.Customer
	var ownerID sql.NullInt64
	var ownerName sql.NullString

	err := row.Scan(
		&customer.ID,
		&customer.Name,
		&customer.StageID,
		&customer.StageName,
		&ownerID,
		&ownerName,
		&customer.CreatedAt,
		&customer.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if ownerID.Valid {
		customer.OwnerID = &ownerID.Int64
	}
	if ownerName.Valid {
		customer.OwnerName = &ownerName.String
	}
	customer.Tags = []model.Tag{}
	return &customer, nil
}

func (r *Repository) attachTags(ctx context.Context, customers []model.Customer, index map[int64]int) error {
	if len(customers) == 0 {
		return nil
	}

	ids := make([]int64, 0, len(customers))
	for _, customer := range customers {
		ids = append(ids, customer.ID)
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT ct.customer_id, t.id, t.name
		FROM customer_tags ct
		JOIN tags t ON t.id = ct.tag_id
		WHERE ct.customer_id IN (%s)
		ORDER BY ct.customer_id, t.id`, strings.Join(placeholders, ","))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var customerID int64
		var tag model.Tag
		if err := rows.Scan(&customerID, &tag.ID, &tag.Name); err != nil {
			return err
		}
		if i, ok := index[customerID]; ok {
			customers[i].Tags = append(customers[i].Tags, tag)
		}
	}
	return rows.Err()
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func replaceTags(ctx context.Context, db execer, customerID int64, tagIDs []int64) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM customer_tags WHERE customer_id = $1`, customerID); err != nil {
		return err
	}
	for _, tagID := range tagIDs {
		if _, err := db.ExecContext(ctx, `
			INSERT INTO customer_tags (customer_id, tag_id)
			VALUES ($1, $2)
			ON CONFLICT (customer_id, tag_id) DO NOTHING`,
			customerID, tagID); err != nil {
			return err
		}
	}
	return nil
}
