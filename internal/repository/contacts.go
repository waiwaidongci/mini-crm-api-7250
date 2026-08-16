package repository

import (
	"context"

	"mini-crm-api/internal/model"
)

func (r *Repository) CreateContact(ctx context.Context, contact model.Contact) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO contacts (customer_id, name, phone, email, position)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		contact.CustomerID, contact.Name, contact.Phone, contact.Email, contact.Position).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) ListContactsByCustomer(ctx context.Context, customerID int64) ([]model.Contact, error) {
	const query = `
		SELECT id, customer_id, name, phone, email, position, created_at
		FROM contacts
		WHERE customer_id = $1
		ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	contacts := make([]model.Contact, 0)
	for rows.Next() {
		var contact model.Contact
		if err := rows.Scan(&contact.ID, &contact.CustomerID, &contact.Name, &contact.Phone, &contact.Email, &contact.Position, &contact.CreatedAt); err != nil {
			return nil, err
		}
		contacts = append(contacts, contact)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return contacts, nil
}
